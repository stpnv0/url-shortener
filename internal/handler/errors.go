package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/stpnv0/Shortener/internal/domain"
	"github.com/stpnv0/Shortener/internal/handler/dto"
	"github.com/stpnv0/Shortener/internal/middleware"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/logger"
)

func writeError(c *ginext.Context, err error, log logger.Logger, operation string) {
	status := http.StatusInternalServerError
	message := "internal server error"
	switch {
	case errors.Is(err, domain.ErrInvalidInput), errors.Is(err, domain.ErrInvalidURL), errors.Is(err, domain.ErrInvalidAlias):
		status, message = http.StatusBadRequest, err.Error()
	case errors.Is(err, domain.ErrUnauthorized):
		status, message = http.StatusUnauthorized, domain.ErrUnauthorized.Error()
	case errors.Is(err, domain.ErrNotFound):
		status, message = http.StatusNotFound, domain.ErrNotFound.Error()
	case errors.Is(err, domain.ErrDuplicate), errors.Is(err, domain.ErrConflict):
		status, message = http.StatusConflict, err.Error()
	case errors.Is(err, domain.ErrUnavailable):
		status, message = http.StatusServiceUnavailable, domain.ErrUnavailable.Error()
	default:
		log.LogAttrs(c.Request.Context(), logger.ErrorLevel, operation, logger.String("error", err.Error()))
	}
	c.JSON(status, dto.ErrorResponse{Error: message})
}

func currentUserID(c *ginext.Context) int {
	return middleware.CurrentUser(c).ID
}

func parseID(c *ginext.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, ginext.H{"error": "id must be a positive integer"})
		return 0, false
	}
	return id, true
}

const (
	minPageLimit     = 1
	defaultPageLimit = 20
	maxPageLimit     = 100
)

func pagination(c *ginext.Context) (limit, offset int, ok bool) {
	limit, err := strconv.Atoi(c.DefaultQuery("limit", strconv.Itoa(defaultPageLimit)))
	if err != nil || limit < minPageLimit || limit > maxPageLimit {
		c.JSON(http.StatusBadRequest, ginext.H{"error": fmt.Sprintf("limit must be between %d and %d", minPageLimit, maxPageLimit)})
		return 0, 0, false
	}
	offset, err = strconv.Atoi(c.DefaultQuery("offset", "0"))
	if err != nil || offset < 0 {
		c.JSON(http.StatusBadRequest, ginext.H{"error": "offset must be non-negative"})
		return 0, 0, false
	}
	return limit, offset, true
}
