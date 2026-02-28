package service

import (
	"context"
	"testing"
	"time"

	"github.com/stpnv0/Shortener/internal/domain"
	"github.com/stpnv0/Shortener/internal/service/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/wb-go/wbf/logger"
)

func newTestLogger(t *testing.T) logger.Logger {
	t.Helper()
	log, err := logger.InitLogger("slog", "test", "test")
	if err != nil {
		t.Fatalf("init logger: %v", err)
	}
	return log
}

func TestCreateLink_Success(t *testing.T) {
	repo := mocks.NewMockLinkRepository(t)
	cache := mocks.NewMockLinkCache(t)
	log := newTestLogger(t)

	svc := NewLinkService(repo, cache, "http://localhost", log)

	repo.EXPECT().
		Create(mock.Anything, mock.AnythingOfType("string"), "https://example.com", false).
		Return(&domain.Link{
			ID:        1,
			ShortCode: "abc1234",
			IsCustom:  false,
		}, nil)

	cache.EXPECT().
		Set(mock.Anything, mock.AnythingOfType("string"), mock.AnythingOfType("*domain.Link")).
		Return(nil)

	shortURL, shortCode, err := svc.CreateLink(context.Background(), "https://example.com", "")

	assert.NoError(t, err)
	assert.NotEmpty(t, shortURL)
	assert.NotEmpty(t, shortCode)
	assert.Contains(t, shortURL, "http://localhost/s/")
}

func TestCreateLink_CustomAlias_Success(t *testing.T) {
	repo := mocks.NewMockLinkRepository(t)
	cache := mocks.NewMockLinkCache(t)
	log := newTestLogger(t)

	svc := NewLinkService(repo, cache, "http://localhost", log)

	repo.EXPECT().
		Create(mock.Anything, "my-alias", "https://example.com", true).
		Return(&domain.Link{
			ID:        1,
			ShortCode: "my-alias",
			IsCustom:  true,
		}, nil)

	cache.EXPECT().
		Set(mock.Anything, "my-alias", mock.AnythingOfType("*domain.Link")).
		Return(nil)

	shortURL, shortCode, err := svc.CreateLink(context.Background(), "https://example.com", "my-alias")

	assert.NoError(t, err)
	assert.Equal(t, "http://localhost/s/my-alias", shortURL)
	assert.Equal(t, "my-alias", shortCode)
}

func TestCreateLink_CustomAlias_Duplicate(t *testing.T) {
	repo := mocks.NewMockLinkRepository(t)
	cache := mocks.NewMockLinkCache(t)
	log := newTestLogger(t)

	svc := NewLinkService(repo, cache, "http://localhost", log)

	repo.EXPECT().
		Create(mock.Anything, "taken", "https://example.com", true).
		Return(nil, domain.ErrDuplicate)

	_, _, err := svc.CreateLink(context.Background(), "https://example.com", "taken")

	assert.ErrorIs(t, err, domain.ErrDuplicate)
}

func TestCreateLink_InvalidURL(t *testing.T) {
	repo := mocks.NewMockLinkRepository(t)
	cache := mocks.NewMockLinkCache(t)
	log := newTestLogger(t)

	svc := NewLinkService(repo, cache, "http://localhost", log)

	_, _, err := svc.CreateLink(context.Background(), "not-a-url", "")

	assert.ErrorIs(t, err, domain.ErrInvalidURL)
}

func TestCreateLink_InvalidAlias(t *testing.T) {
	repo := mocks.NewMockLinkRepository(t)
	cache := mocks.NewMockLinkCache(t)
	log := newTestLogger(t)

	svc := NewLinkService(repo, cache, "http://localhost", log)

	_, _, err := svc.CreateLink(context.Background(), "https://example.com", "ab")

	assert.ErrorIs(t, err, domain.ErrInvalidAlias)
}

func TestResolveLink_CacheHit(t *testing.T) {
	repo := mocks.NewMockLinkRepository(t)
	cache := mocks.NewMockLinkCache(t)
	log := newTestLogger(t)

	svc := NewLinkService(repo, cache, "http://localhost", log)

	expected := &domain.Link{
		ID:          1,
		ShortCode:   "abc1234",
		OriginalURL: "https://example.com",
		CreatedAt:   time.Now(),
	}

	cache.EXPECT().
		Get(mock.Anything, "abc1234").
		Return(expected, nil)

	link, err := svc.ResolveLink(context.Background(), "abc1234")

	assert.NoError(t, err)
	assert.Equal(t, expected, link)
}

func TestResolveLink_CacheMiss_DBHit(t *testing.T) {
	repo := mocks.NewMockLinkRepository(t)
	cache := mocks.NewMockLinkCache(t)
	log := newTestLogger(t)

	svc := NewLinkService(repo, cache, "http://localhost", log)

	expected := &domain.Link{
		ID:          1,
		ShortCode:   "abc1234",
		OriginalURL: "https://example.com",
	}

	cache.EXPECT().
		Get(mock.Anything, "abc1234").
		Return(nil, domain.ErrCacheMiss)

	repo.EXPECT().
		GetByShortCode(mock.Anything, "abc1234").
		Return(expected, nil)

	cache.EXPECT().
		Set(mock.Anything, "abc1234", expected).
		Return(nil)

	link, err := svc.ResolveLink(context.Background(), "abc1234")

	assert.NoError(t, err)
	assert.Equal(t, expected, link)
}

func TestResolveLink_NotFound(t *testing.T) {
	repo := mocks.NewMockLinkRepository(t)
	cache := mocks.NewMockLinkCache(t)
	log := newTestLogger(t)

	svc := NewLinkService(repo, cache, "http://localhost", log)

	cache.EXPECT().
		Get(mock.Anything, "missing").
		Return(nil, domain.ErrCacheMiss)

	repo.EXPECT().
		GetByShortCode(mock.Anything, "missing").
		Return(nil, domain.ErrNotFound)

	_, err := svc.ResolveLink(context.Background(), "missing")

	assert.ErrorIs(t, err, domain.ErrNotFound)
}
