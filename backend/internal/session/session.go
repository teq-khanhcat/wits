package session

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
)

const CookieName = "wits_session"

type SessionID string

type Registry interface {
	CreateSession(ctx context.Context, id string, tokenHash [sha256.Size]byte) error
	SessionIDByTokenHash(ctx context.Context, tokenHash [sha256.Size]byte) (string, bool, error)
}

type Manager struct {
	registry Registry
	secure   bool
	random   io.Reader
}

func NewManager(registry Registry, secureCookie bool) (*Manager, error) {
	if registry == nil {
		return nil, errors.New("session registry must not be nil")
	}
	return &Manager{
		registry: registry,
		secure:   secureCookie,
		random:   rand.Reader,
	}, nil
}

func (m *Manager) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		sessionID, issueCookie, err := m.resolve(request)
		if err != nil {
			http.Error(writer, "Unable to establish a game session.", http.StatusInternalServerError)
			return
		}
		if issueCookie != "" {
			http.SetCookie(writer, &http.Cookie{
				Name:     CookieName,
				Value:    issueCookie,
				Path:     "/",
				HttpOnly: true,
				Secure:   m.secure,
				SameSite: http.SameSiteLaxMode,
			})
		}
		ctx := context.WithValue(request.Context(), sessionContextKey{}, SessionID(sessionID))
		next.ServeHTTP(writer, request.WithContext(ctx))
	})
}

func IDFromContext(ctx context.Context) (SessionID, bool) {
	id, ok := ctx.Value(sessionContextKey{}).(SessionID)
	return id, ok && id != ""
}

func (m *Manager) resolve(request *http.Request) (string, string, error) {
	if cookie, err := request.Cookie(CookieName); err == nil {
		token, decodeErr := base64.RawURLEncoding.DecodeString(cookie.Value)
		if decodeErr == nil && len(token) == 32 {
			tokenHash := sha256.Sum256(token)
			id, exists, lookupErr := m.registry.SessionIDByTokenHash(request.Context(), tokenHash)
			if lookupErr != nil {
				return "", "", lookupErr
			}
			if exists && id != "" {
				return id, "", nil
			}
		}
	}

	token := make([]byte, 32)
	if _, err := io.ReadFull(m.random, token); err != nil {
		return "", "", err
	}
	idBytes := make([]byte, 32)
	if _, err := io.ReadFull(m.random, idBytes); err != nil {
		return "", "", err
	}
	tokenValue := base64.RawURLEncoding.EncodeToString(token)
	sessionID := base64.RawURLEncoding.EncodeToString(idBytes)
	if err := m.registry.CreateSession(
		request.Context(),
		sessionID,
		sha256.Sum256(token),
	); err != nil {
		return "", "", err
	}
	return sessionID, tokenValue, nil
}

type sessionContextKey struct{}
