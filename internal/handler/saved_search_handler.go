package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"podcast-platform/api/dto"
	"podcast-platform/internal/middleware"
	"podcast-platform/internal/service"
	appErr "podcast-platform/pkg/errors"
)

type SavedSearchHandler struct {
	svc *service.SavedSearchService
}

func NewSavedSearchHandler(svc *service.SavedSearchService) *SavedSearchHandler {
	return &SavedSearchHandler{svc: svc}
}

func (h *SavedSearchHandler) List(c *gin.Context) {
	userID := middleware.GetUserID(c)
	data, err := h.svc.List(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Err(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.OK(data))
}

func (h *SavedSearchHandler) Save(c *gin.Context) {
	var body dto.SavedSearchDTO
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, dto.Err(400, err.Error()))
		return
	}
	userID := middleware.GetUserID(c)
	ss, err := h.svc.Save(userID, body.Name, body.Query)
	if err != nil {
		ae, _ := appErr.As(err)
		c.JSON(ae.Code, dto.Err(ae.Code, ae.Message))
		return
	}
	c.JSON(http.StatusOK, dto.OK(ss))
}

func (h *SavedSearchHandler) Delete(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	userID := middleware.GetUserID(c)
	if err := h.svc.Delete(id, userID); err != nil {
		ae, _ := appErr.As(err)
		c.JSON(ae.Code, dto.Err(ae.Code, ae.Message))
		return
	}
	c.JSON(http.StatusOK, dto.OK(nil))
}
