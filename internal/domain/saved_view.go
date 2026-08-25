package domain

import (
	"time"
)

// SavedView 编辑私有的节目库检索视图。
// 按 (user_id, name) 唯一，互相之间不可见，保存/删除只影响本人。
type SavedView struct {
	ID        uint64    `gorm:"primaryKey" json:"id"`
	UserID    uint64    `gorm:"index:idx_saved_view_user_name,unique;not null" json:"user_id"`
	Name      string    `gorm:"size:50;not null;index:idx_saved_view_user_name,unique" json:"name"`
	Query     string    `gorm:"size:500;not null" json:"query"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
