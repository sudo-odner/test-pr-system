package rooms

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/avito-internships/test-backend-1-sudo-odner/internal/domain"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/http/handler"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/http/validation"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type RoomsUsecase interface {
	CreateRoom(ctx context.Context, newRoom domain.CreateRoom) (*domain.Room, error)
	GetAllRooms(ctx context.Context) ([]domain.Room, error)
	CreateScheduleRoom(ctx context.Context, newScheduler domain.CreateSchedule) (*domain.Schedule, error)
	GetActiveRoomSlots(ctx context.Context, roomID uuid.UUID, date time.Time) ([]domain.Slot, error)
}

type RoomsHandler struct {
	log     *zap.Logger
	roomsUC RoomsUsecase
}

func New(log *zap.Logger, roomsUC RoomsUsecase) *RoomsHandler {
	return &RoomsHandler{
		log:     log,
		roomsUC: roomsUC,
	}
}

func (h *RoomsHandler) RoomsList() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ros, err := h.roomsUC.GetAllRooms(r.Context())
		if err != nil {
			h.log.Debug("internal error", zap.Error(err))
			handler.RenderError(w, r, http.StatusInternalServerError, handler.CodeInternalError, "internal server error")
			return
		}

		rooms := make([]Room, 0, len(ros))
		for _, ro := range ros {
			rooms = append(rooms, Room{
				ID:          ro.ID.String(),
				Name:        ro.Name,
				Description: ro.Description,
				Capacity:    ro.Capacity,
				CreatedAt:   ro.CreatedAt.Format("2006-01-02T15:04:05.000Z"),
			})
		}

		render.Status(r, http.StatusOK)
		render.JSON(w, r, RoomsListResp{
			Rooms: rooms,
		})
	}
}

func (h *RoomsHandler) RoomsCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authInfo, ok := domain.AuthFromContext(r.Context())
		if !ok {
			h.log.Debug("can't get auth form context")
			handler.RenderError(w, r, http.StatusUnauthorized, handler.CodeInvalidRequest, "invalid request")
			return
		}
		if authInfo.Role != domain.AdminType {
			h.log.Debug("access denied for this role")
			handler.RenderError(w, r, http.StatusForbidden, handler.CodeInvalidRequest, "invalid request")
			return
		}
		var req RoomsCreateReq

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			h.log.Debug("invalid JSON", zap.Error(err))
			handler.RenderError(w, r, http.StatusBadRequest, handler.CodeInvalidRequest, "invalid request")
			return
		}
		if err := validation.Validate.Struct(&req); err != nil {
			h.log.Debug("validation faild", zap.Error(err))
			handler.RenderError(w, r, http.StatusBadRequest, handler.CodeInvalidRequest, "invalid request")
			return
		}

		room, err := h.roomsUC.CreateRoom(r.Context(), domain.CreateRoom{
			Name:        req.Name,
			Description: req.Description,
			Capacity:    req.Capacity,
		})
		if err != nil {
			h.log.Debug("internal error", zap.Error(err))
			handler.RenderError(w, r, http.StatusInternalServerError, handler.CodeInternalError, "internal server error")
			return
		}

		render.Status(r, http.StatusCreated)
		render.JSON(w, r, RoomsCreateResp{
			Room: Room{
				ID:          room.ID.String(),
				Name:        room.Name,
				Description: room.Description,
				Capacity:    room.Capacity,
				CreatedAt:   room.CreatedAt.Format("2006-01-02T15:04:05.000Z"),
			},
		})
	}
}

func (h *RoomsHandler) RoomsScheduleCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authInfo, ok := domain.AuthFromContext(r.Context())
		if !ok {
			h.log.Debug("can't get auth form context")
			handler.RenderError(w, r, http.StatusUnauthorized, handler.CodeInvalidRequest, "invalid request")
			return
		}
		if authInfo.Role != domain.AdminType {
			h.log.Debug("access denied for this role")
			handler.RenderError(w, r, http.StatusForbidden, handler.CodeInvalidRequest, "invalid request")
			return
		}
		roomIDStr := chi.URLParam(r, "roomId")
		if roomIDStr == "" {
			h.log.Debug("roomID not found")
			handler.RenderError(w, r, http.StatusNotFound, handler.CodeInvalidRequest, "invalid request")
			return
		}
		roomID, err := uuid.Parse(roomIDStr)
		if err != nil {
			h.log.Debug("failed parse uuid", zap.Error(err))
			handler.RenderError(w, r, http.StatusBadRequest, handler.CodeInvalidRequest, "invalid request")
			return
		}

		var req Schedule

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			h.log.Debug("invalid JSON", zap.Error(err))
			handler.RenderError(w, r, http.StatusBadRequest, handler.CodeInvalidRequest, "invalid request")
			return
		}
		if err := validation.Validate.Struct(&req); err != nil {
			h.log.Debug("validation faild", zap.Error(err))
			handler.RenderError(w, r, http.StatusBadRequest, handler.CodeInvalidRequest, "invalid request")
			return
		}

		startTime, err := time.Parse("15:04", req.StartTime)
		if err != nil {
			h.log.Debug("failed parce time", zap.Error(err))
			handler.RenderError(w, r, http.StatusBadRequest, handler.CodeInvalidRequest, "invalid request")
			return
		}

		endTime, err := time.Parse("15:04", req.EndTime)
		if err != nil {
			h.log.Debug("failed parce time", zap.Error(err))
			handler.RenderError(w, r, http.StatusBadRequest, handler.CodeInvalidRequest, "invalid request")
			return
		}

		schedule, err := h.roomsUC.CreateScheduleRoom(r.Context(), domain.CreateSchedule{
			RoomID:     roomID,
			DaysOfWeek: req.DaysOfWeek,
			StartTime:  startTime,
			EndTime:    endTime,
		})
		if err != nil {
			if errors.Is(err, domain.ErrRoomNotFound) {
				h.log.Debug("roomID not found")
				handler.RenderError(w, r, http.StatusNotFound, handler.CodeInvalidRequest, "invalid request")
				return
			}
			if errors.Is(err, domain.ErrScheduleAlreadyExists) {
				h.log.Debug("scheduler already exists", zap.Error(err))
				handler.RenderError(w, r, http.StatusConflict, handler.CodeScheduleExists, "schedule for this room already exists and cannot be changed")
				return
			}
			h.log.Debug("internal error", zap.Error(err))
			handler.RenderError(w, r, http.StatusInternalServerError, handler.CodeInternalError, "internal server error")
			return
		}
		render.Status(r, http.StatusCreated)
		render.JSON(w, r, RoomsScheduleCreateResp{
			Schedule: Schedule{
				ID:         schedule.ID.String(),
				RoomID:     schedule.RoomID.String(),
				DaysOfWeek: schedule.DaysOfWeek,
				StartTime:  schedule.StartTime.Format("15:04"),
				EndTime:    schedule.EndTime.Format("15:04"),
			},
		})
	}
}

func (h *RoomsHandler) RoomsSlotsList() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		queryDateSrt := r.URL.Query().Get("date")
		if queryDateSrt == "" {
			h.log.Debug("query have not date")
			handler.RenderError(w, r, http.StatusBadRequest, handler.CodeInvalidRequest, "invalid request")
			return
		}
		date, err := time.Parse("2006-01-02", queryDateSrt)
		if err != nil {
			h.log.Debug("failed parse date", zap.Error(err))
			handler.RenderError(w, r, http.StatusBadRequest, handler.CodeInvalidRequest, "invalid request")
			return
		}

		roomIDStr := chi.URLParam(r, "roomId")
		if roomIDStr == "" {
			h.log.Debug("roomID not found")
			handler.RenderError(w, r, http.StatusNotFound, handler.CodeInvalidRequest, "invalid request")
			return
		}
		roomID, err := uuid.Parse(roomIDStr)
		if err != nil {
			h.log.Debug("failed parse uuid", zap.Error(err))
			handler.RenderError(w, r, http.StatusBadRequest, handler.CodeInvalidRequest, "invalid request")
			return
		}

		ss, err := h.roomsUC.GetActiveRoomSlots(r.Context(), roomID, date)
		if err != nil {
			if errors.Is(err, domain.ErrRoomNotFound) {
				h.log.Debug("roomID not found")
				handler.RenderError(w, r, http.StatusNotFound, handler.CodeInvalidRequest, "invalid request")
				return
			}
			h.log.Debug("internal error", zap.Error(err))
			handler.RenderError(w, r, http.StatusInternalServerError, handler.CodeInternalError, "internal server error")
			return
		}

		slots := make([]Slot, 0, len(ss))
		for _, s := range ss {
			slots = append(slots, Slot{
				ID:     s.ID.String(),
				RoomID: s.RoomID.String(),
				Start:  s.StartAt.Format("2006-01-02T15:04:05.000Z"),
				End:    s.EndAt.Format("2006-01-02T15:04:05.000Z"),
			})
		}
		render.Status(r, http.StatusOK)
		render.JSON(w, r, RoomsSlotsListResp{
			Slots: slots,
		})
	}
}
