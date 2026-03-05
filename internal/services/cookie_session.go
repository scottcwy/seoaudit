package services

import (
	"context"
	"fmt"
	"net/http"

	"seoaudit/internal/models"
)

const (
	UserKey contextKey = "user"

	defaultUserEmail    = "admin@example.com"
	defaultUserPassword = "password"
	defaultUserLang     = "zh"
	defaultUserTheme    = "light"
)

type (
	contextKey string

	CookieSessionRepository interface {
		FindUserByEmail(email string) (*models.User, error)
		UserSignup(email, password, lang, theme string) (*models.User, error)
	}

	CookieSession struct {
		repository CookieSessionRepository
	}
)

func NewCookieSession(r CookieSessionRepository) *CookieSession {
	return &CookieSession{
		repository: r,
	}
}

// Auth injects the default local user in request context.
func (s *CookieSession) Auth(f func(w http.ResponseWriter, r *http.Request)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, err := s.getOrCreateDefaultUser()
		if err != nil {
			http.Error(w, "加载默认用户失败", http.StatusInternalServerError)
			return
		}
		user.Lang = defaultUserLang

		ctx := s.setUser(user, r.Context())
		req := r.WithContext(ctx)
		f(w, req)
	}
}

// SetUserToContext takes a User and a context as input and returns a new context with the given
// user value set.
func (s *CookieSession) setUser(user *models.User, c context.Context) context.Context {
	return context.WithValue(c, UserKey, user)
}

// GetUserFromContext takes a context as input and retrieves the associated User value from it, if present.
func (s *CookieSession) GetUser(c context.Context) (*models.User, bool) {
	v := c.Value(UserKey)
	user, ok := v.(*models.User)
	return user, ok
}

func (s *CookieSession) getOrCreateDefaultUser() (*models.User, error) {
	user, err := s.repository.FindUserByEmail(defaultUserEmail)
	if err == nil {
		return user, nil
	}

	user, createErr := s.repository.UserSignup(defaultUserEmail, defaultUserPassword, defaultUserLang, defaultUserTheme)
	if createErr == nil {
		return user, nil
	}

	// Handle concurrent first-run requests where user is created by another request.
	user, err = s.repository.FindUserByEmail(defaultUserEmail)
	if err == nil {
		return user, nil
	}

	return nil, fmt.Errorf("find default user: %w; create default user: %v", err, createErr)
}
