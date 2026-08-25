package repository

import (
	"gorm.io/gorm"

	"podcast-platform/internal/domain"
)

type SavedSearchRepository struct {
	db *gorm.DB
}

func NewSavedSearchRepository(db *gorm.DB) *SavedSearchRepository {
	return &SavedSearchRepository{db: db}
}

func (r *SavedSearchRepository) Create(s *domain.SavedSearch) error {
	return r.db.Create(s).Error
}

func (r *SavedSearchRepository) ListByUser(userID uint64) ([]domain.SavedSearch, error) {
	var list []domain.SavedSearch
	err := r.db.Where("user_id = ?", userID).Order("id DESC").Limit(100).Find(&list).Error
	return list, err
}

func (r *SavedSearchRepository) Delete(id, userID uint64) error {
	res := r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&domain.SavedSearch{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
