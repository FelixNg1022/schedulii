package services

import (
	"schedulii/src/models"
)

type UserService struct {
	repository UserRepositor
}

type UserRepositor interface {
	CreateUser(user models.User) error
	ReadUser(user models.User) (models.User, error)
}

func NewUserService(repository UserRepositor) *UserService {
	return &UserService{
		repository: repository,
	}
}

func (us *UserService) CreateUser(user models.User) error {
	err := us.repository.CreateUser(user)
	if err != nil {
		return err
	}
	return nil
}

func (us *UserService) ReadUser(user models.User) (models.User, error) {
	result, err := us.repository.ReadUser(user)
	if err != nil {
		return result, err
	}
	return result, nil
}
