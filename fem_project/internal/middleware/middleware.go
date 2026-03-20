package middleware

import (
	"context"
	"log"
	"net/http"
	"strings"

	"github.com/douglaswangome/fem_project/internal/store"
	"github.com/douglaswangome/fem_project/internal/tokens"
	"github.com/douglaswangome/fem_project/internal/utils"
)

type UserMiddleware struct {
	UserStore store.UserStore
	Logger    *log.Logger
}

type contextKey string

const UserContextKey = contextKey("userKey")

func SetUser(r *http.Request, user *store.User) *http.Request {
	ctx := context.WithValue(r.Context(), UserContextKey, user)
	return r.WithContext(ctx)
}

func GetUser(r *http.Request) *store.User {
	user, ok := r.Context().Value(UserContextKey).(*store.User)
	if !ok {
		// This should never happen if the middleware is used correctly, but we panic here to catch any issues during development.
		panic("User not found in context")
	}

	return user
}

func (m *UserMiddleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Authorization")
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			r = SetUser(r, store.AnonymousUser)
			next.ServeHTTP(w, r)
			return
		}

		headerParts := strings.Split(authHeader, " ") // Expecting "Bearer <token>"
		if len(headerParts) != 2 || headerParts[0] != "Bearer" {
			err := utils.WriteJson(w, http.StatusUnauthorized, utils.Envelope{"error": "Invalid Authorization header format"})
			if err != nil {
				m.Logger.Printf("Error writing JSON response: %v", err)
				return
			}
			return
		}

		token := headerParts[1]
		user, err := m.UserStore.GetUserByToken(tokens.ScopeAuth, token)
		if err != nil {
			m.Logger.Printf("Error retrieving user by token: %v", err)
			err := utils.WriteJson(w, http.StatusUnauthorized, utils.Envelope{"error": "Invalid or expired token"})
			if err != nil {
				m.Logger.Printf("Error writing JSON response: %v", err)
				return
			}
			return
		}

		if user == nil {
			utils.WriteJson(w, http.StatusUnauthorized, utils.Envelope{"error": "Invalid or expired token"})
			if err != nil {
				m.Logger.Printf("Error writing JSON response: %v", err)
				return
			}
			return
		}

		r = SetUser(r, user)
		next.ServeHTTP(w, r)
	})
}

func (m *UserMiddleware) RequireAuthenticatedUser(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := GetUser(r)
		if user.IsAnonymous() {
			err := utils.WriteJson(w, http.StatusUnauthorized, utils.Envelope{"error": "You must be authenticated to access this resource"})
			if err != nil {
				m.Logger.Printf("Error writing JSON response: %v", err)
				return
			}
			return
		}

		next.ServeHTTP(w, r)
	}
}
