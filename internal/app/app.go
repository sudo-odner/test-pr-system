package app

import (
	"context"
	"fmt"
	"net/http"

	_ "github.com/avito-internships/test-backend-1-sudo-odner/docs"
	serverHttp "github.com/avito-internships/test-backend-1-sudo-odner/internal/app/server_http"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/config"
	authHandler "github.com/avito-internships/test-backend-1-sudo-odner/internal/http/handler/auth"
	bookingHandler "github.com/avito-internships/test-backend-1-sudo-odner/internal/http/handler/booking"
	roomHandler "github.com/avito-internships/test-backend-1-sudo-odner/internal/http/handler/rooms"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/http/middleware"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/repository/postgres"
	authUsecase "github.com/avito-internships/test-backend-1-sudo-odner/internal/usecase/auth"
	bookingUsecase "github.com/avito-internships/test-backend-1-sudo-odner/internal/usecase/booking"
	roomUsecase "github.com/avito-internships/test-backend-1-sudo-odner/internal/usecase/room"
	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger"
	"go.uber.org/zap"
)

type App struct {
	cfg        *config.Config
	log        *zap.Logger
	serverHttp serverHttp.ServerHttp
}

// @title        Room Booking API
// @version      1.0
// @description  Сервис бронирования переговорок

// @securityDefinitions.apikey Bearer
// @in header
// @name Authorization
// @description Сначала "Bearer <token>"

func New(cfg *config.Config, log *zap.Logger) (*App, error) {
	const op = "app.New"

	repo, err := postgres.New(context.Background(), cfg.PostgreConfig.DSN())
	if err != nil {
		log.Debug("failed to init postgres", zap.Error(err))
		return nil, err
	}
	authUC := authUsecase.New(cfg.TokenConfig, log, repo)
	roomUC := roomUsecase.New(log, repo)
	bookingUC := bookingUsecase.New(log, repo)

	logMW := middleware.LoggerMiddleware(log)
	authMW := middleware.AuthMiddleware(cfg.TokenConfig, log)

	authH := authHandler.New(log, authUC)
	roomH := roomHandler.New(log, roomUC)
	bookingH := bookingHandler.New(log, bookingUC)

	router := chi.NewRouter().With(logMW)
	router.Get("/swagger/*", httpSwagger.WrapHandler)

	router.Route("/", func(r chi.Router) {
		r.Get("/_info", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		})

		r.Post("/register", authH.Register())
		r.Post("/login", authH.Login())
		r.Post("/dummyLogin", authH.DummyLogin())
	})

	router.Route("/rooms", func(r chi.Router) {
		r.Use(authMW)
		r.Get("/list", roomH.RoomsList())
		r.Post("/create", roomH.RoomsCreate())
		r.Post("/{roomId}/schedule/create", roomH.RoomsScheduleCreate())
		r.Get("/{roomId}/slots/list", roomH.RoomsSlotsList())
	})

	router.Route("/bookings", func(r chi.Router) {
		r.Use(authMW)
		r.Post("/create", bookingH.BookingsCreate())
		r.Get("/list", bookingH.BookingsList())
		r.Get("/my", bookingH.BookingsMy())
		r.Post("/{bookingId}/cancel", bookingH.BookingsIDCancel())
	})

	return &App{
		cfg:        cfg,
		log:        log,
		serverHttp: *serverHttp.New(&cfg.ServerHttpConfig, router),
	}, nil
}

func (a *App) Router() http.Handler {
	return a.serverHttp.Server.Handler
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
