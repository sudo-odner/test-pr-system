package serverHttp

import (
	"net/http"
	"testing"

	"github.com/avito-internships/test-backend-1-sudo-odner/internal/config"
	"github.com/stretchr/testify/assert"
)

func TestServerHttp(t *testing.T) {
	cfg := &config.ServerHttpConfig{
		Host: "localhost",
		Port: "8080",
	}
	handler := http.NewServeMux()
	srv := New(cfg, handler)

	assert.NotNil(t, srv)
	assert.Equal(t, "localhost:8080", srv.Addr())
}
