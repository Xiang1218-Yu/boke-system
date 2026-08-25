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

// EpisodeListOptions 节目库检索工作台的查询参数。
// Sort/Order/Due 均为白名单取值，非法值回退默认，保证同一链接参数在任何客户端得到一致结果。
type EpisodeListOptions struct {
	Page     int
	PageSize int
	Status   *domain.EpisodeStatus
	Keyword  string
	Sort     string
	Order    string
	Due      string
}

// episodeSortColumns 排序字段白名单，防止 SQL 注入
var episodeSortColumns = map[string]string{
	"published_at":   "COALESCE(published_at, created_at)",
	"created_at":     "created_at",
	"updated_at":     "updated_at",
	"play_count":     "play_count",
	"duration":       "duration",
	"episode_number": "episode_number",
	"title":          "title",
}

// weekRange 返回本地时区本周（周一 00:00 起）的 [start, end) 区间
func weekRange(now time.Time) (time.Time, time.Time) {
	wd := int(now.Weekday())
	if wd == 0 {
		wd = 7
	}
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, -(wd - 1))
	return start, start.AddDate(0, 0, 7)
}

func (r *EpisodeRepository) ListByChannel(channelID uint64, opts EpisodeListOptions) ([]domain.Episode, int64, error) {
	var episodes []domain.Episode
	var total int64
	query := r.db.Model(&domain.Episode{}).Where("channel_id = ?", channelID)
	switch opts.Due {
	case "this_week", "overdue":
		// due 语义只作用于待发布节目，隐含 status=scheduled，避免与状态筛选互相矛盾
		now := time.Now()
		query = query.Where("status = ?", domain.EpisodeScheduled)
		if opts.Due == "this_week" {
			start, end := weekRange(now)
			query = query.Where("scheduled_at >= ? AND scheduled_at < ?", start, end)
		} else {
			query = query.Where("scheduled_at IS NOT NULL AND scheduled_at < ?", now)
		}
	default:
		if opts.Status != nil {
			query = query.Where("status = ?", *opts.Status)
		}
	}
	if opts.Keyword != "" {
		query = query.Where("title LIKE ? OR description LIKE ?", "%"+opts.Keyword+"%", "%"+opts.Keyword+"%")
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	sortCol, ok := episodeSortColumns[opts.Sort]
	if !ok {
		sortCol = episodeSortColumns["published_at"]
	}
	dir := "DESC"
	if opts.Order == "asc" {
		dir = "ASC"
	}
	offset := (opts.Page - 1) * opts.PageSize
	err := query.Order(sortCol + " " + dir).
		Offset(offset).Limit(opts.PageSize).Find(&episodes).Error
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
