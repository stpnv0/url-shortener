package repository

import (
	"context"
	"errors"

	"github.com/stpnv0/Shortener/internal/domain"
	"github.com/wb-go/wbf/dbpg"
)

type LinkRepository struct {
	db *dbpg.DB
}

func NewLinkRepository(db *dbpg.DB) *LinkRepository {
	return &LinkRepository{db: db}
}

func (r *LinkRepository) Create(ctx context.Context, userID int, folderID *int, code, url string, isCustom bool) (*domain.Link, error) {
	query := `INSERT INTO links (user_id, folder_id, short_code, original_url, is_custom)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, user_id, folder_id, short_code, original_url, is_custom, is_active, created_at, updated_at`
	link, err := scanLink(r.db.Master.QueryRowContext(ctx, query, userID, folderID, code, url, isCustom))
	return link, postgresError(err, domain.ErrDuplicate, domain.ErrNotFound)
}

func (r *LinkRepository) GetByID(ctx context.Context, userID, id int) (*domain.Link, error) {
	query := `SELECT id, user_id, folder_id, short_code, original_url, is_custom, is_active, created_at, updated_at FROM links WHERE user_id = $1 AND id = $2`
	return scanLink(r.db.Master.QueryRowContext(ctx, query, userID, id))
}

func (r *LinkRepository) List(ctx context.Context, userID int, folderID *int, limit, offset int) (links []domain.Link, err error) {
	if folderID != nil {
		var exists bool
		if err := r.db.Master.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM folders WHERE user_id = $1 AND id = $2)`, userID, *folderID).Scan(&exists); err != nil {
			return nil, err
		}
		if !exists {
			return nil, domain.ErrNotFound
		}
	}
	query := `SELECT id, user_id, folder_id, short_code, original_url, is_custom, is_active, created_at, updated_at FROM links
		WHERE user_id = $1 AND ($2::int IS NULL OR folder_id = $2)
		ORDER BY created_at DESC, id DESC LIMIT $3 OFFSET $4`
	rows, err := r.db.Master.QueryContext(ctx, query, userID, folderID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer func() {
		err = errors.Join(err, rows.Close())
	}()

	links = make([]domain.Link, 0)
	for rows.Next() {
		link, err := scanLink(rows)
		if err != nil {
			return nil, err
		}
		links = append(links, *link)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return links, nil
}

func (r *LinkRepository) Update(ctx context.Context, userID, id int, input domain.UpdateLink) (*domain.Link, error) {
	query := `UPDATE links SET
		original_url = COALESCE($3, original_url),
		folder_id = CASE WHEN $5 THEN NULL ELSE COALESCE($4, folder_id) END,
		is_active = COALESCE($6, is_active),
		updated_at = NOW()
		WHERE user_id = $1 AND id = $2
		RETURNING id, user_id, folder_id, short_code, original_url, is_custom, is_active, created_at, updated_at`
	link, err := scanLink(r.db.Master.QueryRowContext(ctx, query,
		userID, id, input.OriginalURL, input.FolderID, input.ClearFolder, input.IsActive))
	return link, postgresError(err, domain.ErrDuplicate, domain.ErrNotFound)
}

func (r *LinkRepository) Delete(ctx context.Context, userID, id int) error {
	result, err := r.db.Master.ExecContext(ctx, `DELETE FROM links WHERE user_id = $1 AND id = $2`, userID, id)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func scanLink(row interface{ Scan(...any) error }) (*domain.Link, error) {
	var link domain.Link
	err := row.Scan(&link.ID, &link.UserID, &link.FolderID, &link.ShortCode,
		&link.OriginalURL, &link.IsCustom, &link.IsActive, &link.CreatedAt, &link.UpdatedAt)
	if err != nil {
		return nil, postgresError(err, nil, nil)
	}
	return &link, nil
}

func (r *LinkRepository) GetByShortCode(ctx context.Context, code string) (*domain.Link, error) {
	query := `SELECT id, user_id, folder_id, short_code, original_url, is_custom, is_active, created_at, updated_at FROM links
		WHERE short_code = $1 AND is_active = TRUE AND EXISTS (
			SELECT 1 FROM users WHERE id = links.user_id AND deleted_at IS NULL
		)`
	return scanLink(r.db.Master.QueryRowContext(ctx, query, code))
}

func (r *LinkRepository) GetByShortCodeForOwner(ctx context.Context, userID int, code string) (*domain.Link, error) {
	query := `SELECT id, user_id, folder_id, short_code, original_url, is_custom, is_active, created_at, updated_at FROM links WHERE user_id = $1 AND short_code = $2`
	return scanLink(r.db.Master.QueryRowContext(ctx, query, userID, code))
}
