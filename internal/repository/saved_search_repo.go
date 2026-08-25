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

func (r *SavedSearchRepository) GetByID(id uint64) (*domain.SavedSearch, error) {
	var s domain.SavedSearch
	if err := r.db.Where("id = ?", id).First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *SavedSearchRepository) ListByUser(userID uint64) ([]domain.SavedSearch, error) {
	var list []domain.SavedSearch
	err := r.db.Where("user_id = ?", userID).Order("updated_at DESC").Find(&list).Error
	return list, err
}

func (r *SavedSearchRepository) FindByUserAndName(userID uint64, name string) (*domain.SavedSearch, error) {
	var s domain.SavedSearch
	if err := r.db.Where("user_id = ? AND name = ?", userID, name).First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *SavedSearchRepository) Update(s *domain.SavedSearch) error {
	return r.db.Save(s).Error
}

func (r *SavedSearchRepository) Delete(id uint64) error {
	return r.db.Delete(&domain.SavedSearch{}, id).Error
}
