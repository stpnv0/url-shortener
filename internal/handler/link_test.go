package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stpnv0/Shortener/internal/domain"
	"github.com/stpnv0/Shortener/internal/handler/dto"
	"github.com/stpnv0/Shortener/internal/handler/mocks"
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

func TestShorten_Success(t *testing.T) {
	shortener := mocks.NewMockLinkShortener(t)
	log := newTestLogger(t)
	h := NewLinkHandler(shortener, log)

	shortener.EXPECT().
		CreateLink(mock.Anything, "https://example.com", "").
		Return("http://localhost/s/abc1234", "abc1234", nil)

	body, _ := json.Marshal(dto.ShortenRequest{URL: "https://example.com"})
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/shorten", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Shorten(c)

	assert.Equal(t, http.StatusCreated, w.Code)

	var resp dto.ShortenResponse
	assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "http://localhost/s/abc1234", resp.ShortURL)
	assert.Equal(t, "abc1234", resp.ShortCode)
}

func TestShorten_InvalidBody(t *testing.T) {
	shortener := mocks.NewMockLinkShortener(t)
	log := newTestLogger(t)
	h := NewLinkHandler(shortener, log)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/shorten", bytes.NewReader([]byte(`{invalid`)))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Shorten(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestShorten_InvalidURL(t *testing.T) {
	shortener := mocks.NewMockLinkShortener(t)
	log := newTestLogger(t)
	h := NewLinkHandler(shortener, log)

	shortener.EXPECT().
		CreateLink(mock.Anything, "not-a-url", "").
		Return("", "", domain.ErrInvalidURL)

	body, _ := json.Marshal(dto.ShortenRequest{URL: "not-a-url"})
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/shorten", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Shorten(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestShorten_DuplicateAlias(t *testing.T) {
	shortener := mocks.NewMockLinkShortener(t)
	log := newTestLogger(t)
	h := NewLinkHandler(shortener, log)

	shortener.EXPECT().
		CreateLink(mock.Anything, "https://example.com", "taken").
		Return("", "", domain.ErrDuplicate)

	body, _ := json.Marshal(dto.ShortenRequest{URL: "https://example.com", CustomAlias: "taken"})
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/shorten", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Shorten(c)

	assert.Equal(t, http.StatusConflict, w.Code)
}

func TestShorten_InternalError(t *testing.T) {
	shortener := mocks.NewMockLinkShortener(t)
	log := newTestLogger(t)
	h := NewLinkHandler(shortener, log)

	shortener.EXPECT().
		CreateLink(mock.Anything, "https://example.com", "").
		Return("", "", errors.New("unexpected"))

	body, _ := json.Marshal(dto.ShortenRequest{URL: "https://example.com"})
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/shorten", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Shorten(c)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
