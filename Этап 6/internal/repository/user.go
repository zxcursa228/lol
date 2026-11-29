package repository

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"spendtracker/internal/models"
)

var ErrEmailTaken = errors.New("repository: email уже зарегистрирован")

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(email, passwordHash string) (models.User, error) {
	res, err := r.db.Exec(
		`INSERT INTO users (email, password_hash, created_at) VALUES (?, ?, ?)`,
		email, passwordHash, time.Now().Unix())
	if err != nil {

		if strings.Contains(err.Error(), "UNIQUE") {
			return models.User{}, ErrEmailTaken
		}
		return models.User{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return models.User{}, err
	}
	return models.User{ID: id, Email: email, PasswordHash: passwordHash}, nil
}

func (r *UserRepository) GetByEmail(email string) (models.User, error) {
	var u models.User
	err := r.db.QueryRow(
		`SELECT id, email, password_hash FROM users WHERE email = ?`, email,
	).Scan(&u.ID, &u.Email, &u.PasswordHash)
	if errors.Is(err, sql.ErrNoRows) {
		return u, ErrNotFound
	}
	return u, err
}
