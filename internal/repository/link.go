package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/lib/pq"
	"github.com/stpnv0/Shortener/internal/domain"
	"github.com/wb-go/wbf/dbpg"
	"github.com/wb-go/wbf/retry"
)

const pgUniqueViolation = "23505"

type LinkRepository struct {
	db       *dbpg.DB
	strategy retry.Strategy
}

func NewLinkRepository(db *dbpg.DB) *LinkRepository {
	return &LinkRepository{
		db: db,
		strategy: retry.Strategy{
			Attempts: 3,
			Delay:    500 * time.Millisecond,
			Backoff:  2,
		},
	}
}

func (r *LinkRepository) Create(ctx context.Context, shortCode, originalURL string, isCustom bool) (*domain.Link, error) {
	query := `INSERT INTO links (short_code, original_url, is_custom)
			VALUES ($1, $2, $3)
			RETURNING id, short_code, original_url, is_custom, created_at`

	row := r.db.QueryRowContext(ctx, query, shortCode, originalURL, isCustom)

	var l domain.Link
	if err := row.Scan(&l.ID, &l.ShortCode, &l.OriginalURL, &l.IsCustom, &l.CreatedAt); err != nil {
		if isUniqueViolation(err) {
			return nil, domain.ErrDuplicate
		}
		return nil, err
	}

	return &l, nil
}

func (r *LinkRepository) GetByShortCode(ctx context.Context, shortCode string) (*domain.Link, error) {
	query := `SELECT id, short_code, original_url, is_custom, created_at
			  FROM links 
			  WHERE short_code=$1`

	row := r.db.QueryRowContext(ctx, query, shortCode)

	var l domain.Link
	err := row.Scan(&l.ID, &l.ShortCode, &l.OriginalURL, &l.IsCustom, &l.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &l, nil
}

func isUniqueViolation(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && string(pqErr.Code) == pgUniqueViolation
}
