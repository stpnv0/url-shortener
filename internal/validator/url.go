package validator

import (
	"fmt"
	"net/url"

	"github.com/stpnv0/Shortener/internal/domain"
)

func Validate(raw string) error {
	u, err := url.ParseRequestURI(raw)
	if err != nil {
		return fmt.Errorf("%w: %s", domain.ErrInvalidURL, err.Error())
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("%w: %w", domain.ErrInvalidURL, domain.ErrMustUseHTTP)
	}
	if u.Host == "" {
		return fmt.Errorf("%w: %w", domain.ErrInvalidURL, domain.ErrMustContainHost)
	}
	return nil
}
