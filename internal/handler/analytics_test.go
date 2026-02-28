package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stpnv0/Shortener/internal/domain"
	"github.com/stpnv0/Shortener/internal/handler/dto"
	"github.com/stpnv0/Shortener/internal/handler/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestGetAnalytics_Success(t *testing.T) {
	provider := mocks.NewMockAnalyticsProvider(t)
	log := newTestLogger(t)
	h := NewAnalyticsHandler(provider, log)

	now := time.Now()
	report := &domain.AnalyticsReport{
		Link: domain.Link{
			ShortCode:   "abc1234",
			OriginalURL: "https://example.com",
			CreatedAt:   now,
		},
		TotalClicks: 42,
		Daily:       []domain.DailyStats{{Date: "2026-02-28", Count: 10}},
		Monthly:     []domain.MonthlyStats{{Month: "2026-02", Count: 42}},
		UserAgents:  []domain.UserAgentStats{{UserAgent: "Mozilla/5.0", Count: 30}},
	}

	provider.EXPECT().
		GetAnalytics(mock.Anything, "abc1234").
		Return(report, nil)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/analytics/abc1234", nil)
	c.Params = gin.Params{{Key: "short_url", Value: "abc1234"}}

	h.GetAnalytics(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp dto.AnalyticsResponse
	assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, 42, resp.TotalClicks)
	assert.Equal(t, "abc1234", resp.Link.ShortCode)
	assert.Len(t, resp.Daily, 1)
	assert.Len(t, resp.Monthly, 1)
	assert.Len(t, resp.UserAgents, 1)
}

func TestGetAnalytics_NotFound(t *testing.T) {
	provider := mocks.NewMockAnalyticsProvider(t)
	log := newTestLogger(t)
	h := NewAnalyticsHandler(provider, log)

	provider.EXPECT().
		GetAnalytics(mock.Anything, "missing").
		Return(nil, domain.ErrNotFound)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/analytics/missing", nil)
	c.Params = gin.Params{{Key: "short_url", Value: "missing"}}

	h.GetAnalytics(c)

	assert.Equal(t, http.StatusNotFound, w.Code)

	var resp map[string]string
	assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "short link not found", resp["error"])
}

func TestGetAnalytics_InternalError(t *testing.T) {
	provider := mocks.NewMockAnalyticsProvider(t)
	log := newTestLogger(t)
	h := NewAnalyticsHandler(provider, log)

	provider.EXPECT().
		GetAnalytics(mock.Anything, "abc1234").
		Return(nil, errors.New("db error"))

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/analytics/abc1234", nil)
	c.Params = gin.Params{{Key: "short_url", Value: "abc1234"}}

	h.GetAnalytics(c)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
