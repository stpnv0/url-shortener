package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/stpnv0/Shortener/internal/domain"
	"github.com/wb-go/wbf/ginext"
)

const (
	authorizationHeader = "Authorization"
	bearerPrefix        = "Bearer"
	CurrentUserKey      = "authenticated_user"
)

type TokenValidator interface {
	Validate(ctx context.Context, rawToken string) (*domain.User, error)
}

func Auth(validator TokenValidator) ginext.HandlerFunc {
	return func(c *ginext.Context) {
		token := extractBearerToken(c)
		if token == "" {
			abortUnauthorized(c)
			return
		}
		user, err := validator.Validate(c.Request.Context(), token)
		if err != nil {
			if errors.Is(err, domain.ErrUnauthorized) {
				abortUnauthorized(c)
			} else {
				c.AbortWithStatusJSON(http.StatusServiceUnavailable, ginext.H{"error": domain.ErrUnavailable.Error()})
			}
			return
		}
		c.Set(CurrentUserKey, user)
		c.Next()
	}
}

func CurrentUser(c *ginext.Context) *domain.User {
	user, ok := c.MustGet(CurrentUserKey).(*domain.User)
	if !ok {
		panic("invalid authenticated user in request context")
	}
	return user
}

func extractBearerToken(c *ginext.Context) string {
	if len(c.Request.Header.Values(authorizationHeader)) != 1 {
		return ""
	}
	header := c.GetHeader(authorizationHeader)
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], bearerPrefix) {
		return ""
	}
	return parts[1]
}

func abortUnauthorized(c *ginext.Context) {
	c.Header("WWW-Authenticate", bearerPrefix)
	c.AbortWithStatusJSON(http.StatusUnauthorized, ginext.H{"error": domain.ErrUnauthorized.Error()})
}
