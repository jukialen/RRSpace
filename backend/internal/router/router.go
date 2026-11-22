package router

import (
	"context"
	"io"
	"net/http"

	"github.com/gorilla/mux"
	"rrspace/backend/internal/cache"
	"rrspace/backend/internal/config"
	"rrspace/backend/internal/handlers"
	"gorm.io/gorm"
)

type R2Client interface {
	UploadFile(ctx context.Context, key string, body io.Reader, ct string) (string, error)
}

func New(cfg *config.Config, db *gorm.DB, redis *cache.RedisClient, r2 R2Client, appwriteClient *appwrite.Client,) *mux.Router {
	r := mux.NewRouter()

	// Health check
	r.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	}).Methods(http.MethodGet)

	// Handlers
	authH := handlers.NewAuthHandler()
	studioH := handlers.NewStudioHandler(db)
	resourceH := handlers.NewResourceHandler(db)
	scheduleH := handlers.NewScheduleHandler(db)
	bookingH := handlers.NewBookingHandler(db)

	// --- PUBLICZNE ENDPOINTY ---
	r.HandleFunc("/auth/register", authH.Register).Methods(http.MethodPost)
	r.HandleFunc("/auth/login", authH.Login).Methods(http.MethodPost)

	// --- ZABEZPIECZONE ENDPOINTY (z AuthMiddleware) ---
	api := r.PathPrefix("/").Subrouter()
	api.Use(middleware.AuthMiddleware)
	api.HandleFunc("/auth/logout", authH.Logout).Methods(http.MethodPost)
	api.HandleFunc("/users/me", authH.Me).Methods(http.MethodGet)
	api.HandleFunc("/studios", studioH.CreateStudio).Methods(http.MethodPost)

	return r
}