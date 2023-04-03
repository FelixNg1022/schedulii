package services

import (
	"testing"

	"schedulii/src/models"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
)

var userService *UserService
var mockUserRepository MockUserRepository
var dummyUser models.User

type MockUserRepository struct{}

var mockCreateUser func(user models.User) error
var mockReadUser func(user models.User) (models.User, error)
var mockUpdateUser func(user models.User) error

func (mock *MockUserRepository) CreateUser(user models.User) error {
	return mockCreateUser(user)
}

func (mock *MockUserRepository) ReadUser(user models.User) (models.User, error) {
	return mockReadUser(user)
}

func (mock *MockUserRepository) UpdateUser(user models.User) error {
	return mockUpdateUser(user)
}

func initUserServiceTest() {
	mockUserRepository = MockUserRepository{}
	userService = NewUserService(&mockUserRepository)

	dummyUser = models.User{
		Username: "User",
	}
}

func TestUserService(t *testing.T) {
	initUserServiceTest()

	t.Run(
		"CreateEvent user returns correctly",
		func(t *testing.T) {
			mockCreateUser = func(user models.User) error {
				return nil
			}

			err := userService.CreateUser(dummyUser)
			assert.Nil(t, err)
		},
	)

	t.Run(
		"CreateEvent user throws an error",
		func(t *testing.T) {
			mockCreateUser = func(user models.User) error {
				return pgx.ErrNoRows
			}

			err := userService.CreateUser(dummyUser)
			assert.Error(t, err)
		},
	)

	t.Run(
		"ReadEvent user returns correctly",
		func(t *testing.T) {
			mockReadUser = func(user models.User) (models.User, error) {
				return user, nil
			}

			result, err := userService.ReadUser(dummyUser)
			assert.Nil(t, err)
			assert.Equal(t, result, dummyUser)
		},
	)

	t.Run(
		"ReadEvent user returns an error",
		func(t *testing.T) {
			mockReadUser = func(user models.User) (models.User, error) {
				return user, pgx.ErrNoRows
			}

			_, err := userService.ReadUser(dummyUser)
			assert.Error(t, err)
		},
	)
}
