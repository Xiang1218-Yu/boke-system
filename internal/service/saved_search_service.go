package service

import (
	"strings"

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

func (s *SavedSearchService) List(userID uint64) ([]domain.SavedSearch, error) {
	return s.repo.ListByUser(userID)
}

func (s *SavedSearchService) Save(userID uint64, name, query string) (*domain.SavedSearch, error) {
	name = strings.TrimSpace(name)
	query = strings.TrimSpace(query)
	if name == "" || query == "" {
		return nil, appErr.ErrInvalidParams
	}
	if len(name) > 100 || len(query) > 1000 {
		return nil, appErr.ErrInvalidParams
	}
	if existing, err := s.repo.FindByUserAndName(userID, name); err == nil && existing != nil {
		existing.Query = query
		if err := s.repo.Update(existing); err != nil {
			return nil, appErr.Wrap(err, 500, "update saved search failed")
		}
		return existing, nil
	}
	ss := &domain.SavedSearch{
		UserID: userID,
		Name:   name,
		Query:  query,
	}
	if err := s.repo.Create(ss); err != nil {
		return nil, appErr.Wrap(err, 500, "create saved search failed")
	}
	return ss, nil
}

func (s *SavedSearchService) Delete(id, userID uint64) error {
	ss, err := s.repo.GetByID(id)
	if err != nil {
		return appErr.ErrNotFound
	}
	if ss.UserID != userID {
		return appErr.ErrNoPermission
	}
	return s.repo.Delete(id)
}
