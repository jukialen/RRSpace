package booking

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"rrspace/backend/internal/cache"
	"rrspace/backend/internal/middleware"
	"rrspace/backend/internal/models"
	"gorm.io/gorm"
)

const bookingLockTTL = 15 // sekundy — wystarcza na check+create w DB

type BookingHandler struct {
	DB    *gorm.DB
	Redis *cache.RedisClient
}

func NewBookingHandler(db *gorm.DB, redis *cache.RedisClient) *BookingHandler {
	return &BookingHandler{DB: db, Redis: redis}
}

// CreateBooking — POST /bookings
func (h *BookingHandler) CreateBooking(w http.ResponseWriter, r *http.Request) {
	var booking models.Booking
	json.NewDecoder(r.Body).Decode(&booking)

	// Anti-double-booking: rozproszony lock na resource chroni przed
	// wyścigiem check-then-insert (dwa żądania rezerwujące ten sam slot).
	if h.Redis != nil {
		unlock, ok, err := h.Redis.Lock("booking:lock:"+booking.ResourceID, bookingLockTTL)
		if err != nil {
			// Redis niedostępny — fail-open: opieramy się na sprawdzeniu w DB.
			log.Printf("booking: lock niedostępny, rezerwacja bez locka: %v", err)
		} else if !ok {
			http.Error(w, `{"error":"resource is being booked, try again"}`, http.StatusConflict)
			return
		} else {
			defer unlock()
		}
	}

	// Walidacja: sprawdź czy slot jest wolny
	var conflict int64
	h.DB.Model(&models.Booking{}).
		Where("resource_id = ? AND status NOT IN ? AND start_at < ? AND end_at > ?",
			booking.ResourceID, []string{"cancelled"}, booking.EndAt, booking.StartAt).
		Count(&conflict)

	if conflict > 0 {
		http.Error(w, `{"error":"slot not available"}`, http.StatusConflict)
		return
	}

	booking.ClientID = middleware.GetUserFromContext(r).ID
	booking.Status = "pending"
	h.DB.Create(&booking)

	// Inwalidacja cache'a dostępności dla tego resource.
	h.invalidateSlots(booking.ResourceID)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(booking)
}

// ConfirmBooking — PATCH /bookings/:id/confirm
func (h *BookingHandler) ConfirmBooking(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var booking models.Booking
	if err := h.DB.First(&booking, "id = ?", id).Error; err != nil {
		http.NotFound(w, r)
		return
	}
	h.DB.Model(&models.Booking{}).Where("id = ?", id).Update("status", "confirmed")
	h.invalidateSlots(booking.ResourceID)
	w.WriteHeader(http.StatusOK)
}

// CancelBooking — PATCH /bookings/:id/cancel
func (h *BookingHandler) CancelBooking(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var booking models.Booking
	if err := h.DB.First(&booking, "id = ?", id).Error; err != nil {
		http.NotFound(w, r)
		return
	}
	h.DB.Model(&models.Booking{}).Where("id = ?", id).Update("status", "cancelled")
	h.invalidateSlots(booking.ResourceID)
	w.WriteHeader(http.StatusOK)
}

// invalidateSlots — czyści zcache'owane sloty dostępności danego resource.
func (h *BookingHandler) invalidateSlots(resourceID string) {
	if h.Redis != nil && resourceID != "" {
		_ = h.Redis.DelByPattern("slots:" + resourceID + ":*")
	}
}

func (h *BookingHandler) RegisterRoutes(r *mux.Router) {
	auth := func(h http.Handler) http.Handler {
		return middleware.AuthMiddleware(h)
	}

	r.Handle("/bookings", auth(http.HandlerFunc(h.CreateBooking))).Methods(http.MethodPost)
	r.Handle("/bookings/{id}/confirm", auth(http.HandlerFunc(h.ConfirmBooking))).Methods(http.MethodPatch)
	r.Handle("/bookings/{id}/cancel", auth(http.HandlerFunc(h.CancelBooking))).Methods(http.MethodPatch)
}
