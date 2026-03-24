package booking

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/avito-internships/test-backend-1-sudo-odner/internal/domain"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/http/handler"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/http/validation"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type BookingUsecase interface {
	CreateBooking(ctx context.Context, slotID, userID uuid.UUID, createConferenceLink bool) (*domain.Booking, error)
	GetAllBookings(ctx context.Context, page, pageSize int) ([]domain.Booking, *domain.BookingPagination, error)
	GetActiveUserBooking(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error)
	CancelBooking(ctx context.Context, userID, bookingID uuid.UUID) (*domain.Booking, error)
}

type BookingHandler struct {
	log       *zap.Logger
	bookingUC BookingUsecase
}

func New(log *zap.Logger, bookingUC BookingUsecase) *BookingHandler {
	return &BookingHandler{
		log:       log,
		bookingUC: bookingUC,
	}
}

func (h *BookingHandler) BookingsCreate(ctx context.Context) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authInfo, ok := domain.AuthFromContext(r.Context())
		if !ok {
			h.log.Debug("can't get auth form context")
			handler.RenderError(w, r, http.StatusUnauthorized, handler.CodeInvalidRequest, "invalid request")
			return
		}
		if authInfo.Role != domain.UserType {
			h.log.Debug("access denied for this role")
			handler.RenderError(w, r, http.StatusForbidden, handler.CodeInvalidRequest, "invalid request")
			return
		}

		var req BookingsCreateReq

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
		slotID, err := uuid.Parse(req.SlotID)
		if err != nil {
			h.log.Debug("faild parce uuid", zap.Error(err))
			handler.RenderError(w, r, http.StatusBadRequest, handler.CodeInvalidRequest, "invalid request")
		}

		booking, err := h.bookingUC.CreateBooking(ctx, slotID, authInfo.UserID, req.CreateConferenceLink)
		if err != nil {
			if errors.Is(err, domain.ErrSlotAlreadyBooked) {
				h.log.Debug("slot is already booking")
				handler.RenderError(w, r, http.StatusIMUsed, handler.CodeSlotAlreadyBooked, "slot is already booked")
				return
			}
			if errors.Is(err, domain.ErrSlotNotFound) {
				h.log.Debug("slot not found")
				handler.RenderError(w, r, http.StatusNotFound, handler.CodeInvalidRequest, "invalid request")
				return
			}
			if errors.Is(err, domain.ErrSlotInPast) {
				h.log.Debug("slot in past")
				handler.RenderError(w, r, http.StatusNotFound, handler.CodeInvalidRequest, "invalid request")
			}
			h.log.Debug("internal error", zap.Error(err))
			handler.RenderError(w, r, http.StatusInternalServerError, handler.CodeInternalError, "internal server error")
			return
		}

		render.Status(r, http.StatusCreated)
		render.JSON(w, r, BookingsCreateResp{
			Booking: Booking{
				ID:             booking.ID.String(),
				SlotID:         booking.SlotID.String(),
				UserID:         booking.UserID.String(),
				Status:         string(booking.Status),
				ConferenceLink: booking.ConferenceLink,
				CreatedAt:      booking.CreatedAt.Format("2006-01-02T15:04:05.000Z"),
			},
		})
	}
}

func (h *BookingHandler) BookingsList(ctx context.Context) http.HandlerFunc {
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

		queryPageStr := r.URL.Query().Get("page")
		if queryPageStr == "" {
			queryPageStr = "1"
		}
		page, err := strconv.Atoi(queryPageStr)
		if err != nil {
			h.log.Debug("invalid query param")
			handler.RenderError(w, r, http.StatusBadRequest, handler.CodeInvalidRequest, "invalid request")
			return
		}

		queryPageSizeStr := r.URL.Query().Get("pageSize")
		if queryPageSizeStr == "" {
			queryPageSizeStr = "20"
		}
		pageSize, err := strconv.Atoi(queryPageSizeStr)
		if err != nil {
			h.log.Debug("invalid query param")
			handler.RenderError(w, r, http.StatusBadRequest, handler.CodeInvalidRequest, "invalid request")
			return
		}

		bs, pg, err := h.bookingUC.GetAllBookings(ctx, page, pageSize)
		if err != nil {
			if errors.Is(err, domain.ErrInvalidParameters) {
				h.log.Debug("invalid query param", zap.Error(err))
				handler.RenderError(w, r, http.StatusBadRequest, handler.CodeInvalidRequest, "invalid request")
			}
			h.log.Debug("internal error", zap.Error(err))
			handler.RenderError(w, r, http.StatusInternalServerError, handler.CodeInternalError, "internal server error")
			return
		}

		bookings := make([]Booking, 0, len(bs))
		for _, b := range bs {
			bookings = append(bookings, Booking{
				ID:             b.ID.String(),
				SlotID:         b.SlotID.String(),
				UserID:         b.UserID.String(),
				Status:         string(b.Status),
				ConferenceLink: b.ConferenceLink,
				CreatedAt:      b.CreatedAt.Format("2006-01-02T15:04:05.000Z"),
			})
		}
		render.Status(r, http.StatusOK)
		render.JSON(w, r, BookingsListResp{
			Bookings: bookings,
			Pagination: Pagination{
				Page:     pg.Page,
				PageSize: pg.PageSize,
				Total:    pg.Total,
			},
		})
	}
}

func (h *BookingHandler) BookingsMy(ctx context.Context) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authInfo, ok := domain.AuthFromContext(r.Context())
		if !ok {
			h.log.Debug("can't get auth form context")
			handler.RenderError(w, r, http.StatusUnauthorized, handler.CodeInvalidRequest, "invalid request")
			return
		}
		if authInfo.Role != domain.UserType {
			h.log.Debug("access denied for this role")
			handler.RenderError(w, r, http.StatusForbidden, handler.CodeInvalidRequest, "invalid request")
			return
		}

		bs, err := h.bookingUC.GetActiveUserBooking(ctx, authInfo.UserID)
		if err != nil {
			h.log.Debug("internal error", zap.Error(err))
			handler.RenderError(w, r, http.StatusInternalServerError, handler.CodeInternalError, "internal server error")
			return
		}

		bookings := make([]Booking, 0, len(bs))
		for _, b := range bs {
			bookings = append(bookings, Booking{
				ID:             b.ID.String(),
				SlotID:         b.SlotID.String(),
				UserID:         b.UserID.String(),
				Status:         string(b.Status),
				ConferenceLink: b.ConferenceLink,
				CreatedAt:      b.CreatedAt.Format("2006-01-02T15:04:05.000Z"),
			})
		}
		render.Status(r, http.StatusOK)
		render.JSON(w, r, bookingsMyResp{
			Bookings: bookings,
		})
	}
}

func (h *BookingHandler) BookingsIDCancel(ctx context.Context) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authInfo, ok := domain.AuthFromContext(r.Context())
		if !ok {
			h.log.Debug("can't get auth form context")
			handler.RenderError(w, r, http.StatusUnauthorized, handler.CodeInvalidRequest, "invalid request")
			return
		}
		if authInfo.Role != domain.UserType {
			h.log.Debug("access denied for this role")
			handler.RenderError(w, r, http.StatusForbidden, handler.CodeForbidden, "cannot cancel another user's booking")
			return
		}

		bookingIDStr := chi.URLParam(r, "bookingId")
		if bookingIDStr == "" {
			h.log.Debug("booking not found")
			handler.RenderError(w, r, http.StatusBadRequest, handler.CodeInvalidRequest, "invalid request")
			return
		}
		bookingID, err := uuid.Parse(bookingIDStr)
		if err != nil {
			h.log.Debug("faild parce uuid", zap.Error(err))
			handler.RenderError(w, r, http.StatusBadRequest, handler.CodeInvalidRequest, "invalid request")
		}

		b, err := h.bookingUC.CancelBooking(ctx, authInfo.UserID, bookingID)
		if err != nil {
			if errors.Is(err, domain.ErrBookingNotFound) {
				h.log.Debug("booking not found")
				handler.RenderError(w, r, http.StatusNotFound, handler.CodeInvalidRequest, "invalid request")
				return
			}
			if errors.Is(err, domain.ErrNoAccess) {
				h.log.Debug("access denied for this role")
				handler.RenderError(w, r, http.StatusForbidden, handler.CodeForbidden, "cannot cancel another user's booking")
				return
			}
			h.log.Debug("internal error", zap.Error(err))
			handler.RenderError(w, r, http.StatusInternalServerError, handler.CodeInternalError, "internal server error")
			return
		}

		render.Status(r, http.StatusOK)
		render.JSON(w, r, bookingsIDCancelResp{
			Booking: Booking{
				ID:             b.ID.String(),
				SlotID:         b.SlotID.String(),
				UserID:         b.UserID.String(),
				Status:         string(b.Status),
				ConferenceLink: b.ConferenceLink,
				CreatedAt:      b.CreatedAt.Format("2006-01-02T15:04:05.000Z"),
			},
		})
	}
}
