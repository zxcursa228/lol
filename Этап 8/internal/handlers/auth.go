package handlers

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"spendtracker/internal/repository"
)

const (
	sessionCookie = "session_id"
	sessionTTL    = 7 * 24 * time.Hour

	minPasswordLen = 8

	maxPasswordBytes = 72
)

var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy-password"), bcrypt.DefaultCost)

type authPage struct {
	Email  string
	Errors []string
}

func newSessionID() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func setSessionCookie(w http.ResponseWriter, id string, expires time.Time, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    id,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,                 
		SameSite: http.SameSiteLaxMode, 
		Secure:   secure,               
	})
}

func clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

func (a *App) sessionKey(id string) string {
	m := hmac.New(sha256.New, a.SessionSecret)
	m.Write([]byte(id))
	return hex.EncodeToString(m.Sum(nil))
}

func (a *App) startSession(w http.ResponseWriter, userID int64) error {
	id, err := newSessionID()
	if err != nil {
		return err
	}
	expires := time.Now().Add(sessionTTL)
	if err := a.Sessions.Create(a.sessionKey(id), userID, expires); err != nil {
		return err
	}
	setSessionCookie(w, id, expires, a.CookieSecure)
	return nil
}

func normalizeEmail(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

func validEmail(s string) bool {
	if len(s) > 254 {
		return false
	}
	addr, err := mail.ParseAddress(s)

	return err == nil && addr.Address == s
}

// ---------- регистрация ----------

func (a *App) RegisterForm(w http.ResponseWriter, r *http.Request) {
	if _, ok := currentUser(r); ok {
		http.Redirect(w, r, "/expenses", http.StatusSeeOther)
		return
	}
	a.page(w, r, http.StatusOK, "register.html", "Регистрация", authPage{})
}

func (a *App) Register(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		a.badForm(w, r, err)
		return
	}
	email := normalizeEmail(r.FormValue("email"))
	password := r.FormValue("password")
	confirm := r.FormValue("password_confirm")

	var errs []string
	if !validEmail(email) {
		errs = append(errs, "Введите корректный email")
	}
	if len(password) < minPasswordLen {
		errs = append(errs, "Пароль должен быть не короче 8 символов")
	} else if len(password) > maxPasswordBytes {
		errs = append(errs, "Пароль слишком длинный (не более 72 байт)")
	} else if password != confirm {
		errs = append(errs, "Пароли не совпадают")
	}
	if len(errs) > 0 {
		a.page(w, r, http.StatusUnprocessableEntity, "register.html", "Регистрация",
			authPage{Email: email, Errors: errs})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	u, err := a.Users.Create(email, string(hash))
	if errors.Is(err, repository.ErrEmailTaken) {
		a.page(w, r, http.StatusUnprocessableEntity, "register.html", "Регистрация",
			authPage{Email: email, Errors: []string{"Пользователь с таким email уже существует"}})
		return
	}
	if err != nil {
		a.serverError(w, r, err)
		return
	}

	if err := a.startSession(w, u.ID); err != nil {
		a.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

// ---------- вход ----------

func (a *App) LoginForm(w http.ResponseWriter, r *http.Request) {
	if _, ok := currentUser(r); ok {
		http.Redirect(w, r, "/expenses", http.StatusSeeOther)
		return
	}
	a.page(w, r, http.StatusOK, "login.html", "Вход", authPage{})
}

func (a *App) Login(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		a.badForm(w, r, err)
		return
	}
	email := normalizeEmail(r.FormValue("email"))
	password := r.FormValue("password")

	fail := func() {
		a.page(w, r, http.StatusUnauthorized, "login.html", "Вход",
			authPage{Email: email, Errors: []string{"Неверный email или пароль"}})
	}

	u, err := a.Users.GetByEmail(email)
	if errors.Is(err, repository.ErrNotFound) {
		bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
		fail()
		return
	}
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		fail()
		return
	}
	if err := a.startSession(w, u.ID); err != nil {
		a.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

func (a *App) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		if err := a.Sessions.Delete(a.sessionKey(c.Value)); err != nil {
			a.serverError(w, r, err)
			return
		}
	}
	clearSessionCookie(w)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
