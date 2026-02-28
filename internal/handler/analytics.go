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

type AnalyticsProvider interface {
	GetAnalytics(ctx context.Context, shortCode string) (*domain.AnalyticsReport, error)
}

type AnalyticsHandler struct {
	provider AnalyticsProvider
	log      logger.Logger
}

func NewAnalyticsHandler(provider AnalyticsProvider, log logger.Logger) *AnalyticsHandler {
	return &AnalyticsHandler{provider: provider, log: log}
}

// GetAnalytics - GET /analytics/:short_url — returns click statistics
func (h *AnalyticsHandler) GetAnalytics(c *ginext.Context) {
	shortCode := c.Param("short_url")
	if shortCode == "" {
		c.JSON(http.StatusBadRequest, ginext.H{"error": "short URL required"})
		return
	}

	analytics, err := h.provider.GetAnalytics(c.Request.Context(), shortCode)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, ginext.H{"error": "short link not found"})
			return
		}
		h.log.LogAttrs(c.Request.Context(), logger.ErrorLevel, "failed to get analytics",
			logger.String("error", err.Error()),
			logger.String("short_code", shortCode),
		)
		c.JSON(http.StatusInternalServerError, ginext.H{"error": "internal server error"})
		return
	}

	response := toAnalyticsResponse(analytics)
	c.JSON(http.StatusOK, response)
}

func toAnalyticsResponse(analytics *domain.AnalyticsReport) *dto.AnalyticsResponse {
	return &dto.AnalyticsResponse{
		Link: dto.LinkInfo{
			ShortCode:   analytics.Link.ShortCode,
			OriginalURL: analytics.Link.OriginalURL,
			CreatedAt:   analytics.Link.CreatedAt,
		},
		TotalClicks: analytics.TotalClicks,
		Daily: convertSlice(analytics.Daily, func(d domain.DailyStats) dto.DailyStats {
			return dto.DailyStats{Date: d.Date, Count: d.Count}
		}),
		Monthly: convertSlice(analytics.Monthly, func(m domain.MonthlyStats) dto.MonthlyStats {
			return dto.MonthlyStats{Month: m.Month, Count: m.Count}
		}),
		UserAgents: convertSlice(analytics.UserAgents, func(ua domain.UserAgentStats) dto.UserAgentStats {
			return dto.UserAgentStats{UserAgent: ua.UserAgent, Count: ua.Count}
		}),
	}
}

func convertSlice[T, U any](src []T, fn func(T) U) []U {
	if src == nil {
		return []U{}
	}
	dst := make([]U, len(src))
	for i, v := range src {
		dst[i] = fn(v)
	}
	return dst
}
