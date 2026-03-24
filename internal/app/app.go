package app

import (
	"context"
	"fmt"
	"net/http"

	serverHttp "github.com/avito-internships/test-backend-1-sudo-odner/internal/app/server_http"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/config"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/http/handler/auth"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/http/middleware"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/repository/postgres"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

type App struct {
	cfg        *config.Config
	log        *zap.Logger
	serverHttp serverHttp.ServerHttp
}

func New(cfg *config.Config, log *zap.Logger) (*App, error) {
	const op = "app.New"

	db, err := postgres.New(context.Background(), cfg.PostgreConfig.DSN())
	if err != nil {
		log.Debug("failed to init postgres", zap.Error(err))
		return nil, err
	}
	// TODO: usecase

	logMW := middleware.LoggerMiddleware(log)
	authMW := middleware.AuthMiddleware(cfg.TokenConfig, log)

	// TODO: handler
	authHansler := auth.New(log, auth.AuthUsecase)

	router := chi.NewRouter().With(logMW)
	router.Route("/", func(r chi.Router) {
		r.Get("/_info", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		})
		r.Post("/register")
	})

	return &App{
		cfg:        cfg,
		log:        log,
		serverHttp: *serverHttp.New(&cfg.ServerHttpConfig, handler),
	}, nil
}

func (a *App) Run(ctx context.Context) error {
	const op = "app.Run"
	log := a.log.With(zap.String("op", op))
	log.Info("starting application")
	errChan := make(chan error, 1)

	go func() {
		log.Debug("starting http server", zap.String("addr", a.serverHttp.Addr()))
		if err := a.serverHttp.Run(); err != nil {
			log.Debug("faild start http server", zap.Error(err))
			errChan <- err
		}
	}()

	select {
	case <-ctx.Done():
		return nil
	case err := <-errChan:
		return err
	}
}

func (a *App) Stop(ctx context.Context) error {
	const op = "app.Stop"
	log := a.log.With(zap.String("op", op))
	log.Info("stopping appllication")

	log.Debug("stopping http server", zap.String("addr", a.serverHttp.Addr()))
	if err := a.serverHttp.Stop(ctx); err != nil {
		log.Error("faild stop http server", zap.Error(err))
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
