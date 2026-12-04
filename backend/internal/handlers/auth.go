package auth

import (
	"encoding/json"
	"net/http"
	"fmt"
	"log"

	"github.com/gorilla/mux"
	"github.com/appwrite/sdk-for-go/v7/appwrite"
	"github.com/appwrite/sdk-for-go/v7/account"
	"github.com/appwrite/sdk-for-go/v7/id"

	"rrspace/backend/internal/middleware"
	"rrspace/backend/internal/types"
)

type AuthHandler struct{
	client *appwrite.Client
}

func NewAuthHandler(client *appwrite.Client) *AuthHandler {
	return &AuthHandler{client: client}
}

// Register — rejestracja (deleguje do Appwrite)
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	usersService := users.NewUsers(h.client)

	req, jsonErr := httputil.ReadJSON[globalTypes.RegisterRequest](w, r)
	if jsonErr != nil {
		return
	}

	user, err := usersService.Create(
		id.Unique(),
		users.WithCreateEmail(req.email),
		users.WithCreatePassword(req.password),
		users.WithCreateName(req.name),
	)

	if err != nil {
		var appwriteError *client.AppwriteError
		if errors.As(err, &appwriteError) {
			log.Fatalf("Appwrite error %d: %s", appwriteError.GetStatusCode(), appwriteError.GetMessage())
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(types.ErrorResponse{
			Error:   "registration_failed",
			Message: err.Error(),
		})
		
		return
	}


	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(types.AuthResponse{
		Status: "ok",
		User: &globalTypes.AuthRegisterResponse{
			ID:    user.Id,
			Email: user.Email,
			Name:  user.Name,
		},
	})
}

// Login (Appwrite sessions)
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	req, jsonErr := httputil.ReadJSON[globalTypes.LoginRequest](w, r)
	if jsonErr != nil { return }

	loginService := account.New(h.client)
	session, user, err := loginService.CreateEmailPasswordSession(req.Email, req.Password, ervice.WithCreateEmailPasswordSessionDuration(60))

	w.Header().Set("Content-Type", "application/json")
	
	if err != nil {
		var appwriteError *client.AppwriteError
		if errors.As(err, &appwriteError) {
			log.Printf("Appwrite error %d: %s", appwriteError.GetStatusCode(), appwriteError.GetMessage())
		}
		
		w.WriteHeader(appwriteError.GetStatusCode())
		json.NewEncoder(w).Encode(types.ErrorResponse{
			Error:   "login_failed",
			Message: err.Error(),
			User: &globalTypes.AuthLoginResponse{
			Session: nil,
		},
		})	
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(types.AuthResponse{
		Error:   nil,
		Message: nil,
		User: &globalTypes.AuthLoginResponse{
			Session: session,
		},
	})
}

// Logout — session invalidation
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// Me — GET /users/me
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r)
	if user == nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

// UpdateMe — PATCH /users/me
func (h *AuthHandler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	// TODO: walidacja, zapis do Appwrite + lokalnie
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}