package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/stpnv0/Shortener/internal/domain"
	"github.com/stpnv0/Shortener/internal/handler/dto"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/logger"
)

type LinkShortener interface {
	CreateLink(ctx context.Context, originalURL, customAlias string) (shortURL, shortCode string, err error)
}

type LinkHandler struct {
	shortener LinkShortener
	log       logger.Logger
}

func NewLinkHandler(shortener LinkShortener, log logger.Logger) *LinkHandler {
	return &LinkHandler{shortener: shortener, log: log}
}

// Shorten - POST /shorten — creating a new short link
func (h *LinkHandler) Shorten(c *ginext.Context) {
	var req dto.ShortenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ginext.H{
			"error": "Invalid request body",
		})
		return
	}

	shortURL, shortCode, err := h.shortener.CreateLink(c.Request.Context(), req.URL, req.CustomAlias)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidURL):
			c.JSON(http.StatusBadRequest, ginext.H{"error": err.Error()})
		case errors.Is(err, domain.ErrInvalidAlias):
			c.JSON(http.StatusBadRequest, ginext.H{"error": err.Error()})
		case errors.Is(err, domain.ErrDuplicate):
			c.JSON(http.StatusConflict, ginext.H{"error": "that alias is already taken"})
		case errors.Is(err, domain.ErrFailedGenerate):
			c.JSON(http.StatusInternalServerError, ginext.H{"error": "failed to generate short URL, try again"})
		default:
			h.log.LogAttrs(c.Request.Context(), logger.ErrorLevel, "failed to create link",
				logger.String("error", err.Error()),
			)
			c.JSON(http.StatusInternalServerError, ginext.H{"error": "internal server error"})
		}
		return
	}

	c.JSON(http.StatusCreated, dto.ShortenResponse{ShortURL: shortURL, ShortCode: shortCode})
}
