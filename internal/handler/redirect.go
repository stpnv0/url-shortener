package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/stpnv0/Shortener/internal/domain"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/logger"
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
	log        logger.Logger
}

func NewRedirectHandler(redirector LinkRedirector, recorder ClickRecorder, log logger.Logger) *RedirectHandler {
	return &RedirectHandler{
		redirector: redirector,
		recorder:   recorder,
		log:        log,
	}
}

// Redirect - GET /s/:short_url — redirects to the original URL.
func (h *RedirectHandler) Redirect(c *ginext.Context) {
	shortCode := c.Param("short_url")
	if shortCode == "" {
		c.JSON(http.StatusBadRequest, ginext.H{"error": "short URL is required"})
		return
	}

	ctx := c.Request.Context()

	h.log.LogAttrs(ctx, logger.DebugLevel, "redirect request received",
		logger.String("short_code", shortCode),
		logger.String("ip", c.ClientIP()),
	)

	link, err := h.redirector.ResolveLink(ctx, shortCode)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			h.log.LogAttrs(ctx, logger.InfoLevel, "link not found",
				logger.String("short_code", shortCode),
			)
			c.JSON(http.StatusNotFound, ginext.H{"error": "short link not found"})
			return
		}
		h.log.LogAttrs(ctx, logger.ErrorLevel, "failed to resolve link",
			logger.String("error", err.Error()),
			logger.String("short_code", shortCode),
		)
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
