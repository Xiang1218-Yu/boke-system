package handler

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"podcast-platform/api/dto"
	"podcast-platform/internal/domain"
	"podcast-platform/internal/middleware"
	"podcast-platform/internal/repository"
)

// SavedViewHandler 节目库收藏视图，全部按当前登录用户隔离
type SavedViewHandler struct {
	viewRepo *repository.SavedViewRepository
}

func NewSavedViewHandler(viewRepo *repository.SavedViewRepository) *SavedViewHandler {
	return &SavedViewHandler{viewRepo: viewRepo}
}

var (
	viewSortFields = map[string]bool{
		"published_at": true, "created_at": true, "updated_at": true,
		"play_count": true, "duration": true, "episode_number": true, "title": true,
	}
	viewStatuses = map[string]bool{
		"draft": true, "scheduled": true, "published": true, "archived": true,
	}
)

// SanitizeViewQuery 只保留节目库可识别的参数并校验取值，
// 输出按 key 排序的规范查询串，保证保存的视图与分享链接语义一致。
func SanitizeViewQuery(raw string) (string, error) {
	parsed, err := url.ParseQuery(strings.TrimPrefix(strings.TrimSpace(raw), "?"))
	if err != nil {
		return "", err
	}
	out := url.Values{}
	for key, vals := range parsed {
		v := strings.TrimSpace(vals[len(vals)-1])
		if v == "" {
			continue
		}
		switch key {
		case "channel":
			if n, err := strconv.ParseUint(v, 10, 64); err == nil && n > 0 {
				out.Set(key, strconv.FormatUint(n, 10))
			}
		case "keyword":
			if len([]rune(v)) <= 100 {
				out.Set(key, v)
			}
		case "status":
			if viewStatuses[v] {
				out.Set(key, v)
			}
		case "due":
			if v == "this_week" || v == "overdue" {
				out.Set(key, v)
			}
		case "sort":
			if viewSortFields[v] {
				out.Set(key, v)
			}
		case "order":
			if v == "asc" || v == "desc" {
				out.Set(key, v)
			}
		case "view":
			if v == "table" || v == "cards" {
				out.Set(key, v)
			}
		case "page", "page_size":
			if n, err := strconv.Atoi(v); err == nil && n >= 1 && n <= 100 {
				out.Set(key, strconv.Itoa(n))
			}
		}
	}
	return out.Encode(), nil
}

func (h *SavedViewHandler) List(c *gin.Context) {
	userID := middleware.GetUserID(c)
	views, err := h.viewRepo.ListByUser(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Err(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.OK(views))
}

func (h *SavedViewHandler) Create(c *gin.Context) {
	var body dto.SavedViewCreateDTO
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, dto.Err(400, err.Error()))
		return
	}
	query, err := SanitizeViewQuery(body.Query)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Err(400, "invalid query"))
		return
	}
	userID := middleware.GetUserID(c)
	v := &domain.SavedView{
		UserID: userID,
		Name:   strings.TrimSpace(body.Name),
		Query:  query,
	}
	if err := h.viewRepo.Upsert(v); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Err(500, err.Error()))
		return
	}
	saved, err := h.viewRepo.GetByNameForUser(v.Name, userID)
	if err != nil {
		saved = v
	}
	c.JSON(http.StatusOK, dto.OK(saved))
}

func (h *SavedViewHandler) Delete(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	userID := middleware.GetUserID(c)
	affected, err := h.viewRepo.DeleteForUser(id, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Err(500, err.Error()))
		return
	}
	if affected == 0 {
		c.JSON(http.StatusNotFound, dto.Err(404, "view not found"))
		return
	}
	c.JSON(http.StatusOK, dto.OK(nil))
}
