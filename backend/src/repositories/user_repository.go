package repositories

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"schedulii/src/models"
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (ur *UserRepository) CreateUser(user models.User) error {
	query := `
		INSERT INTO users 
		VALUES ($1, $2)
	`
	_, err := ur.db.Exec(
		context.Background(),
		query,
		user.UserId,
		user.UserEmail,
	)
	if err != nil {
		return err
	}
	return nil
}

func (ur *UserRepository) ReadUser(user models.User) (models.User, error) {
	query := `
		SELECT * FROM users 
		WHERE user_id = ($1)
	`
	result := ur.db.QueryRow(
		context.Background(),
		query,
		user.UserId,
	)
	err := result.Scan(
		&user.UserId,
		&user.UserEmail,
	)
	if err != nil {
		return user, err
	}
	return user, nil
}
