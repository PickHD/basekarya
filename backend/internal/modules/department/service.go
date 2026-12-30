package department

import (
	"basekarya-backend/pkg/apperror"
	"basekarya-backend/pkg/constants"
	"basekarya-backend/pkg/utils"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type Service interface {
	GetAll(ctx context.Context) ([]LookupResponse, error)
	GetByID(ctx context.Context, id uint) (*LookupResponse, error)
	Create(ctx context.Context, req *CreateDepartmentRequest) (*LookupResponse, error)
	Update(ctx context.Context, id uint, req *UpdateDepartmentRequest) (*LookupResponse, error)
	Delete(ctx context.Context, id uint) error
}

type service struct {
	repo  Repository
	cache CacheProvider
}

func NewService(repo Repository, cache CacheProvider) Service {
	return &service{repo, cache}
}

func (s *service) GetAll(ctx context.Context) ([]LookupResponse, error) {
	cacheKey := fmt.Sprintf(constants.DEPARTMEN_CACHE_KEY, utils.TenantCacheID(ctx))

	cacheData, err := s.cache.Get(context.Background(), cacheKey)
	if err == redis.Nil {
		var results []LookupResponse
		data, err := s.repo.FindAll(ctx)
		if err != nil {
			return nil, err
		}

		for _, d := range data {
			results = append(results, LookupResponse{ID: d.ID, Name: d.Name})
		}

		parsedData, err := json.Marshal(&results)
		if err != nil {
			return nil, err
		}

		err = s.cache.Set(context.Background(), cacheKey, parsedData, 24*time.Hour)
		if err != nil {
			return nil, err
		}

		return results, nil
	}

	var results []LookupResponse
	err = json.Unmarshal([]byte(cacheData), &results)
	if err != nil {
		return nil, err
	}

	return results, nil
}

func (s *service) GetByID(ctx context.Context, id uint) (*LookupResponse, error) {
	dept, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &LookupResponse{ID: dept.ID, Name: dept.Name}, nil
}

func (s *service) Create(ctx context.Context, req *CreateDepartmentRequest) (*LookupResponse, error) {
	exists, err := s.repo.ExistsByName(ctx, req.Name, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apperror.Conflict("Nama departemen sudah dipakai")
	}

	dept := &Department{
		Name:      req.Name,
		CompanyID: utils.GetCompanyIDFromCtx(ctx),
	}
	if err := s.repo.Create(ctx, dept); err != nil {
		return nil, err
	}

	s.invalidateCache(dept.CompanyID)

	return &LookupResponse{ID: dept.ID, Name: dept.Name}, nil
}

func (s *service) Update(ctx context.Context, id uint, req *UpdateDepartmentRequest) (*LookupResponse, error) {
	dept, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("Departemen tidak ditemukan")
		}
		return nil, err
	}

	exists, err := s.repo.ExistsByName(ctx, req.Name, id)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apperror.Conflict("Nama departemen sudah dipakai")
	}

	dept.Name = req.Name
	if err := s.repo.Update(ctx, dept); err != nil {
		return nil, err
	}

	s.invalidateCache(dept.CompanyID)

	return &LookupResponse{ID: dept.ID, Name: dept.Name}, nil
}

func (s *service) Delete(ctx context.Context, id uint) error {
	dept, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperror.NotFound("Departemen tidak ditemukan")
		}
		return err
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}

	s.invalidateCache(dept.CompanyID)

	return nil
}

// invalidateCache drops the list of the owning company and the unfiltered list
// served to platform admins (tenant 0).
func (s *service) invalidateCache(companyID uint) {
	_ = s.cache.Del(context.Background(), fmt.Sprintf(constants.DEPARTMEN_CACHE_KEY, companyID))
	_ = s.cache.Del(context.Background(), fmt.Sprintf(constants.DEPARTMEN_CACHE_KEY, 0))
}
