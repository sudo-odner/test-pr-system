package serverHttp

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/avito-internships/test-backend-1-sudo-odner/internal/config"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
)

func TestServerHttp_Create(t *testing.T) {
	cfg := &config.ServerHttpConfig{
		Host: "localhost",
		Port: "8080",
	}
	handler := http.NewServeMux()
	srv := New(cfg, handler)

	assert.NotNil(t, srv)
	assert.Equal(t, "localhost:8080", srv.Addr())
}

func TestServer_HttpInfoRoute(t *testing.T) {
	router := chi.NewRouter()
	router.Route("/", func(r chi.Router) {
		r.Get("/_info", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		})
	})

	req := httptest.NewRequest("GET", "/_info", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}
