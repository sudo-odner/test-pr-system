package serverHttp

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/avito-internships/test-backend-1-sudo-odner/internal/config"
)

type ServerHttp struct {
	Server *http.Server
}

func New(cfg *config.ServerHttpConfig, handler http.Handler) *ServerHttp {
	return &ServerHttp{
		Server: &http.Server{
			Addr:        cfg.Addr(),
			Handler:     handler,
			ReadTimeout: cfg.Timeout,
			IdleTimeout: cfg.IdleTimeout,
		},
	}
}

func (sh *ServerHttp) Addr() string {
	return sh.Server.Addr
}

func (sh *ServerHttp) Run() error {
	const op = "app.serverHttp.Run"
	if err := sh.Server.ListenAndServe(); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (sh *ServerHttp) Stop(ctx context.Context) error {
	const op = "app.serverHttp.Stop"
	if err := sh.Server.Shutdown(ctx); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}
