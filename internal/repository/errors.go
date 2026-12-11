package repository

import (
	"database/sql"
	"errors"

	"github.com/lib/pq"
	"github.com/stpnv0/Shortener/internal/domain"
)

func postgresError(err, uniqueViolation, foreignKeyViolation error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}

	pgErr, ok := errors.AsType[*pq.Error](err)
	if !ok {
		return err
	}

	switch pgErr.Code {
	case "23505":
		if uniqueViolation != nil {
			return uniqueViolation
		}
	case "23503":
		if foreignKeyViolation != nil {
			return foreignKeyViolation
		}
	}
	return err
}
