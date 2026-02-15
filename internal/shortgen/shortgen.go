package shortgen

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"regexp"

	"github.com/stpnv0/Shortener/internal/domain"
)

const (
	alphabet       = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	DefaultLength  = 7
	MinAliasLength = 3
	MaxAliasLength = 32
)

var validAliasRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

// Generate create a random alias
func Generate() (string, error) {
	length := DefaultLength

	result := make([]byte, length)
	alphabetLen := big.NewInt(int64(len(alphabet)))

	for i := 0; i < length; i++ {
		idx, err := rand.Int(rand.Reader, alphabetLen)
		if err != nil {
			return "", err
		}
		result[i] = alphabet[idx.Int64()]
	}

	return string(result), nil
}

// ValidateCustomAlias checks if alias correct
func ValidateCustomAlias(alias string) error {
	if len(alias) < MinAliasLength {
		return fmt.Errorf("%w: must be at least %d characters", domain.ErrInvalidAlias, MinAliasLength)
	}
	if len(alias) > MaxAliasLength {
		return fmt.Errorf("%w: must be no more than %d characters", domain.ErrInvalidAlias, MaxAliasLength)
	}
	if !validAliasRegex.MatchString(alias) {
		return fmt.Errorf("%w: allowed only letters, digits, '-' and '_'", domain.ErrInvalidAlias)
	}
	return nil
}
