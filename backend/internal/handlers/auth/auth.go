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

	middleware "rrspace/backend/internal/middleware"
	config "rrspace/backend/internal/config"
  helpers "rrspace/backend/internal/helpers"
	globalTypes "rrspace/backend/internal/types"
)

type AuthHandler struct{
	client *appwrite.Client
 	cfg    *config.Config
}

func NewAuthHandler(client *appwrite.Client, cfg *config.Config) *AuthHandler {
	return &AuthHandler{client: client, cfg: cfg}
}

// Register — rejestracja (deleguje do Appwrite)
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req globalTypes.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		helpers.WriteError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}

	usersService := account.New(h.client)
	_, err := usersService.Create(id.Unique(), req.Email, req.Password, usersService.WithCreateName(req.Name))

	if err != nil {
		helpers.WriteAppwriteError(w, err, http.StatusBadRequest, "registration_failed")
		return
	}

	session, err := usersService.CreateEmailPasswordSession(req.Email, req.Password)
	if err != nil {
    helpers.WriteAppwriteError(w, err, http.StatusInternalServerError, "session_failed")
    return
	}

	if errVerification := h.VerificationEmail(session.Secret); errVerification != nil {
		helpers.WriteAppwriteError(w, errVerification, http.StatusInternalServerError, "verification_failed")
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(globalTypes.AuthRegisterResponse{ Status: http.StatusCreated })

 return
}

// Login (Appwrite sessions)
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	req, jsonErr := httputil.ReadJSON[globalTypes.LoginRequest](w, r)
	if jsonErr != nil { return }

	loginService := account.New(h.client)
	session, user, err := loginService.CreateEmailPasswordSession(req.Email, req.Password)

	if err != nil {
		helpers.WriteAppwriteError(w, err, http.StatusBadRequest, "login_failed")
    return
	}

  helpers.SetSessionCookie(w, session.Secret, h.cfg.APP_ENV)

	helpers.WriteJSON(w, http.StatusOK, globalTypes.AuthResponse{
		Error:   nil,
		Message: nil,
		User: &globalTypes.AuthLoginResponse{
			Session: session,
		},
	})

 return
}

//Verification Email
func (h *AuthHandler) VerificationEmail(sessionSecret string) error {
	userClient := h.cfg.ConfigAppwriteWithSession(sessionSecret)

	_, err := account.New(userClient).CreateEmailVerification(h.cfg.APIURL + "/auth/verify-email")
	return err
}

//Confirm Verification Email
func (h *AuthHandler) ConfirmVerificationEmail(w http.ResponseWriter, r *http.Request) {
	userId := r.URL.Query().Get("userId")
	secret := r.URL.Query().Get("secret")

	if userId == "" || secret == "" {
		helpers.WriteError(w, http.StatusBadRequest, "missing_params", "Brak parametru userId lub secret")
		return
	}

	ConfirmVerificationService := account.New(h.client)
	_, err := ConfirmVerificationService.UpdateEmailVerification(userId, secret)

	if err != nil {
		helpers.WriteAppwriteError(w, err, http.StatusBadRequest, "verification_failed")
		return
	}

	http.Redirect(w, r, h.cfg.ORIGIN+"/login?verified=true", http.StatusSeeOther)
	return
}

// Logout — session invalidation
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {

  sessionSecret := middleware.GetSessionSecretFromContext(r)
  	if sessionSecret == "" {
  		helpers.WriteError(w, http.StatusUnauthorized, "unauthorized", "missing session")
  		return
  	}

    userClient := h.cfg.ConfigAppwriteWithSession(sessionSecret)
  	acctService := account.New(userClient)

  	if err := acctService.DeleteSession("current"); err != nil {
    	helpers.WriteAppwriteError(w, err, http.StatusInternalServerError, "logout failed")
      return
  	}

    helpers.ClearSessionCookie(w, h.cfg.APP_ENV)
  	helpers.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// Me — GET /users/me
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r)
  	if user == nil {
  		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
  		return
  	}
  	writeJSON(w, http.StatusOK, user)
}

// UpdateMe — PATCH /users/me
func (h *AuthHandler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	// TODO: walidacja, zapis do Appwrite + lokalnie
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}