package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"go-sample-rest-api/internal/providers/db"
	"go-sample-rest-api/internal/user/model"
	"go-sample-rest-api/logging"

	"github.com/sirupsen/logrus"
)

type Store struct {
	db db.DB
}

func NewStore(db db.DB) *Store {
	return &Store{db: db}
}

func (s *Store) CreateUser(ctx context.Context, user model.User) error {
	log := logging.GetLogger()
	_, err := s.db.ExecContext(ctx, "INSERT INTO users (firstName, lastName, email, password) VALUES ($1, $2, $3, $4)", user.FirstName, user.LastName, user.Email, user.Password)
	if err != nil {
		log.WithFields(logrus.Fields{
			"error": err,
			"email": user.Email,
		}).Error("Failed to create user")
		return err
	}

	log.WithFields(logrus.Fields{
		"email": user.Email,
	}).Info("User created successfully")
	return nil
}

func (s *Store) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	return scanUser(s.db.QueryRowContext(ctx, "SELECT * FROM users WHERE email = $1", email))
}

func (s *Store) GetUserByID(ctx context.Context, id int) (*model.User, error) {
	return scanUser(s.db.QueryRowContext(ctx, "SELECT * FROM users WHERE id = $1", id))
}

func scanUser(row *sql.Row) (*model.User, error) {
	user := new(model.User)

	err := row.Scan(
		&user.ID,
		&user.FirstName,
		&user.LastName,
		&user.Email,
		&user.Password,
		&user.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("user not found")
	}
	if err != nil {
		return nil, err
	}

	if user.ID == 0 {
		return nil, fmt.Errorf("user not found")
	}

	return user, nil
}
