package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stpnv0/Shortener/internal/domain"
	"github.com/stpnv0/Shortener/internal/service/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestRecordClick_Success(t *testing.T) {
	clickRepo := mocks.NewMockClickRepository(t)
	linkSvc := mocks.NewMockLinkResolver(t)

	svc := NewAnalyticsService(clickRepo, linkSvc)

	clickRepo.EXPECT().
		Record(mock.Anything, 1, "Mozilla/5.0", "127.0.0.1").
		Return(nil)

	err := svc.RecordClick(context.Background(), 1, "Mozilla/5.0", "127.0.0.1")

	assert.NoError(t, err)
}

func TestRecordClick_Error(t *testing.T) {
	clickRepo := mocks.NewMockClickRepository(t)
	linkSvc := mocks.NewMockLinkResolver(t)

	svc := NewAnalyticsService(clickRepo, linkSvc)

	clickRepo.EXPECT().
		Record(mock.Anything, 1, "Mozilla/5.0", "127.0.0.1").
		Return(errors.New("db error"))

	err := svc.RecordClick(context.Background(), 1, "Mozilla/5.0", "127.0.0.1")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "recording click")
}

func TestGetAnalytics_Success(t *testing.T) {
	clickRepo := mocks.NewMockClickRepository(t)
	linkSvc := mocks.NewMockLinkResolver(t)

	svc := NewAnalyticsService(clickRepo, linkSvc)

	link := &domain.Link{
		ID:          1,
		ShortCode:   "abc1234",
		OriginalURL: "https://example.com",
		CreatedAt:   time.Now(),
	}

	linkSvc.EXPECT().
		ResolveLink(mock.Anything, "abc1234").
		Return(link, nil)

	clickRepo.EXPECT().
		CountByLinkID(mock.Anything, 1).
		Return(42, nil)

	clickRepo.EXPECT().
		DailyStats(mock.Anything, 1).
		Return([]domain.DailyStats{{Date: "2026-02-28", Count: 10}}, nil)

	clickRepo.EXPECT().
		MonthlyStats(mock.Anything, 1).
		Return([]domain.MonthlyStats{{Month: "2026-02", Count: 42}}, nil)

	clickRepo.EXPECT().
		UserAgentStats(mock.Anything, 1).
		Return([]domain.UserAgentStats{{UserAgent: "Mozilla/5.0", Count: 30}}, nil)

	report, err := svc.GetAnalytics(context.Background(), "abc1234")

	assert.NoError(t, err)
	assert.Equal(t, 42, report.TotalClicks)
	assert.Equal(t, *link, report.Link)
	assert.Len(t, report.Daily, 1)
	assert.Len(t, report.Monthly, 1)
	assert.Len(t, report.UserAgents, 1)
}

func TestGetAnalytics_LinkNotFound(t *testing.T) {
	clickRepo := mocks.NewMockClickRepository(t)
	linkSvc := mocks.NewMockLinkResolver(t)

	svc := NewAnalyticsService(clickRepo, linkSvc)

	linkSvc.EXPECT().
		ResolveLink(mock.Anything, "missing").
		Return(nil, domain.ErrNotFound)

	_, err := svc.GetAnalytics(context.Background(), "missing")

	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestGetAnalytics_StatsError(t *testing.T) {
	clickRepo := mocks.NewMockClickRepository(t)
	linkSvc := mocks.NewMockLinkResolver(t)

	svc := NewAnalyticsService(clickRepo, linkSvc)

	link := &domain.Link{ID: 1, ShortCode: "abc1234"}

	linkSvc.EXPECT().
		ResolveLink(mock.Anything, "abc1234").
		Return(link, nil)

	clickRepo.EXPECT().
		CountByLinkID(mock.Anything, 1).
		Return(0, errors.New("db error"))

	// Other stats may or may not be called depending on goroutine ordering,
	// so we use Maybe() for them.
	clickRepo.EXPECT().
		DailyStats(mock.Anything, 1).
		Return(nil, nil).Maybe()

	clickRepo.EXPECT().
		MonthlyStats(mock.Anything, 1).
		Return(nil, nil).Maybe()

	clickRepo.EXPECT().
		UserAgentStats(mock.Anything, 1).
		Return(nil, nil).Maybe()

	_, err := svc.GetAnalytics(context.Background(), "abc1234")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "fetching analytics")
}
