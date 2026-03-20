package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"

	"github.com/douglaswangome/fem_project/internal/store"
	"github.com/douglaswangome/fem_project/internal/utils"
)

type registerUserRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Bio      string `json:"bio"`
}

type UserHandler struct {
	userStore store.UserStore
	logger    *log.Logger
}

func NewUserHandler(userStore store.UserStore, logger *log.Logger) *UserHandler {
	return &UserHandler{
		userStore: userStore,
		logger:    logger,
	}
}

func (u *UserHandler) HandleRegisterUser(w http.ResponseWriter, r *http.Request) {
	var req registerUserRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		u.logger.Printf("Error decoding request body: %v", err)
		err := utils.WriteJson(w, http.StatusBadRequest, utils.Envelope{"error": err.Error()})
		if err != nil {
			u.logger.Printf("Error writing JSON response: %v", err)
		}
		return
	}

	err = u.validateRegisterUserRequest(&req)
	if err != nil {
		u.logger.Printf("Validation error: %v", err)
		err := utils.WriteJson(w, http.StatusBadRequest, utils.Envelope{"error": err.Error()})
		if err != nil {
			u.logger.Printf("Error writing JSON response: %v", err)
		}
		return
	}

	user := &store.User{
		Username: req.Username,
		Email:    req.Email,
	}
	if req.Bio != "" {
		user.Bio = req.Bio
	}

	err = user.PasswordHash.Set(req.Password)
	if err != nil {
		u.logger.Printf("Error hashing password: %v", err)
		err := utils.WriteJson(w, http.StatusInternalServerError, utils.Envelope{"error": "Failed to register user"})
		if err != nil {
			u.logger.Printf("Error writing JSON response: %v", err)
		}
		return
	}

	err = u.userStore.CreateUser(user)
	if err != nil {
		u.logger.Printf("Error creating user: %v", err)
		err := utils.WriteJson(w, http.StatusInternalServerError, utils.Envelope{"error": "Failed to register user"})
		if err != nil {
			u.logger.Printf("Error writing JSON response: %v", err)
		}
		return
	}

	err = utils.WriteJson(w, http.StatusCreated, utils.Envelope{"user": user})
	if err != nil {
		u.logger.Printf("Error writing JSON response: %v", err)
	}
}

func (u *UserHandler) validateRegisterUserRequest(req *registerUserRequest) error {
	if req.Username == "" {
		return errors.New("username is required")
	}

	if len(req.Username) > 50 {
		return errors.New("username must be less than 50 characters")
	}

	if req.Email == "" {
		return errors.New("email is required")
	}
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(req.Email) {
		return errors.New("invalid email format")
	}

	if req.Password == "" {
		return errors.New("password is required")
	}

	if len(req.Password) < 8 {
		return errors.New("password must be at least 8 characters long")
	}

	if len(req.Bio) > 500 {
		return errors.New("bio must be less than 500 characters")
	}

	return nil
}
