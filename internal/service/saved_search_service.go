package service

import (
	"errors"
	"net/url"
	"strings"

	"gorm.io/gorm"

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

type SavedSearchRequest struct {
	Name   string `json:"name"`
	Params string `json:"params"`
}

func (s *SavedSearchService) Create(userID uint64, req *SavedSearchRequest) (*domain.SavedSearch, error) {
	if userID == 0 {
		return nil, appErr.ErrUnauthorized
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || len(name) > 100 {
		return nil, appErr.ErrInvalidParams
	}
	params := strings.TrimSpace(req.Params)
	if len(params) > 1000 {
		return nil, appErr.ErrInvalidParams
	}
	if params != "" {
		if _, err := url.ParseQuery(params); err != nil {
			return nil, appErr.ErrInvalidParams
		}
	}
	ss := &domain.SavedSearch{
		UserID: userID,
		Name:   name,
		Params: params,
	}
	if err := s.repo.Create(ss); err != nil {
		return nil, appErr.Wrap(err, 500, "save search failed")
	}
	return ss, nil
}

func (s *SavedSearchService) List(userID uint64) ([]domain.SavedSearch, error) {
	if userID == 0 {
		return nil, appErr.ErrUnauthorized
	}
	return s.repo.ListByUser(userID)
}

func (s *SavedSearchService) Delete(id, userID uint64) error {
	if userID == 0 {
		return appErr.ErrUnauthorized
	}
	if err := s.repo.Delete(id, userID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return appErr.ErrNotFound
		}
		return appErr.Wrap(err, 500, "delete saved search failed")
	}
	return nil
}
