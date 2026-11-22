package httpresutil

import (
	"encoding/json"
	"net/http"
)

// Zwraca konkretny typ T, a nie żaden ogólny obiekt
func ReadJSON[T any](w http.ResponseWriter, r *http.Request) (T, error) {
	var data T

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Niepoprawne dane"})
		return data, err
	}

	return data, nil
}