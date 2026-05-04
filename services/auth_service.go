package services

import (
	"errors"
	"mini-upload-api/dto"
	"mini-upload-api/models"
	"mini-upload-api/repository"
	"mini-upload-api/utils"
)

type AuthService struct {
	userRepo *repository.UserRepository
}

func NewAuthService(userRepo *repository.UserRepository) *AuthService {
	return &AuthService{userRepo: userRepo}
}

func (s *AuthService) Register(input dto.RegisterInput) (models.User, error) {
	_, err := s.userRepo.FindByEmail(input.Email)
	if err == nil {
		return models.User{}, errors.New("email already exists")
	}

	hashedPassword, err := utils.HashPassword(input.Password)
	if err != nil {
		return models.User{}, err
	}

	user := models.User{
		Name:     input.Name,
		Email:    input.Email,
		Password: hashedPassword,
	}

	createdUser := s.userRepo.Create(user)
	return createdUser, nil
}

func (s *AuthService) Login(input dto.LoginInput) (string, models.User, error) {
	user, err := s.userRepo.FindByEmail(input.Email)
	if err != nil {
		return "", models.User{}, errors.New("invalid email or password")
	}

	if err := utils.ComparePassword(user.Password, input.Password); err != nil {
		return "", models.User{}, errors.New("invalid email or password")
	}

	token, err := utils.GenerateToken(user.ID, user.Email)
	if err != nil {
		return "", models.User{}, err
	}

	return token, *user, nil
}

func (s *AuthService) GetMe(userID int) (models.User, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return models.User{}, err
	}
	return *user, nil
}
