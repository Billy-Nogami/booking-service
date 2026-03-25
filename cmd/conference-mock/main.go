package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	defaultAddress = ":8081"
	modeFailAlways = "always_fail"
)

type createConferenceLinkRequest struct {
	SlotID string `json:"slotId"`
	UserID string `json:"userId"`
}

type createConferenceLinkResponse struct {
	URL string `json:"url"`
}

func main() {
	address := getEnv("CONFERENCE_MOCK_ADDRESS", defaultAddress)
	mode := getEnv("CONFERENCE_MOCK_MODE", "")
	delay := getEnvDuration("CONFERENCE_MOCK_DELAY", 0)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /conference-links", func(w http.ResponseWriter, r *http.Request) {
		if delay > 0 {
			time.Sleep(delay)
		}

		if mode == modeFailAlways {
			http.Error(w, "conference service is unavailable", http.StatusServiceUnavailable)
			return
		}

		var request createConferenceLinkRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		if strings.TrimSpace(request.SlotID) == "" || strings.TrimSpace(request.UserID) == "" {
			http.Error(w, "slotId and userId are required", http.StatusBadRequest)
			return
		}

		writeJSON(w, http.StatusOK, createConferenceLinkResponse{
			URL: "https://conference.local/slots/" + request.SlotID + "?user=" + request.UserID,
		})
	})

	server := &http.Server{
		Addr:              address,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("conference mock is starting on %s", address)
	log.Fatal(server.ListenAndServe())
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}

	return parsed
}
