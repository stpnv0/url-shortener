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
	"github.com/stretchr/testify/require"
)

type analyticsLinkRepositoryFunc func(context.Context, int, string) (*domain.Link, error)

func (f analyticsLinkRepositoryFunc) GetByShortCodeForOwner(ctx context.Context, userID int, code string) (*domain.Link, error) {
	return f(ctx, userID, code)
}

func TestRecordClick_Success(t *testing.T) {
	clickRepo := mocks.NewMockClickRepository(t)
	svc := NewAnalyticsService(clickRepo, nil)

	clickRepo.EXPECT().
		Record(mock.Anything, 1, "Mozilla/5.0", "127.0.0.1").
		Return(nil)

	err := svc.RecordClick(t.Context(), 1, "Mozilla/5.0", "127.0.0.1")

	assert.NoError(t, err)
}

func TestRecordClick_Error(t *testing.T) {
	clickRepo := mocks.NewMockClickRepository(t)
	svc := NewAnalyticsService(clickRepo, nil)

	clickRepo.EXPECT().
		Record(mock.Anything, 1, "Mozilla/5.0", "127.0.0.1").
		Return(errors.New("db error"))

	err := svc.RecordClick(t.Context(), 1, "Mozilla/5.0", "127.0.0.1")

	assert.ErrorContains(t, err, "recording click")
}

func TestGetAnalytics_Success(t *testing.T) {
	clickRepo := mocks.NewMockClickRepository(t)
	ownerID := 7
	link := &domain.Link{
		ID:          1,
		UserID:      ownerID,
		ShortCode:   "abc1234",
		OriginalURL: "https://example.com",
		CreatedAt:   time.Now(),
	}
	linkRepo := analyticsLinkRepositoryFunc(func(ctx context.Context, userID int, code string) (*domain.Link, error) {
		assert.Equal(t, t.Context(), ctx)
		assert.Equal(t, ownerID, userID)
		assert.Equal(t, link.ShortCode, code)
		return link, nil
	})
	svc := NewAnalyticsService(clickRepo, linkRepo)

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

	report, err := svc.GetAnalytics(t.Context(), ownerID, link.ShortCode)

	require.NoError(t, err)
	require.NotNil(t, report)
	assert.Equal(t, 42, report.TotalClicks)
	assert.Equal(t, *link, report.Link)
	assert.Len(t, report.Daily, 1)
	assert.Len(t, report.Monthly, 1)
	assert.Len(t, report.UserAgents, 1)
}

func TestGetAnalytics_LinkNotFound(t *testing.T) {
	linkRepo := analyticsLinkRepositoryFunc(func(context.Context, int, string) (*domain.Link, error) {
		return nil, domain.ErrNotFound
	})

	_, err := NewAnalyticsService(mocks.NewMockClickRepository(t), linkRepo).GetAnalytics(t.Context(), 7, "missing")
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestGetAnalytics_StatsError(t *testing.T) {
	clickRepo := mocks.NewMockClickRepository(t)
	ownerID := 7
	linkRepo := analyticsLinkRepositoryFunc(func(context.Context, int, string) (*domain.Link, error) {
		return &domain.Link{ID: 1, UserID: ownerID, ShortCode: "abc1234"}, nil
	})
	svc := NewAnalyticsService(clickRepo, linkRepo)

	dbErr := errors.New("db error")
	clickRepo.EXPECT().
		CountByLinkID(mock.Anything, 1).
		Return(0, dbErr)

	clickRepo.EXPECT().
		DailyStats(mock.Anything, 1).
		Return(nil, nil)

	clickRepo.EXPECT().
		MonthlyStats(mock.Anything, 1).
		Return(nil, nil)

	clickRepo.EXPECT().
		UserAgentStats(mock.Anything, 1).
		Return(nil, nil)

	report, err := svc.GetAnalytics(t.Context(), ownerID, "abc1234")

	assert.ErrorIs(t, err, dbErr)
	assert.ErrorContains(t, err, "fetching analytics")
	assert.Nil(t, report)
}
