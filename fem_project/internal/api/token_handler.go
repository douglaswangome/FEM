package api

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/douglaswangome/fem_project/internal/store"
	"github.com/douglaswangome/fem_project/internal/tokens"
	"github.com/douglaswangome/fem_project/internal/utils"
)

type TokenHandler struct {
	tokenStore store.TokenStore
	userStore  store.UserStore
	logger     *log.Logger
}

type createTokenRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func NewTokenHandler(tokenStore store.TokenStore, userStore store.UserStore, logger *log.Logger) *TokenHandler {
	return &TokenHandler{
		tokenStore: tokenStore,
		userStore:  userStore,
		logger:     logger,
	}
}

func (t *TokenHandler) HandleCreateToken(w http.ResponseWriter, r *http.Request) {
	var req createTokenRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		t.logger.Printf("Error decoding request body: %v", err)
		err := utils.WriteJson(w, http.StatusBadRequest, utils.Envelope{"error": err.Error()})
		if err != nil {
			t.logger.Printf("Error writing JSON response: %v", err)
		}
		return
	}

	user, err := t.userStore.GetUserByUsername(req.Username)
	if err != nil || user == nil {
		t.logger.Printf("User not found: %v", err)
		err := utils.WriteJson(w, http.StatusUnauthorized, utils.Envelope{"error": "invalid credentials"})
		if err != nil {
			t.logger.Printf("Error writing JSON response: %v", err)
		}
		return
	}

	match, err := user.PasswordHash.Matches(req.Password)
	if err != nil {
		t.logger.Printf("Error comparing password hash: %v", err)
		err := utils.WriteJson(w, http.StatusInternalServerError, utils.Envelope{"error": "internal server error"})
		if err != nil {
			t.logger.Printf("Error writing JSON response: %v", err)
		}
		return
	}
	if !match {
		t.logger.Printf("Invalid password for user: %s", req.Username)
		err := utils.WriteJson(w, http.StatusUnauthorized, utils.Envelope{"error": "invalid credentials"})
		if err != nil {
			t.logger.Printf("Error writing JSON response: %v", err)
		}
	}

	token, err := t.tokenStore.CreateNewToken(user.ID, 24*time.Hour, tokens.ScopeAuth)
	if err != nil {
		t.logger.Printf("Error creating token: %v", err)
		err := utils.WriteJson(w, http.StatusInternalServerError, utils.Envelope{"error": "failed to create token"})
		if err != nil {
			t.logger.Printf("Error writing JSON response: %v", err)
		}
	}

	err = utils.WriteJson(w, http.StatusOK, utils.Envelope{"token": token})
	if err != nil {
		t.logger.Printf("Error writing JSON response: %v", err)
	}
}
