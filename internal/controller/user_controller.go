package controller

import (
	"encoding/json"
	"github.com/go-chi/chi"
	"net/http"
	"strings"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/Petstore/internal/models"
	"time"
)

type UserService interface {
	CreateUsersWithList(users []models.User) error
	GetUserByUsername(username string) (*models.User, error)
	UpdateUser(username string, user models.User) error
	DeleteUser(username string) error
	Login(username, password string) (string, error)
	LogoutUser(token string) error
	CreateUsersWithArray(users []models.User) error
	CreateUser(user models.User) error
}

type UserController struct {
	responder   Responder
	userService UserService
}

func NewUserController(responder Responder, userService UserService) *UserController {
	return &UserController{
		responder:   responder,
		userService: userService,
	}
}

// @Tags user
// @Summary Create multiple users with given input array
// @Description Creates a list of users with given input array
// @Accept  application/json
// @Produce  json
// @Param body body []models.User true "List of user objects"
// @Success 201 {array} models.User "Successfully created users"
// @x-order 1
// @Router /user/createWithList [post]
func (c *UserController) CreateUsersWithList(w http.ResponseWriter, r *http.Request) {
	var users []models.User
	if err := json.NewDecoder(r.Body).Decode(&users); err != nil {
		c.responder.RespondError(w, http.StatusBadRequest, "Invalid input data")
		return
	}

	if err := c.userService.CreateUsersWithList(users); err != nil {
		c.responder.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	c.responder.RespondJSON(w, http.StatusCreated, users)
}

// @Tags user
// @Summary Get user by username
// @Description Fetches a user by the provided username
// @Accept  application/json
// @Produce  json
// @Param username path string true "Username of the user to fetch"
// @Success 200 {object} models.User "Successfully fetched user"
// @x-order 2
// @Router /user/{username} [get]
func (c *UserController) GetUserByUsername(w http.ResponseWriter, r *http.Request) {
	username := chi.URLParam(r, "username")
	if username == "" {
		c.responder.RespondError(w, http.StatusBadRequest, "Invalid username supplied")
		return
	}

	// Получаем пользователя через сервис
	user, err := c.userService.GetUserByUsername(username)
	if err != nil {
		c.responder.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	c.responder.RespondJSON(w, http.StatusOK, user)
}

// @Tags user
// @Summary Update user details
// @Description Updates a user's details. This can only be done by the logged-in user.
// @Accept  application/json
// @Produce  json
// @Param username path string true "The username to update"
// @Param body body models.User true "Updated user object"
// @Success 200 {object} models.User "Successfully updated user"
// @x-order 3
// @Router /user/{username} [put]
func (c *UserController) UpdateUser(w http.ResponseWriter, r *http.Request) {
	username := chi.URLParam(r, "username")
	if username == "" {
		c.responder.RespondError(w, http.StatusBadRequest, "Invalid username supplied")
		return
	}
	var updatedUser models.User
	if err := json.NewDecoder(r.Body).Decode(&updatedUser); err != nil {
		c.responder.RespondError(w, http.StatusBadRequest, "Invalid user data")
		return
	}

	err := c.userService.UpdateUser(username, updatedUser)
	if err != nil {
		c.responder.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	c.responder.RespondJSON(w, http.StatusOK, updatedUser)
}

// @Tags user
// @Summary Delete user
// @Description This can only be done by the logged in user.
// @Accept  application/json
// @Produce  json
// @Param username path string true "The name that needs to be deleted"
// @Success 200 {object} map[string]string "User successfully deleted"
// @x-order 4
// @Router /user/{username} [delete]
func (c *UserController) DeleteUser(w http.ResponseWriter, r *http.Request) {
	username := chi.URLParam(r, "username")
	if username == "" {
		c.responder.RespondError(w, http.StatusBadRequest, "Invalid username supplied")
		return
	}

	err := c.userService.DeleteUser(username)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.responder.RespondError(w, http.StatusNotFound, "User not found")
			return
		}
		c.responder.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	c.responder.RespondJSON(w, http.StatusOK, map[string]string{"message": "User deleted"})
}

// @Tags user
// @Summary Logs user into the system
// @Description Logs user into the system and returns a token
// @Accept  application/json
// @Produce  json
// @Param username query string true "The user name for login"
// @Param password query string true "The password for login in clear text"
// @Success 200 {string} string "successful operation"
// @Header 200 {string} X-Expires-After "date in UTC when token expires"
// @Header 200 {integer} X-Rate-Limit "calls per hour allowed by the user"
// @x-order 5
// @Router /user/login [get]
func (c *UserController) Login(w http.ResponseWriter, r *http.Request) {
	// Получаем параметры из запроса
	username := r.URL.Query().Get("username")
	password := r.URL.Query().Get("password")

	// Проверяем, что оба параметра переданы
	if username == "" || password == "" {
		c.responder.RespondError(w, http.StatusBadRequest, "Invalid username/password supplied")
		return
	}

	// Пытаемся выполнить логин
	token, err := c.userService.Login(username, password)
	if err != nil {
		c.responder.RespondError(w, http.StatusUnauthorized, err.Error())
		return
	}

	expireTime := time.Now().Add(1 * time.Hour).Format(time.RFC1123)

	// Отправляем успешный ответ с токеном
	w.Header().Set("X-Expires-After", expireTime) // пример
	w.Header().Set("X-Rate-Limit", "100")         // пример
	c.responder.RespondJSON(w, http.StatusOK, token)
}

// @Tags user
// @Summary Logs out current logged in user session
// @Description Logs out current logged in user by invalidating the token
// @Accept  json
// @Produce  json
// @Success 200 {object} map[string]string "Logged out successfully"
// @x-order 6
// @Router /user/logout [get]
func (c *UserController) LogoutUser(w http.ResponseWriter, r *http.Request) {
	// Здесь предполагается, что токен хранится в заголовке Authorization, либо сессия в куках
	// Например, для логики с токеном:
	token := r.Header.Get("api_key")
	if token == "" {
		c.responder.RespondError(w, http.StatusBadRequest, "No token provided")
		return
	}

	// Логика выхода из системы (например, удаление токена из хранилища или базы данных)
	err := c.userService.LogoutUser(token)
	if err != nil {
		c.responder.RespondError(w, http.StatusInternalServerError, "Error logging out")
		return
	}

	// Успешный выход
	c.responder.RespondJSON(w, http.StatusOK, map[string]string{"token": token})
}

// @Tags user
// @Summary Creates list of users with given input array
// @Description Creates multiple users using an array of user objects
// @Accept  json
// @Produce  json
// @Param   users body []models.User true "List of user object"
// @Success 201 {array} models.User
// @x-order 7
// @Router /user/createWithArray [post]
func (c *UserController) CreateUsersWithArray(w http.ResponseWriter, r *http.Request) {
	var users []models.User
	if err := json.NewDecoder(r.Body).Decode(&users); err != nil {
		c.responder.RespondError(w, http.StatusBadRequest, "Invalid input data")
		return
	}

	// Несмотря на то, что OpenAPI описывает отдельные методы (CreateUsersWithArray и CreateUsersWithList),
	// логика создания пользователей у них одинакова. Отличается только формат входных данных,
	// поэтому используется общий метод сервиса.
	if err := c.userService.CreateUsersWithList(users); err != nil {
		c.responder.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	c.responder.RespondJSON(w, http.StatusCreated, users)
}

// @Tags user
// @Summary Create user
// @Description This can only be done by the logged in user.
// @Accept  json
// @Produce  json
// @Param   user body models.User true "Created user object"
// @Success 200 {object} map[string]string "User created successfully"
// @x-order 8
// @Router /user [post]
func (c *UserController) CreateUser(w http.ResponseWriter, r *http.Request) {
	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		c.responder.RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := c.userService.CreateUser(user); err != nil {
		c.responder.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	c.responder.RespondJSON(w, http.StatusCreated, map[string]string{"message": "User created successfully"})
}
