package api

import (
	"net/http"
	"github.com/go-chi/chi/v5"
	"helios/internal/store"
)

func Router(db *store.DB) http.Handler {
	r := chi.NewRouter()

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	r.Mount("/v1", v1Routes(db))
	return r
}
