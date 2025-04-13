package utils

import (
	"os"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/Petstore/internal/models"
)

func GenerateToken(user *models.User) (string, error) {
	// сделал фиксированный токен
	return os.Getenv("FIXED_TOKEN"), nil
}
