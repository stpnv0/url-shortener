package handler

import (
	"context"
	"net/http"
	"strconv"

	"github.com/stpnv0/Shortener/internal/domain"
	"github.com/stpnv0/Shortener/internal/handler/dto"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/logger"
)

type (
	LinkService interface {
		CreateLink(ctx context.Context, userID int, rawURL, alias string, folderID *int) (*domain.Link, error)
		GetLink(ctx context.Context, userID, id int) (*domain.Link, error)
		ListLinks(ctx context.Context, userID int, folderID *int, limit, offset int) ([]domain.Link, error)
		UpdateLink(ctx context.Context, userID, id int, input domain.UpdateLink) (*domain.Link, error)
		DeleteLink(ctx context.Context, userID, id int) error
		ShortURL(code string) string
	}

	LinkHandler struct {
		service LinkService
		log     logger.Logger
	}
)

func NewLinkHandler(service LinkService, log logger.Logger) *LinkHandler {
	return &LinkHandler{
		service: service,
		log:     log,
	}
}

func (h *LinkHandler) Shorten(c *ginext.Context) {
	userID := currentUserID(c)
	var req dto.ShortenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, domain.ErrInvalidInput, h.log, "create link")
		return
	}
	link, err := h.service.CreateLink(c.Request.Context(), userID, req.URL, req.CustomAlias, req.FolderID)
	if err != nil {
		writeError(c, err, h.log, "create link")
		return
	}
	c.JSON(http.StatusCreated, h.response(link))
}

func (h *LinkHandler) Get(c *ginext.Context) {
	userID := currentUserID(c)
	id, ok := parseID(c)
	if !ok {
		return
	}
	link, err := h.service.GetLink(c.Request.Context(), userID, id)
	if err != nil {
		writeError(c, err, h.log, "get link")
		return
	}
	c.JSON(http.StatusOK, h.response(link))
}

func (h *LinkHandler) List(c *ginext.Context) {
	userID := currentUserID(c)
	limit, offset, ok := pagination(c)
	if !ok {
		return
	}
	var folderID *int
	if values, exists := c.Request.URL.Query()["folder_id"]; exists {
		id, err := strconv.Atoi(values[0])
		if err != nil || id <= 0 {
			writeError(c, domain.ErrInvalidInput, h.log, "list links")
			return
		}
		folderID = &id
	}
	links, err := h.service.ListLinks(c.Request.Context(), userID, folderID, limit, offset)
	if err != nil {
		writeError(c, err, h.log, "list links")
		return
	}
	items := make([]dto.LinkResponse, 0, len(links))
	for i := range links {
		items = append(items, h.response(&links[i]))
	}
	c.JSON(http.StatusOK, dto.LinkListResponse{Items: items, Limit: limit, Offset: offset})
}

func (h *LinkHandler) Update(c *ginext.Context) {
	userID := currentUserID(c)
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req dto.UpdateLinkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, domain.ErrInvalidInput, h.log, "update link")
		return
	}
	link, err := h.service.UpdateLink(c.Request.Context(), userID, id, domain.UpdateLink{
		OriginalURL: req.URL, FolderID: req.FolderID, ClearFolder: req.ClearFolder, IsActive: req.IsActive,
	})
	if err != nil {
		writeError(c, err, h.log, "update link")
		return
	}
	c.JSON(http.StatusOK, h.response(link))
}

func (h *LinkHandler) Delete(c *ginext.Context) {
	userID := currentUserID(c)
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := h.service.DeleteLink(c.Request.Context(), userID, id); err != nil {
		writeError(c, err, h.log, "delete link")
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *LinkHandler) response(link *domain.Link) dto.LinkResponse {
	return dto.LinkResponse{
		ID:          link.ID,
		UserID:      link.UserID,
		FolderID:    link.FolderID,
		ShortCode:   link.ShortCode,
		ShortURL:    h.service.ShortURL(link.ShortCode),
		OriginalURL: link.OriginalURL,
		IsActive:    link.IsActive,
		IsCustom:    link.IsCustom,
		CreatedAt:   link.CreatedAt,
		UpdatedAt:   link.UpdatedAt,
	}
}
