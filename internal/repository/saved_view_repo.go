package repository

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"podcast-platform/internal/domain"
)

type SavedViewRepository struct {
	db *gorm.DB
}

func NewSavedViewRepository(db *gorm.DB) *SavedViewRepository {
	return &SavedViewRepository{db: db}
}

func (r *SavedViewRepository) ListByUser(userID uint64) ([]domain.SavedView, error) {
	var views []domain.SavedView
	err := r.db.Where("user_id = ?", userID).Order("name ASC").Find(&views).Error
	return views, err
}

func (r *SavedViewRepository) GetByIDForUser(id, userID uint64) (*domain.SavedView, error) {
	var v domain.SavedView
	if err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&v).Error; err != nil {
		return nil, err
	}
	return &v, nil
}

func (r *SavedViewRepository) GetByNameForUser(name string, userID uint64) (*domain.SavedView, error) {
	var v domain.SavedView
	if err := r.db.Where("user_id = ? AND name = ?", userID, name).First(&v).Error; err != nil {
		return nil, err
	}
	return &v, nil
}

// Upsert 同名覆盖：同一用户重复保存同名视图时更新查询串而不是报错
func (r *SavedViewRepository) Upsert(v *domain.SavedView) error {
	return r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "name"}},
		DoUpdates: clause.AssignmentColumns([]string{"query", "updated_at"}),
	}).Create(v).Error
}

func (r *SavedViewRepository) DeleteForUser(id, userID uint64) (int64, error) {
	res := r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&domain.SavedView{})
	return res.RowsAffected, res.Error
}
