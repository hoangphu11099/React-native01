package repository

import (
	"errors"
	"mini-upload-api/models"
	"strings"
)

type UserRepository struct {
	users  []models.User
	nextID int
}

func NewUserRepository() *UserRepository {
	return &UserRepository{
		users:  []models.User{},
		nextID: 1,
	}
}

func (r *UserRepository) Create(user models.User) models.User {
	user.ID = r.nextID
	r.nextID++
	r.users = append(r.users, user)
	return user
}

func (r *UserRepository) FindByEmail(email string) (*models.User, error) {
	for i := range r.users {
		if strings.EqualFold(r.users[i].Email, email) {
			return &r.users[i], nil
		}
	}
	return nil, errors.New("user not found")
}

func (r *UserRepository) FindByID(id int) (*models.User, error) {
	for i := range r.users {
		if r.users[i].ID == id {
			return &r.users[i], nil
		}
	}
	return nil, errors.New("user not found")
}
