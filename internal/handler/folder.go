package handler

import (
	"context"
	"net/http"

	"github.com/stpnv0/Shortener/internal/domain"
	"github.com/stpnv0/Shortener/internal/handler/dto"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/logger"
)

type (
	FolderService interface {
		CreateFolder(ctx context.Context, userID int, name string) (*domain.Folder, error)
		GetFolder(ctx context.Context, userID, id int) (*domain.Folder, error)
		ListFolders(ctx context.Context, userID, limit, offset int) ([]domain.Folder, error)
		UpdateFolder(ctx context.Context, userID, id int, name string) (*domain.Folder, error)
		DeleteFolder(ctx context.Context, userID, id int) error
	}

	FolderHandler struct {
		service FolderService
		log     logger.Logger
	}
)

func NewFolderHandler(service FolderService, log logger.Logger) *FolderHandler {
	return &FolderHandler{
		service: service,
		log:     log,
	}
}

func (h *FolderHandler) Create(c *ginext.Context) {
	userID := currentUserID(c)
	var req dto.CreateFolderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ginext.H{"error": "invalid request body"})
		return
	}
	folder, err := h.service.CreateFolder(c.Request.Context(), userID, req.Name)
	if err != nil {
		writeError(c, err, h.log, "failed to create folder")
		return
	}
	c.JSON(http.StatusCreated, folderResponse(folder))
}

func (h *FolderHandler) Get(c *ginext.Context) {
	userID := currentUserID(c)
	id, ok := parseID(c)
	if !ok {
		return
	}
	folder, err := h.service.GetFolder(c.Request.Context(), userID, id)
	if err != nil {
		writeError(c, err, h.log, "failed to get folder")
		return
	}
	c.JSON(http.StatusOK, folderResponse(folder))
}

func (h *FolderHandler) List(c *ginext.Context) {
	userID := currentUserID(c)
	limit, offset, ok := pagination(c)
	if !ok {
		return
	}
	folders, err := h.service.ListFolders(c.Request.Context(), userID, limit, offset)
	if err != nil {
		writeError(c, err, h.log, "failed to list folders")
		return
	}
	items := make([]dto.FolderResponse, 0, len(folders))
	for i := range folders {
		items = append(items, folderResponse(&folders[i]))
	}
	c.JSON(http.StatusOK, dto.FolderListResponse{Items: items, Limit: limit, Offset: offset})
}

func (h *FolderHandler) Update(c *ginext.Context) {
	userID := currentUserID(c)
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req dto.UpdateFolderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ginext.H{"error": "invalid request body"})
		return
	}
	folder, err := h.service.UpdateFolder(c.Request.Context(), userID, id, req.Name)
	if err != nil {
		writeError(c, err, h.log, "failed to update folder")
		return
	}
	c.JSON(http.StatusOK, folderResponse(folder))
}

func (h *FolderHandler) Delete(c *ginext.Context) {
	userID := currentUserID(c)
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := h.service.DeleteFolder(c.Request.Context(), userID, id); err != nil {
		writeError(c, err, h.log, "failed to delete folder")
		return
	}
	c.Status(http.StatusNoContent)
}

func folderResponse(folder *domain.Folder) dto.FolderResponse {
	return dto.FolderResponse{
		ID:        folder.ID,
		UserID:    folder.UserID,
		Name:      folder.Name,
		CreatedAt: folder.CreatedAt,
		UpdatedAt: folder.UpdatedAt,
	}
}
