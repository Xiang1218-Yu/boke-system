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
	data, err := h.svc.List(middleware.GetUserID(c))
	if err != nil {
		ae, _ := appErr.As(err)
		c.JSON(ae.Code, dto.Err(ae.Code, ae.Message))
		return
	}
	c.JSON(http.StatusOK, dto.OK(data))
}

func (h *SavedSearchHandler) Create(c *gin.Context) {
	var body dto.SavedSearchCreateDTO
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, dto.Err(400, err.Error()))
		return
	}
	res, err := h.svc.Create(middleware.GetUserID(c), &service.SavedSearchRequest{
		Name:   body.Name,
		Params: body.Params,
	})
	if err != nil {
		ae, _ := appErr.As(err)
		c.JSON(ae.Code, dto.Err(ae.Code, ae.Message))
		return
	}
	c.JSON(http.StatusOK, dto.OK(res))
}

func (h *SavedSearchHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Err(400, "invalid id"))
		return
	}
	if err := h.svc.Delete(id, middleware.GetUserID(c)); err != nil {
		ae, _ := appErr.As(err)
		c.JSON(ae.Code, dto.Err(ae.Code, ae.Message))
		return
	}
	c.JSON(http.StatusOK, dto.OK(nil))
}
