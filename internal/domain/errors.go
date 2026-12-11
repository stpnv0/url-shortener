package domain

import "errors"

var (
	ErrNotFound        = errors.New("not found")
	ErrInvalidURL      = errors.New("invalid URL")
	ErrDuplicate       = errors.New("this alias is already taken")
	ErrFailedGenerate  = errors.New("failed to generate a unique code after the maximum number of attempts")
	ErrMustContainHost = errors.New("URL must contain host")
	ErrMustUseHTTP     = errors.New("the URL must use the http or https scheme")
	ErrInvalidAlias    = errors.New("invalid alias")
	ErrInvalidInput    = errors.New("invalid input")
	ErrUnauthorized    = errors.New("invalid credentials or token")
	ErrConflict        = errors.New("resource conflict")
	ErrUnavailable     = errors.New("service temporarily unavailable")
)
