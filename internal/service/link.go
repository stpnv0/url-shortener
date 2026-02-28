package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/stpnv0/Shortener/internal/domain"
	"github.com/stpnv0/Shortener/internal/shortgen"
	"github.com/stpnv0/Shortener/internal/validator"
	"github.com/wb-go/wbf/logger"
)

const maxGenAttempts = 10

type LinkRepository interface {
	Create(ctx context.Context, shortCode, originalURL string, isCustom bool) (*domain.Link, error)
	GetByShortCode(ctx context.Context, shortCode string) (*domain.Link, error)
}

type LinkCache interface {
	Get(ctx context.Context, key string) (*domain.Link, error)
	Delete(ctx context.Context, key string) error
	Set(ctx context.Context, key string, value *domain.Link) error
}

type LinkService struct {
	linkRepo LinkRepository
	cache    LinkCache
	baseURL  string
	log      logger.Logger
}

func NewLinkService(
	linkRepo LinkRepository,
	cache LinkCache,
	baseURL string,
	log logger.Logger,
) *LinkService {
	return &LinkService{
		linkRepo: linkRepo,
		cache:    cache,
		baseURL:  baseURL,
		log:      log,
	}
}

func (s *LinkService) CreateLink(ctx context.Context, rawURL, alias string) (string, string, error) {
	rawURL = strings.TrimSpace(rawURL)

	if err := validator.Validate(rawURL); err != nil {
		return "", "", err
	}

	if alias != "" {
		if err := shortgen.ValidateCustomAlias(alias); err != nil {
			return "", "", err
		}

		link, err := s.linkRepo.Create(ctx, alias, rawURL, true)
		if err != nil {
			return "", "", err // domain.ErrDuplicate пробрасывается из репозитория
		}

		s.cacheSet(ctx, alias, link)
		return s.shortURL(link.ShortCode), link.ShortCode, nil
	}

	for i := 0; i < maxGenAttempts; i++ {
		code, err := shortgen.Generate()
		if err != nil {
			return "", "", fmt.Errorf("generating short code: %w", err)
		}

		link, err := s.linkRepo.Create(ctx, code, rawURL, false)
		if err != nil {
			if errors.Is(err, domain.ErrDuplicate) {
				continue // коллизия
			}
			return "", "", fmt.Errorf("save link: %w", err)
		}

		s.cacheSet(ctx, code, link)
		return s.shortURL(link.ShortCode), link.ShortCode, nil
	}

	return "", "", domain.ErrFailedGenerate
}

// ResolveLink разрешает короткий код в полную модель Link.
func (s *LinkService) ResolveLink(ctx context.Context, shortCode string) (*domain.Link, error) {
	cached, err := s.cache.Get(ctx, shortCode)
	if err != nil {
		if !errors.Is(err, domain.ErrCacheMiss) {
			s.log.LogAttrs(ctx, logger.WarnLevel, "redis error, falling back to DB",
				logger.String("error", err.Error()),
				logger.String("short_code", shortCode),
			)
		}
	}
	if cached != nil {
		s.log.LogAttrs(ctx, logger.DebugLevel, "cache hit",
			logger.String("short_code", shortCode),
		)
		return cached, nil
	}

	s.log.LogAttrs(ctx, logger.DebugLevel, "cache miss, querying DB",
		logger.String("short_code", shortCode),
	)
	link, err := s.linkRepo.GetByShortCode(ctx, shortCode)
	if err != nil {
		return nil, err
	}

	s.cacheSet(ctx, shortCode, link)

	return link, nil
}

// cacheSet — обертка для кэширования с логированием ошибок
func (s *LinkService) cacheSet(ctx context.Context, shortCode string, link *domain.Link) {
	if err := s.cache.Set(ctx, shortCode, link); err != nil {
		s.log.LogAttrs(ctx, logger.WarnLevel, "failed to cache link",
			logger.String("error", err.Error()),
			logger.String("short_code", shortCode),
		)
	}
}

func (s *LinkService) shortURL(code string) string {
	return fmt.Sprintf("%s/s/%s", s.baseURL, code)
}
