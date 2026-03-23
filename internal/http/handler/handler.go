package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func NewRoute(
	logMW func(http.Handler) http.Handler,
	authMW func(http.Handler) http.Handler,
	// Init usecase
) http.Handler {

	router := chi.NewRouter().With(logMW)
	router.Route("/", func(r chi.Router) {
		r.Get("/_info", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		})
	})

	return router
}
