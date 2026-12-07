package auth

import (
	"encoding/json"
	"net/http"
	"log"
  "errors"

	"github.com/gorilla/mux"
	"github.com/appwrite/sdk-for-go/v7/account"
	"github.com/appwrite/sdk-for-go/v7/appwrite"
	"github.com/appwrite/sdk-for-go/v7/client"
	"github.com/appwrite/sdk-for-go/v7/id"

	"rrspace/backend/internal/middleware"
  helperJson "rrspace/backend/internal/helpers"
	globalTypes "rrspace/backend/internal/types"
)

type AuthHandler struct{
	client *appwrite.Client
 origin string
}

func NewAuthHandler(client *appwrite.Client, origin string) *AuthHandler {
	return &AuthHandler{client: client, origin: origin}
}

// Register — rejestracja (deleguje do Appwrite)
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req types.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}

	usersService := account.New(h.client)
	user, err := usersService.Create(id.Unique(), req.email, req.password, usersService.WithCreateName(req.name))

	if err != nil {
		var appwriteError *client.AppwriteError
		if errors.As(err, &appwriteError) log.Printf("Appwrite error %d: %s", appwriteError.GetStatusCode(), appwriteError.GetMessage())

    helperJson.writeError(w, appwriteError.GetStatusCode(), "registration_failed", appwriteError.GetMessage())

		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(globalTypes.ErrorResponse{
			Error:   "registration_failed",
			Message: err.Error(),
		})

		return
	}

resVerification, errVerification := service.CreateEmailVerification("https://example.com")

    if errVerification != nil {
      helperJson.writeJSON(w, http.StatusBadRequest, globalTypes.AuthResponse(Error: "verification_error",  Message: "The email verification message could not be sent"))

      return
    }


	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(globalTypes.AuthResponse{
		Status: "ok",
		User: &globalTypes.AuthRegisterResponse{
			ID:    user.Id,
			Email: user.Email,
			Name:  user.Name,
		},
	})

 return
}

// Login (Appwrite sessions)
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	req, jsonErr := httputil.ReadJSON[globalTypes.LoginRequest](w, r)
	if jsonErr != nil { return }

	loginService := account.New(h.client)
	session, user, err := loginService.CreateEmailPasswordSession(req.Email, req.Password)

	w.Header().Set("Content-Type", "application/json")
	
	if err != nil {
		var appwriteError *client.AppwriteError
		if errors.As(err, &appwriteError) {
			log.Printf("Appwrite error %d: %s", appwriteError.GetStatusCode(), appwriteError.GetMessage())
		}
		
		w.WriteHeader(appwriteError.GetStatusCode())
		json.NewEncoder(w).Encode(globalTypes.ErrorResponse{
			Error:   "login_failed",
			Message: err.Error(),
			User: &globalTypes.AuthLoginResponse{
			Session: nil,
		},
		})	
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(globalTypes.AuthResponse{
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