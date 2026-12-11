package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"github.com/stpnv0/Shortener/internal/auth"
	"github.com/stpnv0/Shortener/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

type (
	UserRepository interface {
		Create(ctx context.Context, email, passwordHash string) (*domain.User, error)
		GetByEmail(ctx context.Context, email string) (*domain.User, error)
		GetByID(ctx context.Context, userID int) (*domain.User, error)
		Update(ctx context.Context, userID int, email string) (*domain.User, error)
		Delete(ctx context.Context, userID int) error
	}

	UserService struct {
		repo   UserRepository
		tokens *auth.TokenManager
	}
)

func NewUserService(repo UserRepository, tokens *auth.TokenManager) *UserService {
	return &UserService{repo: repo, tokens: tokens}
}

func (s *UserService) Register(ctx context.Context, email, password string) (*domain.User, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return nil, err
	}
	if len(password) < 8 || len(password) > 72 {
		return nil, fmt.Errorf("%w: password must contain 8 to 72 bytes", domain.ErrInvalidInput)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}
	return s.repo.Create(ctx, email, string(hash))
}

func (s *UserService) Login(ctx context.Context, email, password string) (string, error) {
	email, err := normalizeEmail(email)
	if err != nil || len(password) < 8 || len(password) > 72 {
		return "", domain.ErrUnauthorized
	}
	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return "", domain.ErrUnauthorized
		}
		return "", err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return "", domain.ErrUnauthorized
	}
	return s.tokens.Generate(user.ID)
}

func (s *UserService) GetProfile(ctx context.Context, userID int) (*domain.User, error) {
	user, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, domain.ErrUnauthorized
		}
		return nil, err
	}
	return user, nil
}

func (s *UserService) UpdateProfile(ctx context.Context, userID int, email string) (*domain.User, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return nil, err
	}
	return s.repo.Update(ctx, userID, email)
}

func (s *UserService) DeleteProfile(ctx context.Context, userID int) error {
	return s.repo.Delete(ctx, userID)
}

func (s *UserService) Validate(ctx context.Context, rawToken string) (*domain.User, error) {
	userID, err := s.tokens.Parse(rawToken)
	if err != nil {
		return nil, domain.ErrUnauthorized
	}
	return s.GetProfile(ctx, userID)
}

func normalizeEmail(email string) (string, error) {
	email = strings.ToLower(email)
	address, err := mail.ParseAddress(email)
	if err != nil || len(email) > 254 || address.Name != "" || address.Address != email {
		return "", fmt.Errorf("%w: invalid email", domain.ErrInvalidInput)
	}
	return email, nil
}
