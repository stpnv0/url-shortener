package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/stpnv0/Shortener/internal/domain"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"
)

type LinkRedirector interface {
	ResolveLink(ctx context.Context, shortCode string) (*domain.Link, error)
}

type ClickRecorder interface {
	RecordAsync(linkID int, userAgent, ipAddress string)
}

type RedirectHandler struct {
	redirector LinkRedirector
	recorder   ClickRecorder
}

func NewRedirectHandler(redirector LinkRedirector, recorder ClickRecorder) *RedirectHandler {
	return &RedirectHandler{
		redirector: redirector,
		recorder:   recorder,
	}
}

// Redirect - GET /s/:short_url — redirects to the original URL.
func (h *RedirectHandler) Redirect(c *ginext.Context) {
	shortCode := c.Param("short_url")
	if shortCode == "" {
		c.JSON(http.StatusBadRequest, ginext.H{"error": "short URL is required"})
		return
	}

	zlog.Logger.Debug().Str("short_code", shortCode).Str("ip", c.ClientIP()).Msg("redirect request received")

	link, err := h.redirector.ResolveLink(c.Request.Context(), shortCode)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			zlog.Logger.Info().Str("short_code", shortCode).Msg("link not found")
			c.JSON(http.StatusNotFound, ginext.H{"error": "short link not found"})
			return
		}
		zlog.Logger.Error().Err(err).Str("short_code", shortCode).Msg("failed to resolve link")
		c.JSON(http.StatusInternalServerError, ginext.H{"error": "internal server error"})
		return
	}

	h.recorder.RecordAsync(link.ID, c.Request.UserAgent(), c.ClientIP())

	// Запрещаем браузеру и прокси кэшировать редирект, чтобы каждый переход
	// гарантированно проходил через сервер и учитывался в аналитике.
	c.Header("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	c.Header("Pragma", "no-cache")
	c.Header("Expires", "0")

	c.Redirect(http.StatusFound, link.OriginalURL)
}
