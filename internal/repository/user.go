package repository

import (
	"context"
	"database/sql"

	"github.com/stpnv0/Shortener/internal/domain"
	"github.com/wb-go/wbf/dbpg"
)

const userProfileColumns = `id, email, created_at, updated_at`

type UserRepository struct {
	db *dbpg.DB
}

func NewUserRepository(db *dbpg.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, email, passwordHash string) (*domain.User, error) {
	query := `INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING ` + userProfileColumns
	user, err := scanUserProfile(r.db.Master.QueryRowContext(ctx, query, email, passwordHash))
	return user, postgresError(err, domain.ErrConflict, domain.ErrConflict)
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	row := r.db.Master.QueryRowContext(ctx, `SELECT id, email, password_hash, created_at, updated_at
		FROM users WHERE email=$1 AND deleted_at IS NULL`, email)
	var user domain.User
	if err := row.Scan(&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt, &user.UpdatedAt); err != nil {
		return nil, postgresError(err, nil, nil)
	}
	return &user, nil
}

func (r *UserRepository) GetByID(ctx context.Context, userID int) (*domain.User, error) {
	query := `SELECT ` + userProfileColumns + ` FROM users WHERE id=$1 AND deleted_at IS NULL`
	return scanUserProfile(r.db.Master.QueryRowContext(ctx, query, userID))
}

func (r *UserRepository) Update(ctx context.Context, userID int, email string) (*domain.User, error) {
	query := `UPDATE users SET email=$2, updated_at=NOW()
		WHERE id=$1 AND deleted_at IS NULL RETURNING ` + userProfileColumns
	user, err := scanUserProfile(r.db.Master.QueryRowContext(ctx, query, userID, email))
	return user, postgresError(err, domain.ErrConflict, domain.ErrConflict)
}

func scanUserProfile(row *sql.Row) (*domain.User, error) {
	var user domain.User
	if err := row.Scan(&user.ID, &user.Email, &user.CreatedAt, &user.UpdatedAt); err != nil {
		return nil, postgresError(err, nil, nil)
	}
	return &user, nil
}

func (r *UserRepository) Delete(ctx context.Context, userID int) error {
	var id int
	err := r.db.Master.QueryRowContext(ctx, `UPDATE users SET deleted_at=NOW(), updated_at=NOW()
		WHERE id=$1 AND deleted_at IS NULL RETURNING id`, userID).Scan(&id)
	return postgresError(err, nil, nil)
}
