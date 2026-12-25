package session

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type memoryRegistry struct {
	byToken map[[sha256.Size]byte]string
	err     error
}

func newMemoryRegistry() *memoryRegistry {
	return &memoryRegistry{byToken: make(map[[sha256.Size]byte]string)}
}

func (registry *memoryRegistry) CreateSession(
	_ context.Context,
	id string,
	tokenHash [sha256.Size]byte,
) error {
	if registry.err != nil {
		return registry.err
	}
	registry.byToken[tokenHash] = id
	return nil
}

func (registry *memoryRegistry) SessionIDByTokenHash(
	_ context.Context,
	tokenHash [sha256.Size]byte,
) (string, bool, error) {
	if registry.err != nil {
		return "", false, registry.err
	}
	id, exists := registry.byToken[tokenHash]
	return id, exists, nil
}

func TestMiddlewareIssuesHttpOnlyCookieAndResumesSession(t *testing.T) {
	registry := newMemoryRegistry()
	manager, err := NewManager(registry, true)
	if err != nil {
		t.Fatalf("NewManager() error = %v", err)
	}
	manager.random = bytes.NewReader(append(
		bytes.Repeat([]byte{0x2a}, 32),
		bytes.Repeat([]byte{0x3c}, 32)...,
	))

	var firstID SessionID
	handler := manager.Wrap(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		id, ok := IDFromContext(request.Context())
		if !ok {
			t.Fatal("session ID missing from request context")
		}
		if firstID == "" {
			firstID = id
		} else if id != firstID {
			t.Errorf("resumed session ID = %q, want %q", id, firstID)
		}
		writer.WriteHeader(http.StatusNoContent)
	}))

	firstResponse := httptest.NewRecorder()
	handler.ServeHTTP(firstResponse, httptest.NewRequest(http.MethodGet, "/", nil))
	cookies := firstResponse.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("issued cookies = %d, want 1", len(cookies))
	}
	cookie := cookies[0]
	if cookie.Name != CookieName || !cookie.HttpOnly || !cookie.Secure ||
		cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" {
		t.Fatalf("issued cookie attributes = %+v", cookie)
	}
	if cookie.MaxAge != 0 || !cookie.Expires.IsZero() {
		t.Fatalf("cookie should be session-scoped, got max-age %d and expiry %v", cookie.MaxAge, cookie.Expires)
	}
	if cookie.Value == string(firstID) {
		t.Fatal("cookie token must not expose the session ID")
	}

	secondRequest := httptest.NewRequest(http.MethodGet, "/", nil)
	secondRequest.AddCookie(cookie)
	secondResponse := httptest.NewRecorder()
	handler.ServeHTTP(secondResponse, secondRequest)
	if got := len(secondResponse.Result().Cookies()); got != 0 {
		t.Fatalf("resumed request issued %d cookies, want none", got)
	}
}

func TestMiddlewareDoesNotTrustUnknownClientCookie(t *testing.T) {
	registry := newMemoryRegistry()
	victimIDBytes := bytes.Repeat([]byte{0x55}, 32)
	victimToken := bytes.Repeat([]byte{0x66}, 32)
	victimID := base64.RawURLEncoding.EncodeToString(victimIDBytes)
	registry.byToken[sha256.Sum256(victimToken)] = victimID
	manager, err := NewManager(registry, false)
	if err != nil {
		t.Fatalf("NewManager() error = %v", err)
	}
	manager.random = bytes.NewReader(bytes.Repeat([]byte{0x3b}, 64))
	var contextID SessionID
	handler := manager.Wrap(http.HandlerFunc(func(_ http.ResponseWriter, request *http.Request) {
		contextID, _ = IDFromContext(request.Context())
	}))

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.AddCookie(&http.Cookie{Name: CookieName, Value: victimID})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if contextID == "" || contextID == SessionID(victimID) {
		t.Fatalf("context session ID = %q; unknown cookie must be replaced with a server-issued identity", contextID)
	}
	if got := len(registry.byToken); got != 2 {
		t.Fatalf("stored sessions = %d, want victim and replacement sessions", got)
	}
	if got := len(response.Result().Cookies()); got != 1 {
		t.Fatalf("replacement cookies = %d, want 1", got)
	}
}

func TestMiddlewareReportsRegistryErrors(t *testing.T) {
	registry := newMemoryRegistry()
	registry.err = errors.New("database unavailable")
	manager, err := NewManager(registry, false)
	if err != nil {
		t.Fatalf("NewManager() error = %v", err)
	}
	manager.random = bytes.NewReader(bytes.Repeat([]byte{0x4c}, 64))

	called := false
	handler := manager.Wrap(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		called = true
	}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))

	if called || response.Code != http.StatusInternalServerError {
		t.Fatalf("handler called = %t, response status = %d", called, response.Code)
	}
}
