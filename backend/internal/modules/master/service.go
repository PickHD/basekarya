package master

import (
	"basekarya-backend/pkg/constants"
	"basekarya-backend/pkg/utils"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type Service interface {
	GetAllShifts(ctx context.Context) ([]LookupResponse, error)
	GetAllLeaveTypes(ctx context.Context) ([]LookupLeaveTypeResponse, error)
}

type service struct {
	repo  Repository
	cache CacheProvider
}

func NewService(repo Repository, cache CacheProvider) Service {
	return &service{repo, cache}
}

func (s *service) GetAllShifts(ctx context.Context) ([]LookupResponse, error) {
	cacheKey := fmt.Sprintf(constants.SHIFT_CACHE_KEY, utils.TenantCacheID(ctx))

	cacheData, err := s.cache.Get(context.Background(), cacheKey)
	if err == redis.Nil {
		var results []LookupResponse
		data, err := s.repo.FindAllShifts(ctx)
		if err != nil {
			return nil, err
		}

		for _, d := range data {
			result := LookupResponse{
				ID:   d.ID,
				Name: d.Name,
			}

			results = append(results, result)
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

func (s *service) GetAllLeaveTypes(ctx context.Context) ([]LookupLeaveTypeResponse, error) {
	cacheKey := fmt.Sprintf(constants.LEAVE_TYPE_CACHE_KEY, utils.TenantCacheID(ctx))

	cacheData, err := s.cache.Get(context.Background(), cacheKey)
	if err == redis.Nil {
		var results []LookupLeaveTypeResponse
		data, err := s.repo.FindAllLeaveTypes(ctx)
		if err != nil {
			return nil, err
		}

		for _, d := range data {
			result := LookupLeaveTypeResponse{
				ID:           d.ID,
				Name:         d.Name,
				DefaultQuota: d.DefaultQuota,
				IsDeducted:   d.IsDeducted,
			}

			results = append(results, result)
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

	var results []LookupLeaveTypeResponse
	err = json.Unmarshal([]byte(cacheData), &results)
	if err != nil {
		return nil, err
	}

	return results, nil
}
