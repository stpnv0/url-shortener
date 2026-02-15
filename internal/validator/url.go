package validator

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/stpnv0/Shortener/internal/domain"
)

// Validate checks that a string is a valid URL
func Validate(raw string) error {
	raw = strings.TrimSpace(raw)

	u, err := url.ParseRequestURI(raw)
	if err != nil {
		return fmt.Errorf("%w: %s", domain.ErrInvalidURL, err.Error())
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("%w: %v", domain.ErrInvalidURL, domain.ErrMustUseHTTP)
	}
	if u.Host == "" {
		return fmt.Errorf("%w: %v", domain.ErrInvalidURL, domain.ErrMustContainHost)
	}
	return nil
}
