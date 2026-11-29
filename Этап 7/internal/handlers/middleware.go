package handlers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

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
		// Для CSS/JS пользователь не нужен — не ходим ради них в базу.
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

type statusRecorder struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

func (s *statusRecorder) WriteHeader(code int) {
	if !s.wroteHeader {
		s.status = code
		s.wroteHeader = true
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	if !s.wroteHeader {
		s.status = http.StatusOK
		s.wroteHeader = true
	}
	return s.ResponseWriter.Write(b)
}

func (s *statusRecorder) Written() bool { return s.wroteHeader }

func (s *statusRecorder) Unwrap() http.ResponseWriter { return s.ResponseWriter }

func (a *App) Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		log.Printf("%s %s %d %s", r.Method, r.URL.RequestURI(), rec.status,
			time.Since(start).Round(time.Microsecond))
	})
}

func (a *App) Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			rec := recover()
			if rec == nil {
				return
			}
			if rec == http.ErrAbortHandler {
				panic(rec)
			}
			log.Printf("ПАНИКА: %s %s: %v\n%s", r.Method, r.URL.Path, rec, debug.Stack())

			if sr, ok := w.(interface{ Written() bool }); ok && sr.Written() {
				return
			}
			if strings.HasPrefix(r.URL.Path, "/api/") {
				writeJSONError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
				return
			}
			a.page(w, r, http.StatusInternalServerError, "500.html", "Внутренняя ошибка сервера", nil)
		}()
		next.ServeHTTP(w, r)
	})
}

const maxBodyBytes = 1 << 20 // 1 МиБ

func (a *App) LimitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
		next.ServeHTTP(w, r)
	})
}
