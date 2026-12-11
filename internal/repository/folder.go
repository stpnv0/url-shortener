package repository

import (
	"context"
	"errors"

	"github.com/stpnv0/Shortener/internal/domain"
	"github.com/wb-go/wbf/dbpg"
)

type FolderRepository struct {
	db *dbpg.DB
}

func NewFolderRepository(db *dbpg.DB) *FolderRepository {
	return &FolderRepository{db: db}
}

func (r *FolderRepository) Create(ctx context.Context, userID int, name string) (*domain.Folder, error) {
	row := r.db.Master.QueryRowContext(ctx, `INSERT INTO folders (user_id, name) VALUES ($1, $2)
		RETURNING id, user_id, name, created_at, updated_at`, userID, name)
	var folder domain.Folder
	if err := row.Scan(&folder.ID, &folder.UserID, &folder.Name, &folder.CreatedAt, &folder.UpdatedAt); err != nil {
		return nil, postgresError(err, domain.ErrConflict, domain.ErrConflict)
	}
	return &folder, nil
}

func (r *FolderRepository) GetByID(ctx context.Context, userID, id int) (*domain.Folder, error) {
	row := r.db.Master.QueryRowContext(ctx, `SELECT id, user_id, name, created_at, updated_at
		FROM folders WHERE user_id=$1 AND id=$2`, userID, id)
	var folder domain.Folder
	if err := row.Scan(&folder.ID, &folder.UserID, &folder.Name, &folder.CreatedAt, &folder.UpdatedAt); err != nil {
		return nil, postgresError(err, nil, nil)
	}
	return &folder, nil
}

func (r *FolderRepository) List(ctx context.Context, userID, limit, offset int) (folders []domain.Folder, err error) {
	rows, err := r.db.Master.QueryContext(ctx, `SELECT id, user_id, name, created_at, updated_at
		FROM folders WHERE user_id=$1 ORDER BY id DESC LIMIT $2 OFFSET $3`, userID, limit, offset)
	if err != nil {
		return nil, postgresError(err, nil, nil)
	}
	defer func() {
		err = errors.Join(err, rows.Close())
	}()
	folders = make([]domain.Folder, 0)
	for rows.Next() {
		var folder domain.Folder
		if err := rows.Scan(&folder.ID, &folder.UserID, &folder.Name, &folder.CreatedAt, &folder.UpdatedAt); err != nil {
			return nil, postgresError(err, nil, nil)
		}
		folders = append(folders, folder)
	}
	if err := rows.Err(); err != nil {
		return nil, postgresError(err, nil, nil)
	}
	return folders, nil
}

func (r *FolderRepository) Update(ctx context.Context, userID, id int, name string) (*domain.Folder, error) {
	row := r.db.Master.QueryRowContext(ctx, `UPDATE folders SET name=$3, updated_at=NOW()
		WHERE user_id=$1 AND id=$2 RETURNING id, user_id, name, created_at, updated_at`, userID, id, name)
	var folder domain.Folder
	if err := row.Scan(&folder.ID, &folder.UserID, &folder.Name, &folder.CreatedAt, &folder.UpdatedAt); err != nil {
		return nil, postgresError(err, domain.ErrConflict, domain.ErrConflict)
	}
	return &folder, nil
}

func (r *FolderRepository) Delete(ctx context.Context, userID, id int) error {
	result, err := r.db.Master.ExecContext(ctx, `DELETE FROM folders WHERE user_id=$1 AND id=$2`, userID, id)
	if err != nil {
		return postgresError(err, domain.ErrConflict, domain.ErrConflict)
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
