package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/stpnv0/Shortener/internal/domain"
	"github.com/wb-go/wbf/dbpg"
	"github.com/wb-go/wbf/retry"
)

type ClickRepository struct {
	db       *dbpg.DB
	strategy retry.Strategy
}

func NewClickRepository(db *dbpg.DB, strategy retry.Strategy) *ClickRepository {
	return &ClickRepository{
		db:       db,
		strategy: strategy,
	}
}

func (r *ClickRepository) Record(ctx context.Context, linkID int, userAgent, ipAddress string) error {
	query := `INSERT INTO clicks (link_id, user_agent, ip_address) 
			  VALUES ($1, $2, $3)`
	_, err := r.db.ExecWithRetry(ctx, r.strategy, query, linkID, userAgent, ipAddress)
	if err != nil {
		return fmt.Errorf("insert click: %w", err)
	}
	return nil
}

// CountByLinkID returns the total number of clicks for link
func (r *ClickRepository) CountByLinkID(ctx context.Context, linkID int) (int, error) {
	query := `SELECT COUNT(*) FROM clicks WHERE link_id = $1`
	row, err := r.db.QueryRowWithRetry(ctx, r.strategy, query, linkID)
	if err != nil {
		return 0, err
	}

	var count int
	if err := row.Scan(&count); err != nil {
		return 0, fmt.Errorf("count clicks: %w", err)
	}
	return count, nil
}

// DailyStats returns the number of clicks grouped by days (up to the last 30 days)
func (r *ClickRepository) DailyStats(ctx context.Context, linkID int) (res []domain.DailyStats, err error) {
	query := `SELECT DATE_TRUNC('day', clicked_at)::date AS day, COUNT(*) AS cnt
			  FROM clicks
			  WHERE link_id=$1
			  GROUP BY day
			  ORDER BY day DESC
			  LIMIT 30`

	rows, err := r.db.QueryWithRetry(ctx, r.strategy, query, linkID)
	if err != nil {
		return nil, err
	}
	defer func() {
		if closeErr := rows.Close(); closeErr != nil {
			err = errors.Join(err, closeErr)
		}
	}()

	res = make([]domain.DailyStats, 0, 30)
	for rows.Next() {
		var s domain.DailyStats
		var t time.Time
		if err = rows.Scan(&t, &s.Count); err != nil {
			return nil, err
		}
		s.Date = t.Format("2006-01-02")
		res = append(res, s)
	}

	return res, rows.Err()
}

// MonthlyStats returns the number of clicks grouped by month (up to the last 12 months)
func (r *ClickRepository) MonthlyStats(ctx context.Context, linkID int) (res []domain.MonthlyStats, err error) {
	query := `
		SELECT DATE_TRUNC('month', clicked_at)::date AS month, COUNT(*) AS cnt
		FROM clicks
		WHERE link_id = $1
		GROUP BY month
		ORDER BY month DESC
		LIMIT 12`

	rows, err := r.db.QueryWithRetry(ctx, r.strategy, query, linkID)
	if err != nil {
		return nil, err
	}
	defer func() {
		if closeErr := rows.Close(); closeErr != nil {
			err = errors.Join(err, closeErr)
		}
	}()

	res = make([]domain.MonthlyStats, 0, 12)
	for rows.Next() {
		var s domain.MonthlyStats
		var t time.Time
		if err = rows.Scan(&t, &s.Count); err != nil {
			return nil, err
		}
		s.Month = t.Format("2006-01")
		res = append(res, s)
	}
	return res, rows.Err()
}

// UserAgentStats returns the number of clicks grouped by User-Agent (top 20)
func (r *ClickRepository) UserAgentStats(ctx context.Context, linkID int) (res []domain.UserAgentStats, err error) {
	query := `
		SELECT user_agent, COUNT(*) AS cnt
		FROM clicks
		WHERE link_id = $1
		GROUP BY user_agent
		ORDER BY cnt DESC
		LIMIT 20`

	rows, err := r.db.QueryWithRetry(ctx, r.strategy, query, linkID)
	if err != nil {
		return nil, err
	}
	defer func() {
		if closeErr := rows.Close(); closeErr != nil {
			err = errors.Join(err, closeErr)
		}
	}()

	res = make([]domain.UserAgentStats, 0, 20)
	for rows.Next() {
		var s domain.UserAgentStats
		if err = rows.Scan(&s.UserAgent, &s.Count); err != nil {
			return nil, err
		}
		res = append(res, s)
	}
	return res, rows.Err()
}
