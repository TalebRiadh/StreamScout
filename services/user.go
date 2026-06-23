package services

import (
	"database/sql"
	"errors"

	"stream-scout/db"
	"stream-scout/models"

	"golang.org/x/crypto/bcrypt"
)

func CreateUser(email, password string) error {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	_, err = db.DB.Exec(
		"INSERT INTO users (email, password) VALUES ($1, $2)",
		email,
		string(hashed),
	)
	return err
}

func AuthenticateUser(email, password string) (*models.User, error) {
	user := &models.User{}

	err := db.DB.QueryRow(
		"SELECT id, email, password FROM users WHERE email=$1",
		email,
	).Scan(&user.ID, &user.Email, &user.Password)

	if err == sql.ErrNoRows {
		return nil, errors.New("invalid credentials")
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(password),
	)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	return user, nil
}
