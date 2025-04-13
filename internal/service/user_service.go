package service

import (
	"context"
	"fmt"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/Petstore/internal/models"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/Petstore/internal/repository"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/Petstore/internal/utils"
)

type UserService struct {
	userRepository repository.UserRepository
}

func NewUserService(userRepository repository.UserRepository) *UserService {
	return &UserService{userRepository: userRepository}
}

func (s *UserService) CreateUsersWithList(users []models.User) error {
	return s.userRepository.CreateUsersWithList(context.Background(), users)
}

func (s *UserService) GetUserByUsername(username string) (*models.User, error) {
	return s.userRepository.GetUserByUsername(context.Background(), username)
}

func (s *UserService) UpdateUser(username string, user models.User) error {
	return s.userRepository.UpdateUser(context.Background(), username, user)
}

func (s *UserService) DeleteUser(username string) error {
	return s.userRepository.DeleteUser(context.Background(), username)
}

func (s *UserService) Login(username, password string) (string, error) {
	// Проверяем пользователя и его пароль
	user, err := s.userRepository.GetUserByUsername(context.Background(), username)
	if err != nil {
		return "", fmt.Errorf("user not found")
	}

	// Проверка пароля
	if user.Password != password {
		return "", fmt.Errorf("invalid username/password supplied")
	}

	// Генерация токена
	token, err := utils.GenerateToken(user)
	if err != nil {
		return "", fmt.Errorf("failed to generate token")
	}

	return token, nil
}

func (s *UserService) LogoutUser(token string) error {
	// Для примера предположим, что операция завершения сессии всегда успешна
	return nil
}

func (s *UserService) CreateUsersWithArray(users []models.User) error {
	return s.userRepository.CreateUsersWithList(context.Background(), users)
}

func (s *UserService) CreateUser(user models.User) error {
	return s.userRepository.CreateUser(context.Background(), user)
}
