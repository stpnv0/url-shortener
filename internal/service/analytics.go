package service

import (
	"context"
	"fmt"

	"github.com/stpnv0/Shortener/internal/domain"
	"golang.org/x/sync/errgroup"
)

type ClickRepository interface {
	Record(ctx context.Context, linkID int, userAgent, ipAddress string) error
	CountByLinkID(ctx context.Context, linkID int) (int, error)
	DailyStats(ctx context.Context, linkID int) ([]domain.DailyStats, error)
	MonthlyStats(ctx context.Context, linkID int) ([]domain.MonthlyStats, error)
	UserAgentStats(ctx context.Context, linkID int) ([]domain.UserAgentStats, error)
}

type LinkResolver interface {
	ResolveLink(ctx context.Context, shortCode string) (*domain.Link, error)
}

type AnalyticsService struct {
	clickRepo ClickRepository
	linkSvc   LinkResolver
}

func NewAnalyticsService(clickRepo ClickRepository, linkSvc LinkResolver) *AnalyticsService {
	return &AnalyticsService{
		clickRepo: clickRepo,
		linkSvc:   linkSvc,
	}
}

// RecordClick stores the transition event asynchronously
func (s *AnalyticsService) RecordClick(ctx context.Context, linkID int, userAgent, ipAddress string) error {
	if err := s.clickRepo.Record(ctx, linkID, userAgent, ipAddress); err != nil {
		return fmt.Errorf("recording click: %w", err)
	}
	return nil
}

// GetAnalytics возвращает аналитику для указанного короткого кода
func (s *AnalyticsService) GetAnalytics(ctx context.Context, shortCode string) (*domain.AnalyticsReport, error) {
	link, err := s.linkSvc.ResolveLink(ctx, shortCode)
	if err != nil {
		return nil, err
	}

	var (
		totalClicks int
		dailyStat   []domain.DailyStats
		monthlyStat []domain.MonthlyStats
		userAgents  []domain.UserAgentStats
	)

	g, gCtx := errgroup.WithContext(ctx)

	g.Go(func() error {
		var e error
		totalClicks, e = s.clickRepo.CountByLinkID(gCtx, link.ID)
		return e
	})
	g.Go(func() error {
		var e error
		dailyStat, e = s.clickRepo.DailyStats(gCtx, link.ID)
		return e
	})
	g.Go(func() error {
		var e error
		monthlyStat, e = s.clickRepo.MonthlyStats(gCtx, link.ID)
		return e
	})
	g.Go(func() error {
		var e error
		userAgents, e = s.clickRepo.UserAgentStats(gCtx, link.ID)
		return e
	})

	if err = g.Wait(); err != nil {
		return nil, fmt.Errorf("fetching analytics: %w", err)
	}

	return &domain.AnalyticsReport{
		Link:        *link,
		TotalClicks: totalClicks,
		Daily:       orEmpty(dailyStat),
		Monthly:     orEmpty(monthlyStat),
		UserAgents:  orEmpty(userAgents),
	}, nil
}

func orEmpty[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
