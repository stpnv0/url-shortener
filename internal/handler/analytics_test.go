package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stpnv0/Shortener/internal/domain"
	"github.com/stpnv0/Shortener/internal/middleware"
	"github.com/stretchr/testify/assert"
)

type analyticsProviderFunc func(context.Context, int, string) (*domain.AnalyticsReport, error)

func (f analyticsProviderFunc) GetAnalytics(ctx context.Context, userID int, shortCode string) (*domain.AnalyticsReport, error) {
	return f(ctx, userID, shortCode)
}

func newAnalyticsTestContext(t *testing.T, userID int, shortCode string) (*httptest.ResponseRecorder, *gin.Context) {
	t.Helper()
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/analytics/"+shortCode, nil)
	c.Params = gin.Params{{Key: "short_url", Value: shortCode}}
	c.Set(middleware.CurrentUserKey, &domain.User{ID: userID})
	return w, c
}

func TestGetAnalytics_Success(t *testing.T) {
	const ownerID = 7
	w, c := newAnalyticsTestContext(t, ownerID, "abc1234")
	provider := analyticsProviderFunc(func(ctx context.Context, userID int, shortCode string) (*domain.AnalyticsReport, error) {
		assert.Equal(t, c.Request.Context(), ctx)
		assert.Equal(t, ownerID, userID)
		assert.Equal(t, "abc1234", shortCode)
		return &domain.AnalyticsReport{
			Link: domain.Link{
				ShortCode:   "abc1234",
				OriginalURL: "https://example.com",
				CreatedAt:   time.Date(2026, time.February, 1, 0, 0, 0, 0, time.UTC),
			},
			TotalClicks: 42,
			Daily:       []domain.DailyStats{{Date: "2026-02-28", Count: 10}},
			Monthly:     []domain.MonthlyStats{{Month: "2026-02", Count: 42}},
			UserAgents:  []domain.UserAgentStats{{UserAgent: "Mozilla/5.0", Count: 30}},
		}, nil
	})

	NewAnalyticsHandler(provider, newTestLogger(t)).GetAnalytics(c)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `{
		"link": {"short_code": "abc1234", "original_url": "https://example.com", "created_at": "2026-02-01T00:00:00Z"},
		"total_clicks": 42,
		"daily": [{"date": "2026-02-28", "count": 10}],
		"monthly": [{"month": "2026-02", "count": 42}],
		"user_agents": [{"user_agent": "Mozilla/5.0", "count": 30}]
	}`, w.Body.String())
}

func TestGetAnalytics_NotFound(t *testing.T) {
	provider := analyticsProviderFunc(func(_ context.Context, userID int, shortCode string) (*domain.AnalyticsReport, error) {
		assert.Equal(t, 11, userID)
		assert.Equal(t, "abc1234", shortCode)
		return nil, domain.ErrNotFound
	})
	w, c := newAnalyticsTestContext(t, 11, "abc1234")

	NewAnalyticsHandler(provider, newTestLogger(t)).GetAnalytics(c)

	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.JSONEq(t, `{"error":"short link not found"}`, w.Body.String())
}

func TestGetAnalytics_InternalError(t *testing.T) {
	provider := analyticsProviderFunc(func(context.Context, int, string) (*domain.AnalyticsReport, error) {
		return nil, errors.New("db error")
	})
	w, c := newAnalyticsTestContext(t, 7, "abc1234")

	NewAnalyticsHandler(provider, newTestLogger(t)).GetAnalytics(c)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.JSONEq(t, `{"error":"internal server error"}`, w.Body.String())
}
