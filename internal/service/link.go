package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/stpnv0/Shortener/internal/domain"
	"github.com/stpnv0/Shortener/internal/shortgen"
	"github.com/stpnv0/Shortener/internal/validator"
)

const maxGenAttempts = 10

type (
	LinkRepository interface {
		Create(ctx context.Context, userID int, folderID *int, code, url string, isCustom bool) (*domain.Link, error)
		GetByShortCode(ctx context.Context, code string) (*domain.Link, error)
		GetByID(ctx context.Context, userID, id int) (*domain.Link, error)
		List(ctx context.Context, userID int, folderID *int, limit, offset int) ([]domain.Link, error)
		Update(ctx context.Context, userID, id int, input domain.UpdateLink) (*domain.Link, error)
		Delete(ctx context.Context, userID, id int) error
	}

	LinkService struct {
		linkRepo LinkRepository
		baseURL  string
	}
)

func NewLinkService(repo LinkRepository, baseURL string) *LinkService {
	return &LinkService{
		linkRepo: repo,
		baseURL:  strings.TrimRight(baseURL, "/"),
	}
}

func (s *LinkService) CreateLink(ctx context.Context, userID int, target, alias string, folderID *int) (*domain.Link, error) {
	if folderID != nil && *folderID <= 0 {
		return nil, domain.ErrInvalidInput
	}
	if err := validator.Validate(target); err != nil {
		return nil, err
	}
	if alias != "" {
		if err := shortgen.ValidateCustomAlias(alias); err != nil {
			return nil, err
		}
		return s.linkRepo.Create(ctx, userID, folderID, alias, target, true)
	}
	for range maxGenAttempts {
		code, err := shortgen.Generate()
		if err != nil {
			return nil, fmt.Errorf("generating short code: %w", err)
		}
		link, err := s.linkRepo.Create(ctx, userID, folderID, code, target, false)
		if errors.Is(err, domain.ErrDuplicate) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("save link: %w", err)
		}
		return link, nil
	}
	return nil, domain.ErrFailedGenerate
}

func (s *LinkService) GetLink(ctx context.Context, userID, id int) (*domain.Link, error) {
	return s.linkRepo.GetByID(ctx, userID, id)
}

func (s *LinkService) ListLinks(ctx context.Context, userID int, folderID *int, limit, offset int) ([]domain.Link, error) {
	return s.linkRepo.List(ctx, userID, folderID, limit, offset)
}

func (s *LinkService) UpdateLink(ctx context.Context, userID, id int, input domain.UpdateLink) (*domain.Link, error) {
	if input.ClearFolder && input.FolderID != nil {
		return nil, domain.ErrInvalidInput
	}
	if input.OriginalURL == nil && input.FolderID == nil && !input.ClearFolder && input.IsActive == nil {
		return nil, domain.ErrInvalidInput
	}
	if input.OriginalURL != nil {
		if err := validator.Validate(*input.OriginalURL); err != nil {
			return nil, err
		}
	}
	if input.FolderID != nil && *input.FolderID <= 0 {
		return nil, domain.ErrInvalidInput
	}
	return s.linkRepo.Update(ctx, userID, id, input)
}

func (s *LinkService) DeleteLink(ctx context.Context, userID, id int) error {
	return s.linkRepo.Delete(ctx, userID, id)
}

func (s *LinkService) ShortURL(code string) string {
	return fmt.Sprintf("%s/s/%s", s.baseURL, code)
}

func (s *LinkService) ResolveLink(ctx context.Context, code string) (*domain.Link, error) {
	return s.linkRepo.GetByShortCode(ctx, code)
}
