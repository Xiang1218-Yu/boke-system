package repository

import (
	"time"

	"gorm.io/gorm"

	"podcast-platform/internal/domain"
)

type EpisodeRepository struct {
	db *gorm.DB
}

func NewEpisodeRepository(db *gorm.DB) *EpisodeRepository {
	return &EpisodeRepository{db: db}
}

func (r *EpisodeRepository) Create(ep *domain.Episode) error {
	return r.db.Create(ep).Error
}

func (r *EpisodeRepository) GetByID(id uint64) (*domain.Episode, error) {
	var ep domain.Episode
	err := r.db.Preload("Chapters").Preload("Channel").Where("id = ?", id).First(&ep).Error
	if err != nil {
		return nil, err
	}
	return &ep, nil
}

func (r *EpisodeRepository) Update(ep *domain.Episode) error {
	return r.db.Save(ep).Error
}

func (r *EpisodeRepository) Delete(id uint64) error {
	return r.db.Delete(&domain.Episode{}, id).Error
}

func (r *EpisodeRepository) ListByChannel(channelID uint64, page, pageSize int, status *domain.EpisodeStatus, keyword string) ([]domain.Episode, int64, error) {
	var episodes []domain.Episode
	var total int64
	query := r.db.Model(&domain.Episode{}).Where("channel_id = ?", channelID)
	if status != nil {
		query = query.Where("status = ?", *status)
	}
	if keyword != "" {
		query = query.Where("title LIKE ? OR description LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	err := query.Order("COALESCE(published_at, created_at) DESC").
		Offset(offset).Limit(pageSize).Find(&episodes).Error
	return episodes, total, err
}

type EpisodeWorkbenchFilter struct {
	ChannelIDs      []uint64
	ChannelID       uint64
	Keyword         string
	Statuses        []domain.EpisodeStatus
	Sort            string
	ScheduledFrom   *time.Time
	ScheduledTo     *time.Time
	PendingComments bool
	Page            int
	PageSize        int
}

var episodeWorkbenchSorts = map[string]string{
	"newest":    "COALESCE(published_at, created_at) DESC, id DESC",
	"oldest":    "COALESCE(published_at, created_at) ASC, id ASC",
	"plays":     "play_count DESC, id DESC",
	"likes":     "like_count DESC, id DESC",
	"comments":  "comment_count DESC, id DESC",
	"scheduled": "scheduled_at ASC NULLS LAST, id ASC",
	"title":     "title ASC, id DESC",
}

func (r *EpisodeRepository) ListWorkbench(f EpisodeWorkbenchFilter) ([]domain.Episode, int64, error) {
	var episodes []domain.Episode
	var total int64
	query := r.db.Model(&domain.Episode{})
	if f.ChannelIDs != nil {
		if len(f.ChannelIDs) == 0 {
			return episodes, 0, nil
		}
		query = query.Where("channel_id IN ?", f.ChannelIDs)
	}
	if f.ChannelID > 0 {
		query = query.Where("channel_id = ?", f.ChannelID)
	}
	if len(f.Statuses) > 0 {
		query = query.Where("status IN ?", f.Statuses)
	}
	if f.Keyword != "" {
		query = query.Where("title LIKE ? OR description LIKE ? OR tags LIKE ?",
			"%"+f.Keyword+"%", "%"+f.Keyword+"%", "%"+f.Keyword+"%")
	}
	if f.ScheduledFrom != nil {
		query = query.Where("scheduled_at >= ?", *f.ScheduledFrom)
	}
	if f.ScheduledTo != nil {
		query = query.Where("scheduled_at <= ?", *f.ScheduledTo)
	}
	if f.PendingComments {
		query = query.Where("EXISTS (SELECT 1 FROM comments c WHERE c.episode_id = episodes.id AND c.status = ? AND c.deleted_at IS NULL)",
			domain.CommentPending)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	order, ok := episodeWorkbenchSorts[f.Sort]
	if !ok {
		order = episodeWorkbenchSorts["newest"]
	}
	page := f.Page
	if page < 1 {
		page = 1
	}
	pageSize := f.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize
	err := query.Preload("Channel").Order(order).Offset(offset).Limit(pageSize).Find(&episodes).Error
	return episodes, total, err
}

func (r *EpisodeRepository) ListPublishedByChannel(channelID uint64, limit int) ([]domain.Episode, error) {
	var episodes []domain.Episode
	err := r.db.Preload("Chapters").
		Where("channel_id = ? AND status = ?", channelID, domain.EpisodePublished).
		Order("published_at DESC").Limit(limit).Find(&episodes).Error
	return episodes, err
}

func (r *EpisodeRepository) ExistsBySlug(channelID uint64, slug string) (bool, error) {
	var count int64
	err := r.db.Model(&domain.Episode{}).
		Where("channel_id = ? AND slug = ?", channelID, slug).Count(&count).Error
	return count > 0, err
}

func (r *EpisodeRepository) IncrementPlayCount(episodeID uint64, delta int64) error {
	return r.db.Model(&domain.Episode{}).Where("id = ?", episodeID).
		UpdateColumn("play_count", gorm.Expr("play_count + ?", delta)).Error
}

func (r *EpisodeRepository) IncrementCommentCount(episodeID uint64, delta int) error {
	return r.db.Model(&domain.Episode{}).Where("id = ?", episodeID).
		UpdateColumn("comment_count", gorm.Expr("comment_count + ?", delta)).Error
}

func (r *EpisodeRepository) IncrementLikeCount(episodeID uint64, delta int) error {
	return r.db.Model(&domain.Episode{}).Where("id = ?", episodeID).
		UpdateColumn("like_count", gorm.Expr("like_count + ?", delta)).Error
}

func (r *EpisodeRepository) GetTopByChannel(channelID uint64, limit int) ([]domain.Episode, error) {
	var episodes []domain.Episode
	err := r.db.Where("channel_id = ?", channelID).
		Order("play_count DESC").Limit(limit).Find(&episodes).Error
	return episodes, err
}

func (r *EpisodeRepository) GetScheduledEpisodes(before time.Time) ([]domain.Episode, error) {
	var episodes []domain.Episode
	err := r.db.Where("status = ? AND scheduled_at <= ? AND scheduled_at IS NOT NULL",
		domain.EpisodeScheduled, before).Find(&episodes).Error
	return episodes, err
}

func (r *EpisodeRepository) Publish(episodeID uint64) error {
	now := time.Now()
	return r.db.Model(&domain.Episode{}).Where("id = ?", episodeID).
		Updates(map[string]interface{}{
			"status":       domain.EpisodePublished,
			"published_at": &now,
		}).Error
}

func (r *EpisodeRepository) Search(keyword string, page, pageSize int) ([]domain.Episode, int64, error) {
	var episodes []domain.Episode
	var total int64
	query := r.db.Model(&domain.Episode{}).Where("status = ?", domain.EpisodePublished)
	if keyword != "" {
		query = query.Where("title LIKE ? OR description LIKE ? OR tags LIKE ?",
			"%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	err := query.Preload("Channel").Order("published_at DESC").
		Offset(offset).Limit(pageSize).Find(&episodes).Error
	return episodes, total, err
}

func (r *EpisodeRepository) GetNextEpisodeNumber(channelID uint64) (int, error) {
	var maxNum *int
	err := r.db.Model(&domain.Episode{}).Where("channel_id = ?", channelID).
		Select("MAX(episode_number)").Scan(&maxNum).Error
	if err != nil {
		return 0, err
	}
	if maxNum == nil {
		return 1, nil
	}
	return *maxNum + 1, nil
}

func (r *EpisodeRepository) ListScheduled(before time.Time) ([]domain.Episode, error) {
	return r.GetScheduledEpisodes(before)
}

func (r *EpisodeRepository) UpdateStatus(id uint64, status string) error {
	now := time.Now()
	updates := map[string]interface{}{
		"status": status,
	}
	if status == string(domain.EpisodePublished) {
		updates["published_at"] = &now
	}
	return r.db.Model(&domain.Episode{}).Where("id = ?", id).Updates(updates).Error
}
