package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"helios/internal/store"
)

type enqueueRequest struct {
	TenantID string          `json:"tenant_id"`
	Queue    string          `json:"queue"`
	Type     string          `json:"type"`
	Payload  json.RawMessage `json:"payload"`
	NotBefore *time.Time     `json:"not_before,omitempty"`
	IdempotencyKey string    `json:"idempotency_key,omitempty"`
}

func v1Routes(db *store.DB) chi.Router {
	r := chi.NewRouter()

	r.Post("/jobs", func(w http.ResponseWriter, r *http.Request) {
		var req enqueueRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		// TODO: call db.Enqueue(...)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte(`{"status":"enqueued"}`))
	})

	r.Post("/worker/register", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("registered"))
	})

	r.Post("/worker/lease", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"jobs":[]}`)) // placeholder
	})

	r.Post("/worker/ack", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ack"))
	})

	return r
}
