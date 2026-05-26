package repository

import (
	"github.com/sndkrnwn-golang/go-bookstore-api/internal/models"
	"database/sql"
)

type AuthRepository struct {
	DB *sql.DB
}

func (r *AuthRepository) CreateUser(
	user models.User,
) error {
	_, err := r.DB.Exec(
		`INSERT INTO users(name, email, password)
		VALUES (?,?,?)
		`,
		user.Name,
		user.Email,
		user.Password,
	)

	return err
}

func (r *AuthRepository) GetUserByEmail(
	email string,
) (*models.User, error) {
	row := r.DB.QueryRow(`
		SELECT id, name, email, password
		FROM users
		WHERE email = ?
	`, email)

	var user models.User

	err := row.Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Password,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}