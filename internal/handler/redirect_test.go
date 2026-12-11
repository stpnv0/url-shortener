package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stpnv0/Shortener/internal/domain"
	"github.com/stpnv0/Shortener/internal/handler/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestRedirect_Success(t *testing.T) {
	redirector := mocks.NewMockLinkRedirector(t)
	recorder := mocks.NewMockClickRecorder(t)
	log := newTestLogger(t)
	h := NewRedirectHandler(redirector, recorder, log)

	link := &domain.Link{
		ID:          1,
		ShortCode:   "abc1234",
		OriginalURL: "https://example.com",
	}

	redirector.EXPECT().
		ResolveLink(mock.Anything, "abc1234").
		Return(link, nil)

	recorder.EXPECT().
		RecordAsync(1, mock.AnythingOfType("string"), mock.AnythingOfType("string")).
		Return()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/s/abc1234", nil)
	c.Params = gin.Params{{Key: "short_url", Value: "abc1234"}}

	h.Redirect(c)

	assert.Equal(t, http.StatusFound, w.Code)
	assert.Equal(t, "https://example.com", w.Header().Get("Location"))
}

func TestRedirect_NotFound(t *testing.T) {
	redirector := mocks.NewMockLinkRedirector(t)
	recorder := mocks.NewMockClickRecorder(t)
	log := newTestLogger(t)
	h := NewRedirectHandler(redirector, recorder, log)

	redirector.EXPECT().
		ResolveLink(mock.Anything, "missing").
		Return(nil, domain.ErrNotFound)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/s/missing", nil)
	c.Params = gin.Params{{Key: "short_url", Value: "missing"}}

	h.Redirect(c)

	assert.Equal(t, http.StatusNotFound, w.Code)

	var resp map[string]string
	assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "short link not found", resp["error"])
}

func TestRedirect_EmptyShortCode(t *testing.T) {
	redirector := mocks.NewMockLinkRedirector(t)
	recorder := mocks.NewMockClickRecorder(t)
	log := newTestLogger(t)
	h := NewRedirectHandler(redirector, recorder, log)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/s/", nil)
	c.Params = gin.Params{{Key: "short_url", Value: ""}}

	h.Redirect(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestRedirect_InternalError(t *testing.T) {
	redirector := mocks.NewMockLinkRedirector(t)
	recorder := mocks.NewMockClickRecorder(t)
	log := newTestLogger(t)
	h := NewRedirectHandler(redirector, recorder, log)

	redirector.EXPECT().
		ResolveLink(mock.Anything, "abc1234").
		Return(nil, errors.New("db down"))

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/s/abc1234", nil)
	c.Params = gin.Params{{Key: "short_url", Value: "abc1234"}}

	h.Redirect(c)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
