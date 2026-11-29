package handlers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"

	"spendtracker/internal/models"
	"spendtracker/internal/repository"
)

type ctxKey struct{}

var userKey ctxKey

func currentUser(r *http.Request) (*models.User, bool) {
	u, ok := r.Context().Value(userKey).(*models.User)
	return u, ok && u != nil
}

func (a *App) WithUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		if strings.HasPrefix(r.URL.Path, "/static/") {
			next.ServeHTTP(w, r)
			return
		}
		if c, err := r.Cookie(sessionCookie); err == nil && c.Value != "" {
			u, err := a.Sessions.GetUser(c.Value)
			switch {
			case err == nil:
				ctx := context.WithValue(r.Context(), userKey, &u)
				r = r.WithContext(ctx)
			case errors.Is(err, repository.ErrNotFound):
				
				clearSessionCookie(w)
			default:
				log.Printf("проверка сессии: %v", err)
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (a *App) RequireAuthAPI(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := currentUser(r); !ok {
			writeJSONError(w, http.StatusUnauthorized, "Требуется вход в систему")
			return
		}
		next(w, r)
	}
}

func (a *App) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := currentUser(r); !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next(w, r)
	}
}
