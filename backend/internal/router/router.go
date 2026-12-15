package router

import (
	"context"
	"io"
	"net/http"
	"gorm.io/gorm"

	"github.com/gorilla/mux"
	"github.com/appwrite/sdk-for-go/v7/appwrite"
	"rrspace/backend/internal/middleware"
	"rrspace/backend/internal/cache"
	"rrspace/backend/internal/config"
	"rrspace/backend/internal/handlers/auth"
	"rrspace/backend/internal/handlers/space"
	"rrspace/backend/internal/handlers/resource"
	"rrspace/backend/internal/handlers/schedule"
	"rrspace/backend/internal/handlers/booking"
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
	authH := auth.NewAuthHandler(appwriteClient, cfg)
	studioH := space.NewStudioHandler(db)
	resourceH := resource.NewResourceHandler(db)
	scheduleH := schedule.NewScheduleHandler(db, redis)
	bookingH := booking.NewBookingHandler(db, redis)

	// --- PUBLICZNE ENDPOINTY ---
	r.HandleFunc("/auth/register", authH.Register).Methods(http.MethodPost)
	r.HandleFunc("/auth/login", authH.Login).Methods(http.MethodPost)
	r.HandleFunc("/auth/verify-email", authH.ConfirmVerificationEmail).Methods(http.MethodGet)

	// --- REZERWACJE / HARMONOGRAMY / ZASOBY (auth w RegisterRoutes) ---
	resourceH.RegisterRoutes(r)
	scheduleH.RegisterRoutes(r)
	bookingH.RegisterRoutes(r)

	// --- ZABEZPIECZONE ENDPOINTY (z AuthMiddleware) ---
	api := r.PathPrefix("/").Subrouter()
	api.Use(middleware.AuthMiddleware)
	api.HandleFunc("/auth/logout", authH.Logout).Methods(http.MethodPost)
	api.HandleFunc("/users/me", authH.Me).Methods(http.MethodGet)
	api.HandleFunc("/studios", studioH.CreateStudio).Methods(http.MethodPost)

	return r
}
