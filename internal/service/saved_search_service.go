package service

import (
	"podcast-platform/internal/domain"
	"podcast-platform/internal/repository"
	appErr "podcast-platform/pkg/errors"
)

type SavedSearchService struct {
	repo *repository.SavedSearchRepository
}

func NewSavedSearchService(repo *repository.SavedSearchRepository) *SavedSearchService {
	return &SavedSearchService{repo: repo}
}

type CreateSavedSearchRequest struct {
	Name        string `json:"name"`
	QueryParams string `json:"query_params"`
}

func (s *SavedSearchService) Create(userID uint64, req *CreateSavedSearchRequest) (*domain.SavedSearch, error) {
	if req.Name == "" || req.QueryParams == "" {
		return nil, appErr.ErrInvalidParams
	}
	ss := &domain.SavedSearch{
		UserID:      userID,
		Name:        req.Name,
		QueryParams: req.QueryParams,
	}
	if err := s.repo.Create(ss); err != nil {
		return nil, appErr.Wrap(err, 500, "create saved search failed")
	}
	return ss, nil
}

func (s *SavedSearchService) List(userID uint64) ([]domain.SavedSearch, error) {
	return s.repo.ListByUser(userID)
}

func (s *SavedSearchService) Delete(id, userID uint64) error {
	existing, err := s.repo.GetByID(id)
	if err != nil {
		return appErr.ErrNotFound
	}
	if existing.UserID != userID {
		return appErr.ErrNoPermission
	}
	return s.repo.Delete(id, userID)
}
