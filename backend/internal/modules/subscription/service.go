package subscription

import (
	"basekarya-backend/internal/infrastructure"
	"basekarya-backend/internal/modules/company"
	"basekarya-backend/internal/modules/rbac"
	"basekarya-backend/pkg/apperror"
	"basekarya-backend/pkg/constants"
	"basekarya-backend/pkg/utils"
	"context"
	"errors"
	"fmt"
	"mime/multipart"
	"time"
)

const (
	subscriptionPeriod = 30 * 24 * time.Hour
	// renewalWindowDays must match RENEWAL_WINDOW_DAYS in the frontend.
	renewalWindowDays = 7
)

type Service interface {
	ListPlans(ctx context.Context) ([]PlanResponse, error)
	RequestUpgrade(ctx context.Context, req *UpgradeRequest) (*UpgradeResponse, error)
	ListPendingRequests(ctx context.Context) ([]SubscriptionRequestResponse, error)
	ListAllRequests(ctx context.Context) ([]SubscriptionRequestResponse, error)
	ReviewRequest(ctx context.Context, requestID uint, req *ReviewRequest, proofPayment *multipart.FileHeader) error
	ListCompanies(ctx context.Context, search string) ([]CompanyListItem, error)
	GetCompanyDetail(ctx context.Context, id uint) (*CompanyDetail, error)
	UpdateCompanyStatus(ctx context.Context, companyID uint, req *UpdateCompanyStatusRequest) error
	RefreshCompanyCache(ctx context.Context, companyID uint) error
	GetDashboardStats(ctx context.Context) (*DashboardStatsResponse, error)
}

type service struct {
	repo               Repository
	company            company.Repository
	role               RoleProvider
	user               UserProvider
	cache              CacheProvider
	storage            StorageProvider
	transactionManager infrastructure.TransactionManager
}

func NewService(repo Repository, companyRepo company.Repository, role RoleProvider, user UserProvider, cache CacheProvider, storage StorageProvider, transactionManager infrastructure.TransactionManager) Service {
	return &service{
		repo: repo, company: companyRepo, role: role, user: user, cache: cache, storage: storage,
		transactionManager: transactionManager,
	}
}

func (s *service) ListPlans(ctx context.Context) ([]PlanResponse, error) {
	plans, err := s.repo.FindAllPlans(ctx)
	if err != nil {
		return nil, err
	}

	var result []PlanResponse
	for _, p := range plans {
		result = append(result, PlanResponse{
			ID:           p.ID,
			Name:         p.Name,
			Slug:         p.Slug,
			MaxEmployees: p.MaxEmployees,
			PriceMonthly: p.PriceMonthly,
			Features:     p.Features,
		})
	}
	return result, nil
}

func (s *service) RequestUpgrade(ctx context.Context, req *UpgradeRequest) (*UpgradeResponse, error) {
	companyID := utils.GetCompanyIDFromCtx(ctx)
	userID := utils.GetUserIDFromCtx(ctx)

	if companyID == 0 {
		return nil, apperror.Forbidden("Akun ini tidak terhubung dengan perusahaan")
	}

	targetPlan, err := s.repo.FindPlanBySlug(ctx, req.PlanSlug)
	if err != nil {
		return nil, apperror.IfMissing(err, "Paket langganan tidak ditemukan")
	}

	comp, err := s.company.FindByID(ctx, companyID)
	if err != nil {
		return nil, apperror.IfMissing(err, "Perusahaan tidak ditemukan")
	}

	// Requesting the current plan is how a tenant makes its first payment or
	// renews, so it is only rejected while an active subscription is not yet
	// close to its expiry.
	samePlan := comp.SubscriptionPlanID != nil && *comp.SubscriptionPlanID == targetPlan.ID
	if samePlan && comp.SubscriptionStatus == constants.SubStatusActive && !renewalOpen(comp.SubscriptionExpiresAt, time.Now()) {
		return nil, apperror.Conflict("Perusahaan Anda sudah memakai paket ini")
	}

	if comp.SubscriptionPlanID != nil && !samePlan {
		currentPlan, _ := s.repo.FindPlanByID(ctx, *comp.SubscriptionPlanID)
		if currentPlan != nil && currentPlan.PriceMonthly >= targetPlan.PriceMonthly {
			return nil, apperror.Unprocessable("Hanya bisa upgrade ke paket yang lebih tinggi")
		}
	}

	pending, _ := s.repo.FindPendingRequestByCompanyID(ctx, companyID)
	if pending != nil && pending.ID != 0 {
		return nil, apperror.Conflict("Masih ada permintaan upgrade yang belum diproses")
	}

	currentPlanID := uint(0)
	if comp.SubscriptionPlanID != nil {
		currentPlanID = *comp.SubscriptionPlanID
	}

	subReq := &SubscriptionRequest{
		CompanyID:       companyID,
		CurrentPlanID:   currentPlanID,
		RequestedPlanID: targetPlan.ID,
		Status:          constants.SubReqStatusPending,
		RequestedBy:     &userID,
	}
	if err := s.repo.CreateRequest(ctx, subReq); err != nil {
		return nil, fmt.Errorf("failed to create upgrade request: %w", err)
	}

	return &UpgradeResponse{
		ID:              subReq.ID,
		RequestedPlanID: targetPlan.ID,
		Status:          subReq.Status,
	}, nil
}

func (s *service) ListPendingRequests(ctx context.Context) ([]SubscriptionRequestResponse, error) {
	return s.repo.FindAllPendingRequests(ctx)
}

func (s *service) ReviewRequest(ctx context.Context, requestID uint, req *ReviewRequest, proofPayment *multipart.FileHeader) error {
	subReq, err := s.repo.FindRequestByID(ctx, requestID)
	if err != nil {
		return apperror.IfMissing(err, "Permintaan upgrade tidak ditemukan")
	}

	if subReq.Status != constants.SubReqStatusPending {
		return errAlreadyReviewed
	}

	if req.Status == constants.SubReqStatusApproved {
		if proofPayment == nil {
			return apperror.BadRequest("Bukti pembayaran wajib dilampirkan")
		}

		objectName := fmt.Sprintf("subscriptions/requests/%d/proof-payment-%d.jpg", requestID, time.Now().UnixNano())
		proofURL, err := s.storage.UploadFileMultipart(ctx, proofPayment, objectName)
		if err != nil {
			return fmt.Errorf("failed to upload proof of payment: %w", err)
		}
		subReq.ProofPaymentURL = &proofURL
	}

	reviewerID := utils.GetUserIDFromCtx(ctx)
	now := time.Now()

	subReq.Status = req.Status
	subReq.ReviewedBy = &reviewerID
	subReq.ReviewedAt = &now
	subReq.Notes = req.Notes

	var approval *planApproval
	err = s.transactionManager.RunInTransaction(ctx, func(ctx context.Context) error {
		if req.Status == constants.SubReqStatusApproved {
			var err error
			if approval, err = s.preparePlanApproval(ctx, subReq); err != nil {
				return err
			}
		}

		if err := s.repo.UpdateRequest(ctx, subReq); err != nil {
			if errors.Is(err, errAlreadyReviewed) {
				return err
			}
			return fmt.Errorf("failed to update request: %w", err)
		}

		if approval == nil {
			return nil
		}
		return s.applyPlanApproval(ctx, subReq, approval)
	})
	if err != nil {
		return err
	}

	// Only after the commit: clearing earlier would let a concurrent read cache
	// the old plan again.
	if approval != nil {
		s.clearPlanCaches(ctx, subReq.CompanyID, approval.superadminRoleID)
	}

	return nil
}

// planApproval holds everything needed to activate a plan, so that a failed
// lookup is reported before anything is written.
type planApproval struct {
	company          *company.Company
	superadminRoleID uint
	permissionIDs    []uint
}

func (s *service) preparePlanApproval(ctx context.Context, subReq *SubscriptionRequest) (*planApproval, error) {
	comp, err := s.company.FindByID(ctx, subReq.CompanyID)
	if err != nil {
		return nil, apperror.IfMissing(err, "Perusahaan tidak ditemukan")
	}

	plan, err := s.repo.FindPlanByID(ctx, subReq.RequestedPlanID)
	if err != nil {
		return nil, apperror.IfMissing(err, "Paket langganan tidak ditemukan")
	}

	permissionIDs, err := s.role.FindPermissionIDsByGroupNames(ctx, buildAllowedGroups(plan.Slug))
	if err != nil {
		return nil, fmt.Errorf("failed to get plan permissions: %w", err)
	}
	if len(permissionIDs) == 0 {
		return nil, errors.New("no permissions found for plan")
	}

	roles, err := s.role.FindRolesByCompanyID(ctx, subReq.CompanyID)
	if err != nil {
		return nil, fmt.Errorf("failed to get company roles: %w", err)
	}

	for _, role := range roles {
		if role.Name == string(constants.UserRoleSuperAdmin) {
			return &planApproval{company: comp, superadminRoleID: role.ID, permissionIDs: permissionIDs}, nil
		}
	}

	return nil, errors.New("superadmin role not found")
}

func (s *service) applyPlanApproval(ctx context.Context, subReq *SubscriptionRequest, approval *planApproval) error {
	comp := approval.company
	planChanged := comp.SubscriptionPlanID == nil || *comp.SubscriptionPlanID != subReq.RequestedPlanID

	// A renewal keeps the days that are already paid for.
	periodStart := time.Now()
	if !planChanged && comp.SubscriptionExpiresAt != nil && comp.SubscriptionExpiresAt.After(periodStart) {
		periodStart = *comp.SubscriptionExpiresAt
	}
	expiresAt := periodStart.Add(subscriptionPeriod)

	comp.SubscriptionPlanID = &subReq.RequestedPlanID
	comp.SubscriptionStatus = constants.SubStatusActive
	comp.SubscriptionExpiresAt = &expiresAt

	if err := s.company.Update(ctx, comp); err != nil {
		return fmt.Errorf("failed to update company plan: %w", err)
	}

	// Only the tenant's administrator receives the plan permissions. Access for
	// every other role is decided by the tenant itself.
	if err := s.role.AssignPermissions(ctx, approval.superadminRoleID, approval.permissionIDs, subReq.CompanyID); err != nil {
		return fmt.Errorf("failed to assign plan permissions: %w", err)
	}

	if planChanged {
		if err := s.user.ForceResetPasswordByCompanyID(ctx, subReq.CompanyID); err != nil {
			return fmt.Errorf("failed to force password reset: %w", err)
		}
	}

	return nil
}

func (s *service) clearPlanCaches(ctx context.Context, companyID, superadminRoleID uint) {
	keys := append(
		rbac.RolePermissionCacheKeys(companyID, superadminRoleID),
		fmt.Sprintf(constants.SUBSCRIPTION_FEATURES_CACHE_KEY, companyID),
		fmt.Sprintf(constants.COMPANY_PROFILE_CACHE_KEY, companyID),
	)
	for _, key := range keys {
		_ = s.cache.Del(ctx, key)
	}
}

func (s *service) ListAllRequests(ctx context.Context) ([]SubscriptionRequestResponse, error) {
	return s.repo.FindAllRequests(ctx)
}

func (s *service) ListCompanies(ctx context.Context, search string) ([]CompanyListItem, error) {
	return s.repo.FindAllCompanies(ctx, search)
}

func (s *service) GetCompanyDetail(ctx context.Context, id uint) (*CompanyDetail, error) {
	return s.repo.FindCompanyDetailByID(ctx, id)
}

func (s *service) UpdateCompanyStatus(ctx context.Context, companyID uint, req *UpdateCompanyStatusRequest) error {
	if err := s.repo.UpdateCompanyStatus(ctx, companyID, req.SubscriptionStatus); err != nil {
		return err
	}

	_ = s.cache.Del(ctx, fmt.Sprintf(constants.SUBSCRIPTION_FEATURES_CACHE_KEY, companyID))
	_ = s.cache.Del(ctx, fmt.Sprintf(constants.COMPANY_PROFILE_CACHE_KEY, companyID))

	return nil
}

func (s *service) GetDashboardStats(ctx context.Context) (*DashboardStatsResponse, error) {
	return s.repo.GetDashboardStats(ctx)
}

func (s *service) RefreshCompanyCache(ctx context.Context, companyID uint) error {
	s.cache.Del(ctx, fmt.Sprintf(constants.SUBSCRIPTION_FEATURES_CACHE_KEY, companyID))
	s.cache.Del(ctx, fmt.Sprintf(constants.COMPANY_PROFILE_CACHE_KEY, companyID))
	return nil
}

// renewalOpen reports whether the current plan may be renewed. It compares
// calendar days, because the tenant only sees the expiry date and not the time.
func renewalOpen(expiresAt *time.Time, now time.Time) bool {
	if expiresAt == nil {
		return false
	}
	year, month, day := expiresAt.Date()
	opensAt := time.Date(year, month, day-renewalWindowDays, 0, 0, 0, 0, expiresAt.Location())
	return !now.Before(opensAt)
}

func buildAllowedGroups(planSlug string) []string {
	groups := make([]string, len(constants.AlwaysAvailableGroups))
	copy(groups, constants.AlwaysAvailableGroups)

	planModules, ok := constants.PlanModules[planSlug]
	if !ok {
		return groups
	}

	for _, mod := range planModules {
		if modGroups, exists := constants.ModulePermissionGroups[mod]; exists {
			groups = append(groups, modGroups...)
		}
	}

	return groups
}
