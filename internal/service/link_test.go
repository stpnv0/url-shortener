package service

import (
	"context"
	"testing"

	"github.com/stpnv0/Shortener/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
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
	repo := newLinkRepoMock(t)

	svc := NewLinkService(repo, "http://localhost")

	repo.On("Create", mock.Anything, 7, (*int)(nil), mock.AnythingOfType("string"), "https://example.com", false).
		Return(&domain.Link{
			ID:        1,
			ShortCode: "abc1234",
			IsCustom:  false,
		}, nil)

	link, err := svc.CreateLink(t.Context(), 7, "https://example.com", "", nil)

	require.NoError(t, err)
	assert.NotEmpty(t, link.ShortCode)
	assert.Contains(t, svc.ShortURL(link.ShortCode), "http://localhost/s/")
}

func TestCreateLink_CustomAlias_Success(t *testing.T) {
	repo := newLinkRepoMock(t)

	svc := NewLinkService(repo, "http://localhost")

	repo.On("Create", mock.Anything, 7, (*int)(nil), "my-alias", "https://example.com", true).
		Return(&domain.Link{
			ID:        1,
			ShortCode: "my-alias",
			IsCustom:  true,
		}, nil)

	link, err := svc.CreateLink(t.Context(), 7, "https://example.com", "my-alias", nil)

	require.NoError(t, err)
	assert.Equal(t, "http://localhost/s/my-alias", svc.ShortURL(link.ShortCode))
	assert.Equal(t, "my-alias", link.ShortCode)
}

func TestCreateLink_CustomAlias_Duplicate(t *testing.T) {
	repo := newLinkRepoMock(t)

	svc := NewLinkService(repo, "http://localhost")

	repo.On("Create", mock.Anything, 7, (*int)(nil), "taken", "https://example.com", true).
		Return(nil, domain.ErrDuplicate)

	_, err := svc.CreateLink(t.Context(), 7, "https://example.com", "taken", nil)

	assert.ErrorIs(t, err, domain.ErrDuplicate)
}

func TestCreateLink_InvalidURL(t *testing.T) {
	repo := newLinkRepoMock(t)

	svc := NewLinkService(repo, "http://localhost")

	_, err := svc.CreateLink(t.Context(), 7, "not-a-url", "", nil)

	assert.ErrorIs(t, err, domain.ErrInvalidURL)
}

func TestCreateLink_InvalidAlias(t *testing.T) {
	repo := newLinkRepoMock(t)

	svc := NewLinkService(repo, "http://localhost")

	_, err := svc.CreateLink(t.Context(), 7, "https://example.com", "ab", nil)

	assert.ErrorIs(t, err, domain.ErrInvalidAlias)
}

func TestResolveLink_DBHit(t *testing.T) {
	repo := newLinkRepoMock(t)

	svc := NewLinkService(repo, "http://localhost")

	expected := &domain.Link{
		ID:          1,
		ShortCode:   "abc1234",
		OriginalURL: "https://example.com",
	}

	repo.On("GetByShortCode", mock.Anything, "abc1234").
		Return(expected, nil)

	link, err := svc.ResolveLink(t.Context(), "abc1234")

	assert.NoError(t, err)
	assert.Equal(t, expected, link)
}

func TestResolveLink_NotFound(t *testing.T) {
	repo := newLinkRepoMock(t)

	svc := NewLinkService(repo, "http://localhost")

	repo.On("GetByShortCode", mock.Anything, "missing").
		Return(nil, domain.ErrNotFound)

	_, err := svc.ResolveLink(t.Context(), "missing")

	assert.ErrorIs(t, err, domain.ErrNotFound)
}

type linkRepoMock struct {
	LinkRepository
	mock.Mock
}

func newLinkRepoMock(t *testing.T) *linkRepoMock {
	t.Helper()
	r := &linkRepoMock{}
	r.Test(t)
	t.Cleanup(func() { r.AssertExpectations(t) })
	return r
}

func (r *linkRepoMock) Create(ctx context.Context, userID int, folderID *int, code, target string, custom bool) (*domain.Link, error) {
	return linkMockResult(r.Called(ctx, userID, folderID, code, target, custom))
}

func (r *linkRepoMock) GetByShortCode(ctx context.Context, code string) (*domain.Link, error) {
	return linkMockResult(r.Called(ctx, code))
}

func linkMockResult(args mock.Arguments) (*domain.Link, error) {
	if err := args.Error(1); err != nil {
		return nil, err
	}
	link, ok := args.Get(0).(*domain.Link)
	if !ok {
		panic("linkRepoMock: expected *domain.Link result")
	}
	return link, nil
}
