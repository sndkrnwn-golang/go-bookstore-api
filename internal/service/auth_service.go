package service

import (
	"github.com/sndkrnwn-golang/go-bookstore-api/internal/models"
	"github.com/sndkrnwn-golang/go-bookstore-api/internal/repository"
	"github.com/sndkrnwn-golang/go-bookstore-api/internal/utils"
)

type AuthService struct {
	Repo *repository.AuthRepository
}

func (s *AuthService) Register(
	user models.User,
) error {
	hashedPassword, err := utils.HashPassword(
		user.Password,
	)

	if err != nil {
		return err
	}

	user.Password = hashedPassword

	return s.Repo.CreateUser(user)
}

func (s *AuthService) Login(
	email string,
	password string,
) (string, error) {
	user, err := s.Repo.GetUserByEmail(email)

	if err != nil {
		return "", err
	}

	err = utils.CheckPassword(
		user.Password,
		password,
	)

	if err != nil {
		return "", err
	}

	token, err := utils.GenerateJWT(
		user.ID,
		user.Email,
	)

	if err != nil {
		return "", err
	}

	return token, nil
}