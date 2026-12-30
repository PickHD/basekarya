package rbac

import (
	"basekarya-backend/internal/infrastructure"
	"basekarya-backend/pkg/apperror"
	"basekarya-backend/pkg/constants"
	"basekarya-backend/pkg/utils"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type Service interface {
	CreateRole(ctx context.Context, req *CreateRoleRequest) error
	GetRolePermissions(ctx context.Context, roleID uint) (*RolePermissionsResponse, error)
	AssignPermissions(ctx context.Context, roleID uint, req *AssignPermissionsRequest) error
	GetAllPermissions(ctx context.Context) ([]PermissionResponse, error)
	GetAllRoles(ctx context.Context) ([]RoleResponse, error)
}

type service struct {
	repo               Repository
	cache              CacheProvider
	plan               PlanProvider
	transactionManager infrastructure.TransactionManager
}

func NewService(repo Repository, cache CacheProvider, plan PlanProvider, transactionManager infrastructure.TransactionManager) Service {
	return &service{
		repo:               repo,
		cache:              cache,
		plan:               plan,
		transactionManager: transactionManager,
	}
}

func (s *service) CreateRole(ctx context.Context, req *CreateRoleRequest) error {
	return s.transactionManager.RunInTransaction(ctx, func(ctx context.Context) error {
		_, err := s.repo.FindRoleByName(ctx, req.Name)
		if err == nil {
			return apperror.Conflict("Nama role sudah dipakai")
		}

		companyID := utils.GetCompanyIDFromCtx(ctx)

		err = s.repo.Create(ctx, &Role{
			CompanyID: companyID,
			Name:      req.Name,
		})
		if err != nil {
			return fmt.Errorf("failed to create role: %w", err)
		}

		// Tenant 0 is the unfiltered list served to platform admins.
		for _, tenantID := range []uint{companyID, 0} {
			if err := s.cache.Del(ctx, fmt.Sprintf(constants.ROLE_CACHE_KEY, tenantID)); err != nil {
				return fmt.Errorf("failed to delete role cache: %w", err)
			}
		}

		return nil
	})
}

// RolePermissionCacheKeys lists every key that may hold the permissions of a
// role: the one of the owning company and the one used by platform admins.
func RolePermissionCacheKeys(companyID, roleID uint) []string {
	return []string{
		fmt.Sprintf(constants.ROLE_PERMISSION_CACHE_KEY, companyID, roleID),
		fmt.Sprintf(constants.ROLE_PERMISSION_CACHE_KEY, 0, roleID),
	}
}

func (s *service) GetRolePermissions(ctx context.Context, roleID uint) (*RolePermissionsResponse, error) {
	cacheKey := fmt.Sprintf(constants.ROLE_PERMISSION_CACHE_KEY, utils.TenantCacheID(ctx), roleID)

	cacheData, err := s.cache.Get(ctx, cacheKey)
	if err == redis.Nil {
		role, err := s.repo.FindRoleByID(ctx, roleID)
		if err != nil {
			return nil, apperror.IfMissing(err, "Role tidak ditemukan")
		}

		permissions := role.Permissions
		if permissions == nil {
			permissions = []Permission{}
		}

		parsedData, err := json.Marshal(&RolePermissionsResponse{
			RoleID:      role.ID,
			RoleName:    role.Name,
			Permissions: permissions,
		})
		if err != nil {
			return nil, err
		}

		err = s.cache.Set(ctx, cacheKey, parsedData, 24*time.Hour)
		if err != nil {
			return nil, err
		}

		return &RolePermissionsResponse{
			RoleID:      role.ID,
			RoleName:    role.Name,
			Permissions: permissions,
		}, nil
	} else if err != nil {
		return nil, err
	}

	var resp RolePermissionsResponse
	err = json.Unmarshal([]byte(cacheData), &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

func (s *service) AssignPermissions(ctx context.Context, roleID uint, req *AssignPermissionsRequest) error {
	return s.transactionManager.RunInTransaction(ctx, func(ctx context.Context) error {
		role, err := s.repo.FindRoleByID(ctx, roleID)
		if err != nil {
			return apperror.IfMissing(err, "Role tidak ditemukan")
		}

		permissions, err := s.repo.FindPermissionsByIDs(ctx, req.PermissionIDs)
		if err != nil {
			return err
		}

		if len(permissions) != len(req.PermissionIDs) {
			return apperror.BadRequest("Ada hak akses yang tidak valid")
		}

		err = s.repo.ReplacingRolePermissions(ctx, roleID, req.PermissionIDs, utils.GetCompanyIDFromCtx(ctx))
		if err != nil {
			return err
		}

		for _, key := range RolePermissionCacheKeys(role.CompanyID, roleID) {
			if err := s.cache.Del(ctx, key); err != nil {
				return err
			}
		}

		return nil
	})
}

func (s *service) GetAllPermissions(ctx context.Context) ([]PermissionResponse, error) {
	allowedGroups := s.resolveAllowedGroups(ctx)
	cacheKey := constants.PERMISSION_CACHE_KEY
	if len(allowedGroups) > 0 {
		cacheKey = fmt.Sprintf("%s:%v", constants.PERMISSION_CACHE_KEY, allowedGroups)
	}

	cacheData, err := s.cache.Get(ctx, cacheKey)
	if err == redis.Nil {
		var data []Permission
		if len(allowedGroups) > 0 {
			data, err = s.repo.FindAllPermissionsByGroupNames(ctx, allowedGroups)
		} else {
			data, err = s.repo.FindAllPermissions(ctx)
		}
		if err != nil {
			return nil, err
		}

		if len(data) == 0 {
			return []PermissionResponse{}, nil
		}

		permissions := buildPermissionResponse(data)

		parsedData, err := json.Marshal(permissions)
		if err != nil {
			return nil, err
		}

		err = s.cache.Set(ctx, cacheKey, parsedData, 24*time.Hour)
		if err != nil {
			return nil, err
		}

		return permissions, nil
	} else if err != nil {
		return nil, err
	}

	var permissions []PermissionResponse
	err = json.Unmarshal([]byte(cacheData), &permissions)
	if err != nil {
		return nil, err
	}

	return permissions, nil
}

func (s *service) resolveAllowedGroups(ctx context.Context) []string {
	if utils.IsPlatformAdminFromCtx(ctx) {
		return nil
	}

	companyID := utils.GetCompanyIDFromCtx(ctx)
	if companyID == 0 {
		return nil
	}

	modules, err := s.plan.FindModulesByCompanyID(ctx, companyID)
	if err != nil || len(modules) == 0 {
		return nil
	}

	return buildGroupsFromModules(modules)
}

func buildGroupsFromModules(modules []string) []string {
	groups := make([]string, len(constants.AlwaysAvailableGroups))
	copy(groups, constants.AlwaysAvailableGroups)

	for _, mod := range modules {
		if modGroups, exists := constants.ModulePermissionGroups[mod]; exists {
			groups = append(groups, modGroups...)
		}
	}

	return groups
}

func buildPermissionResponse(data []Permission) []PermissionResponse {
	permissionMap := make(map[uint]PermissionResponse)

	for _, perm := range data {
		if existing, ok := permissionMap[perm.PermissionGroup.ID]; ok {
			existing.Permissions = append(existing.Permissions, PermissionDetailResponse{
				ID:          perm.ID,
				Name:        perm.Name,
				DisplayName: perm.DisplayName,
				Description: perm.Description,
			})
			permissionMap[perm.PermissionGroup.ID] = existing
		} else {
			permissionMap[perm.PermissionGroup.ID] = PermissionResponse{
				Group: PermissionGroupResponse{
					ID:   perm.PermissionGroup.ID,
					Name: perm.PermissionGroup.Name,
				},
				Permissions: []PermissionDetailResponse{
					{
						ID:          perm.ID,
						Name:        perm.Name,
						DisplayName: perm.DisplayName,
						Description: perm.Description,
					},
				},
			}
		}
	}

	var permissions []PermissionResponse
	for _, v := range permissionMap {
		permissions = append(permissions, v)
	}

	return permissions
}

func (s *service) GetAllRoles(ctx context.Context) ([]RoleResponse, error) {
	cacheKey := fmt.Sprintf(constants.ROLE_CACHE_KEY, utils.TenantCacheID(ctx))

	cacheData, err := s.cache.Get(ctx, cacheKey)
	if err == redis.Nil {
		data, err := s.repo.FindAllRoles(ctx)
		if err != nil {
			return nil, err
		}

		if len(data) == 0 {
			return []RoleResponse{}, nil
		}

		roles := make([]RoleResponse, len(data))

		for i, role := range data {
			roles[i] = RoleResponse{
				ID:   role.ID,
				Name: role.Name,
			}
		}

		parsedData, err := json.Marshal(roles)
		if err != nil {
			return nil, err
		}

		err = s.cache.Set(ctx, cacheKey, parsedData, 24*time.Hour)
		if err != nil {
			return nil, err
		}

		return roles, nil
	} else if err != nil {
		return nil, err
	}

	var roles []RoleResponse
	err = json.Unmarshal([]byte(cacheData), &roles)
	if err != nil {
		return nil, err
	}

	return roles, nil
}
