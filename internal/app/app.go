package app

import (
	"context"
	"fmt"
	"net/http"

	serverHttp "github.com/avito-internships/test-backend-1-sudo-odner/internal/app/server_http"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/config"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

type App struct {
	cfg        *config.Config
	log        *zap.Logger
	serverHttp serverHttp.ServerHttp
}

func New(cfg *config.Config, log *zap.Logger) (*App, error) {
	// TODO: DB
	// TODO: usecase
	// TODO: middleware
	// TODO: router
	router := chi.NewRouter()
	router.Route("/", func(r chi.Router) {
		r.Get("/_info", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		})
	})

	return &App{
		cfg:        cfg,
		log:        log,
		serverHttp: *serverHttp.New(&cfg.ServerHttpConfig, router),
	}, nil
}

func (a *App) Run() error {
	const op = "app.Run"
	log := a.log.With(zap.String("op", op))
	log.Info("starting application")

	if err := a.serverHttp.Run(); err != nil {
		log.Error("faild start http server", zap.Error(err))
		return fmt.Errorf("%s: %w", op, err)
	}
	log.Debug("started http server", zap.String("addr", a.serverHttp.Addr()))

	log.Info("applicaiton started")
	return nil
}

func (a *App) Stop(ctx context.Context) error {
	const op = "app.Stop"
	log := a.log.With(zap.String("op", op))
	log.Info("stopping appllication")

	if err := a.serverHttp.Stop(ctx); err != nil {
		log.Error("faild stop http server", zap.Error(err))
		return fmt.Errorf("%s: %w", op, err)
	}
	log.Debug("stopped http server")

	log.Info("application stopped")
	return nil
}
