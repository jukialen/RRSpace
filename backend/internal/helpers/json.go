package helperJson

import (
	"encoding/json"
	"net/http"
	"errors"
 	"log"
	
  "github.com/appwrite/sdk-for-go/v7/client"	
	 globalTypes "rrspace/backend/internal/types"
)

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func WriteError(w http.ResponseWriter, status int, code, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(globalTypes.ErrorResponse{
		Error:   code,
		Message: msg,
	})
}

func WriteAppwriteError(w http.ResponseWriter, err error, fallbackStatus int, code string) {
	status := fallbackStatus
	msg := err.Error()

	var appwriteError *client.AppwriteError
	if errors.As(err, &appwriteError) {
		log.Printf("Appwrite error %d: %s", appwriteError.GetStatusCode(), appwriteError.GetMessage())
		status = appwriteError.GetStatusCode()
		msg = appwriteError.GetMessage()
	} else {
		log.Printf("Error: %v", err)
	}

	WriteError(w, status, code, msg)
}