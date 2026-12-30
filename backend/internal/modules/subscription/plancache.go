package subscription

import (
	"basekarya-backend/internal/infrastructure"
	"basekarya-backend/pkg/apperror"
	"basekarya-backend/pkg/constants"
	"basekarya-backend/pkg/logger"
	"basekarya-backend/pkg/utils"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type PlanCacheService struct {
	db    *gorm.DB
	redis *infrastructure.RedisClientProvider
}

type planFeatures struct {
	Modules []string `json:"modules"`
}

func NewPlanCacheService(db *gorm.DB, redis *infrastructure.RedisClientProvider) *PlanCacheService {
	return &PlanCacheService{db: db, redis: redis}
}

func (s *PlanCacheService) HasAccess(ctx context.Context, companyID uint, module string) (bool, error) {
	// The status is always read from the database: a cached plan must not keep
	// paid modules open after the subscription lapses.
	status, err := s.subscriptionStatus(ctx, companyID)
	if err != nil {
		return false, err
	}
	if status != constants.SubStatusActive {
		return moduleInFeatures(constants.PlanModules["free"], module), nil
	}

	key := fmt.Sprintf(constants.SUBSCRIPTION_FEATURES_CACHE_KEY, companyID)

	featuresJSON, err := s.redis.Get(ctx, key)
	if err == nil && featuresJSON != "" {
		var features planFeatures
		if err := json.Unmarshal([]byte(featuresJSON), &features); err != nil {
			return false, fmt.Errorf("failed to parse cached features: %w", err)
		}
		return moduleInFeatures(features.Modules, module), nil
	}

	var dbJSON string
	err = s.db.Table("subscription_plans").
		Select("subscription_plans.features").
		Joins("JOIN companies ON companies.subscription_plan_id = subscription_plans.id").
		Where("companies.id = ?", companyID).
		Scan(&dbJSON).Error
	if err != nil {
		return false, fmt.Errorf("failed to query subscription features: %w", err)
	}
	if dbJSON == "" {
		return false, apperror.Forbidden("Paket langganan perusahaan Anda tidak ditemukan")
	}

	if setErr := s.redis.Set(ctx, key, dbJSON, 24*time.Hour); setErr != nil {
		logger.Errorw("PlanCacheService: failed to cache features", "key", key, "err", setErr)
	}

	var features planFeatures
	if err := json.Unmarshal([]byte(dbJSON), &features); err != nil {
		return false, fmt.Errorf("failed to parse features: %w", err)
	}
	return moduleInFeatures(features.Modules, module), nil
}

func (s *PlanCacheService) subscriptionStatus(ctx context.Context, companyID uint) (string, error) {
	var status string
	err := s.db.WithContext(ctx).Table("companies").
		Select("subscription_status").
		Where("id = ?", companyID).
		Scan(&status).Error
	if err != nil {
		return "", fmt.Errorf("failed to query subscription status: %w", err)
	}
	return status, nil
}

// CheckEmployeeLimit reports whether the tenant may add another employee.
// Without an active subscription the limit of the free plan applies; existing
// employees are not affected.
func (s *PlanCacheService) CheckEmployeeLimit(ctx context.Context) (bool, error) {
	companyID := utils.GetCompanyIDFromCtx(ctx)
	if companyID == 0 {
		return true, nil
	}

	status, err := s.subscriptionStatus(ctx, companyID)
	if err != nil {
		return false, err
	}

	var maxEmployees int
	if status == constants.SubStatusActive {
		err = s.db.Table("subscription_plans").
			Select("subscription_plans.max_employees").
			Joins("JOIN companies ON companies.subscription_plan_id = subscription_plans.id").
			Where("companies.id = ?", companyID).
			Scan(&maxEmployees).Error
	} else {
		// Take reports a missing row, which must not be read as 0 (unlimited).
		err = s.db.Table("subscription_plans").
			Select("max_employees").
			Where("slug = ?", "free").
			Take(&maxEmployees).Error
	}
	if err != nil {
		return false, fmt.Errorf("failed to query employee limit: %w", err)
	}

	if maxEmployees == 0 {
		return true, nil
	}

	var count int64
	err = s.db.Table("employees").
		Joins("JOIN users ON users.id = employees.user_id").
		Where("employees.company_id = ? AND users.is_active = ?", companyID, true).
		Count(&count).Error
	if err != nil {
		return false, err
	}

	return count < int64(maxEmployees), nil
}

func (s *PlanCacheService) Del(ctx context.Context, key string) error {
	return s.redis.Del(ctx, key)
}

func (s *PlanCacheService) Invalidate(ctx context.Context, companyID uint) {
	key := fmt.Sprintf(constants.SUBSCRIPTION_FEATURES_CACHE_KEY, companyID)
	if err := s.redis.Del(ctx, key); err != nil {
		logger.Errorw("PlanCacheService: failed to delete features cache", "key", key, "err", err)
	}
	profileKey := fmt.Sprintf(constants.COMPANY_PROFILE_CACHE_KEY, companyID)
	if err := s.redis.Del(ctx, profileKey); err != nil {
		logger.Errorw("PlanCacheService: failed to delete company profile cache", "key", profileKey, "err", err)
	}
}

func moduleInFeatures(modules []string, target string) bool {
	for _, m := range modules {
		if m == target {
			return true
		}
	}
	return false
}
