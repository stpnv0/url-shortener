package handler

import (
	"context"
	"net/http"

	"github.com/stpnv0/Shortener/internal/domain"
	"github.com/stpnv0/Shortener/internal/handler/dto"
	"github.com/stpnv0/Shortener/internal/middleware"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/logger"
)

type (
	UserService interface {
		Register(ctx context.Context, email, password string) (*domain.User, error)
		Login(ctx context.Context, email, password string) (string, error)
		UpdateProfile(ctx context.Context, userID int, email string) (*domain.User, error)
		DeleteProfile(ctx context.Context, userID int) error
	}

	UserHandler struct {
		service UserService
		log     logger.Logger
	}
)

func NewUserHandler(service UserService, log logger.Logger) *UserHandler {
	return &UserHandler{
		service: service,
		log:     log,
	}
}

func (h *UserHandler) Register(c *ginext.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ginext.H{"error": "invalid request body"})
		return
	}
	user, err := h.service.Register(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		writeError(c, err, h.log, "failed to register user")
		return
	}
	c.JSON(http.StatusCreated, userResponse(user))
}

func (h *UserHandler) Login(c *ginext.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ginext.H{"error": "invalid request body"})
		return
	}
	token, err := h.service.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		writeError(c, err, h.log, "failed to login user")
		return
	}
	c.JSON(http.StatusOK, dto.LoginResponse{AccessToken: token, TokenType: "Bearer"})
}

func (h *UserHandler) GetProfile(c *ginext.Context) {
	c.JSON(http.StatusOK, userResponse(middleware.CurrentUser(c)))
}

func (h *UserHandler) UpdateProfile(c *ginext.Context) {
	userID := currentUserID(c)
	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ginext.H{"error": "invalid request body"})
		return
	}
	user, err := h.service.UpdateProfile(c.Request.Context(), userID, req.Email)
	if err != nil {
		writeError(c, err, h.log, "failed to update user profile")
		return
	}
	c.JSON(http.StatusOK, userResponse(user))
}

func (h *UserHandler) DeleteProfile(c *ginext.Context) {
	userID := currentUserID(c)
	if err := h.service.DeleteProfile(c.Request.Context(), userID); err != nil {
		writeError(c, err, h.log, "failed to delete user profile")
		return
	}
	c.Status(http.StatusNoContent)
}

func userResponse(user *domain.User) dto.UserResponse {
	return dto.UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}
