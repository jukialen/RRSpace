package schedule

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"rrspace/backend/internal/cache"
	"rrspace/backend/internal/middleware"
	"rrspace/backend/internal/models"
	"gorm.io/gorm"
)

type ScheduleHandler struct {
	DB    *gorm.DB
	Redis *cache.RedisClient
}

func NewScheduleHandler(db *gorm.DB, redis *cache.RedisClient) *ScheduleHandler {
	return &ScheduleHandler{DB: db, Redis: redis}
}

// ListSchedules — GET /studios/:id/resources/:rid/schedules
func (h *ScheduleHandler) ListSchedules(w http.ResponseWriter, r *http.Request) {
	rid := mux.Vars(r)["rid"]
	var schedules []models.Schedule
	h.DB.Where("resource_id = ?", rid).Find(&schedules)
	json.NewEncoder(w).Encode(schedules)
}

// CreateSchedule — POST /studios/:id/resources/:rid/schedules
func (h *ScheduleHandler) CreateSchedule(w http.ResponseWriter, r *http.Request) {
	rid := mux.Vars(r)["rid"]
	var sched models.Schedule
	json.NewDecoder(r.Body).Decode(&sched)
	sched.ResourceID = rid
	h.DB.Create(&sched)
	// Zmiana harmonogramu wpływa na sloty — czyścimy cache.
	h.invalidateSlots(rid)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(sched)
}

// GenerateSlots — GET /studios/:id/resources/:rid/slots?date=2026-11-15
// Algorytm generowania slotów z uwzględnieniem exceptionów
// Wynik jest cache'owany read-through (krótki TTL), bo to read-heavy endpoint.
func (h *ScheduleHandler) GenerateSlots(w http.ResponseWriter, r *http.Request) {
	rid := mux.Vars(r)["rid"]
	dateStr := r.URL.Query().Get("date")
	if dateStr == "" {
		http.Error(w, `{"error":"date param required"}`, http.StatusBadRequest)
		return
	}
	day, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		http.Error(w, `{"error":"invalid date"}`, http.StatusBadRequest)
		return
	}

	payload, err := h.slotPayload(rid, day, dateStr)
	if err != nil {
		http.Error(w, `{"error":"internal"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(payload))
}

// slotPayload — ładuje sloty z cache'a, a przy miss liczy z DB i cache'uje.
func (h *ScheduleHandler) slotPayload(rid string, day time.Time, dateStr string) (string, error) {
	loader := func() (string, error) {
		var schedules []models.Schedule
		h.DB.Where("resource_id = ? AND day_of_week = ?", rid, int(day.Weekday())).Find(&schedules)

		var exceptions []models.ScheduleException
		h.DB.Where("resource_id = ? AND date_from <= ? AND date_to >= ?", rid, day, day).Find(&exceptions)

		slots := generateSlots(schedules, exceptions, day)
		b, err := json.Marshal(slots)
		return string(b), err
	}

	key := "slots:" + rid + ":" + dateStr
	if h.Redis != nil {
		return h.Redis.GetOrLoad(key, 60, loader)
	}
	return loader()
}

// AddException — POST /resources/:id/exceptions
func (h *ScheduleHandler) AddException(w http.ResponseWriter, r *http.Request) {
	rid := mux.Vars(r)["id"]
	var ex models.ScheduleException
	json.NewDecoder(r.Body).Decode(&ex)
	ex.ResourceID = rid
	h.DB.Create(&ex)
	// Exceptiony wpływają na sloty — czyścimy cache.
	h.invalidateSlots(rid)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(ex)
}

// generateSlots — rdzeń algorytmu
func generateSlots(schedules []models.Schedule, exceptions []models.ScheduleException, day time.Time) []models.TimeSlot {
	var slots []models.TimeSlot

	// Sprawdź czy jest blokada
	for _, ex := range exceptions {
		if ex.IsBlocked {
			return slots // puste — cały dzień zablokowany
		}
	}

	for _, sched := range schedules {
		openT, _ := time.Parse("15:04", sched.OpenTime)
		closeT, _ := time.Parse("15:04", sched.CloseTime)

		// Nadpisanie z exceptionów
		for _, ex := range exceptions {
			if ex.OverrideOpenTime != nil {
				openT, _ = time.Parse("15:04", *ex.OverrideOpenTime)
			}
			if ex.OverrideCloseTime != nil {
				closeT, _ = time.Parse("15:04", *ex.OverrideCloseTime)
			}
		}

		dur := time.Duration(sched.SlotDurationMinutes) * time.Minute
		for t := openT; t.Add(dur).Hour() <= closeT.Hour(); t = t.Add(dur) {
			start := time.Date(day.Year(), day.Month(), day.Day(), t.Hour(), t.Minute(), 0, 0, time.Local)
			end := start.Add(dur)

			slot := models.TimeSlot{
				ResourceID: sched.ResourceID,
				Date:       day.Format("2006-01-02"),
				StartAt:    start,
				EndAt:      end,
				Available:  true, // TODO: sprawdź collision z bookings
			}
			slots = append(slots, slot)
		}
	}
	return slots
}

// invalidateSlots — czyści zcache'owane sloty danego resource.
func (h *ScheduleHandler) invalidateSlots(resourceID string) {
	if h.Redis != nil && resourceID != "" {
		_ = h.Redis.DelByPattern("slots:" + resourceID + ":*")
	}
}

func (h *ScheduleHandler) RegisterRoutes(r *mux.Router) {
	owner := func(h http.Handler) http.Handler {
		return middleware.RequireRole("owner")(h)
	}

	r.HandleFunc("/studios/{id}/resources/{rid}/schedules", h.ListSchedules).Methods(http.MethodGet)
	r.Handle("/studios/{id}/resources/{rid}/schedules", owner(http.HandlerFunc(h.CreateSchedule))).Methods(http.MethodPost)
	r.HandleFunc("/studios/{id}/resources/{rid}/slots", h.GenerateSlots).Methods(http.MethodGet)
	r.Handle("/resources/{id}/exceptions", owner(http.HandlerFunc(h.AddException))).Methods(http.MethodPost)
}
