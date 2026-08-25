package domain

import (
	"time"

	"gorm.io/gorm"
)

type SavedSearch struct {
	ID          uint64         `gorm:"primaryKey" json:"id"`
	UserID      uint64         `gorm:"index;not null" json:"user_id"`
	Name        string         `gorm:"size:100;not null" json:"name"`
	QueryParams string         `gorm:"type:text;not null" json:"query_params"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}
