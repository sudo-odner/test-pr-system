package booking

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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

// BookingsCreate godoc
// @Summary Создать бронь на слот (только user).
// @Description Доступно только роли user. Администратор не может создавать брони (403). `userId` берётся из JWT-токена, а не из тела запроса. Если временной слот находится в прошлом (start < now), возвращается 400 (INVALID_REQUEST).
// @Tags Bookings
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body CreateBookingRequest true "Данные для бронирования"
// @Success 201 {object} CreateBookingResponse
// @Failure 400 {object} handler.ErrorResponse
// @Failure 401 {object} handler.ErrorResponse
// @Failure 403 {object} handler.ErrorResponse
// @Failure 404 {object} handler.ErrorResponse
// @Failure 409 {object} handler.ErrorResponse
// @Failure 500 {object} handler.InternalErrorResponse
// @Router /bookings/create [post]
func (h *BookingHandler) BookingsCreate() http.HandlerFunc {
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

		var req CreateBookingRequest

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
			return
		}

		booking, err := h.bookingUC.CreateBooking(r.Context(), slotID, authInfo.UserID, req.CreateConferenceLink)
		if err != nil {
			if errors.Is(err, domain.ErrSlotAlreadyBooked) {
				h.log.Debug("slot is already booking")
				handler.RenderError(w, r, http.StatusConflict, handler.CodeSlotAlreadyBooked, "slot is already booked")
				return
			}
			if errors.Is(err, domain.ErrSlotNotFound) {
				h.log.Debug("slot not found")
				handler.RenderError(w, r, http.StatusNotFound, handler.CodeInvalidRequest, "invalid request")
				return
			}
			if errors.Is(err, domain.ErrSlotInPast) {
				h.log.Debug("slot in past")
				handler.RenderError(w, r, http.StatusBadRequest, handler.CodeInvalidRequest, "invalid request")
				return
			}
			h.log.Debug("internal error", zap.Error(err))
			handler.RenderError(w, r, http.StatusInternalServerError, handler.CodeInternalError, "internal server error")
			return
		}

		render.Status(r, http.StatusCreated)
		render.JSON(w, r, CreateBookingResponse{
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

// BookingsList godoc
// @Summary Список всех броней с пагинацией (только admin)
// @Description Доступно только роли admin. Поддерживает пагинацию через параметры `page` и `pageSize`. Оба параметра опциональны; значения по умолчанию: `page=1`, `pageSize=20`. Максимальное значение `pageSize` — 100.
// @Tags Bookings
// @Security BearerAuth
// @Produce json
// @Param page query int false "Номер страницы (начиная с 1). По умолчанию 1." default(1)
// @Param pageSize query int false "Количество записей на странице. По умолчанию 20, максимум 100." default(20)
// @Success 200 {object} ListBookingsResponse
// @Failure 400 {object} handler.ErrorResponse
// @Failure 401 {object} handler.ErrorResponse
// @Failure 403 {object} handler.ErrorResponse
// @Failure 500 {object} handler.InternalErrorResponse
// @Router /bookings/list [get]
func (h *BookingHandler) BookingsList() http.HandlerFunc {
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

		bs, pg, err := h.bookingUC.GetAllBookings(r.Context(), page, pageSize)
		if err != nil {
			if errors.Is(err, domain.ErrInvalidParameters) {
				h.log.Debug("invalid query param", zap.Error(err))
				handler.RenderError(w, r, http.StatusBadRequest, handler.CodeInvalidRequest, "invalid request")
				return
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
		render.JSON(w, r, ListBookingsResponse{
			Bookings: bookings,
			Pagination: Pagination{
				Page:     pg.Page,
				PageSize: pg.PageSize,
				Total:    pg.Total,
			},
		})
	}
}

// BookingsMy godoc
// @Summary Список броней текущего пользователя (только user)
// @Description Доступно только роли user. Возвращает брони пользователя, чей `user_id` содержится в JWT-токене. Возвращаются только брони на будущие слоты (start >= now); брони на уже прошедшие слоты в ответ не включаются.
// @Tags Bookings
// @Security BearerAuth
// @Produce json
// @Success 200 {object} MyBookingsResponse
// @Failure 401 {object} handler.ErrorResponse
// @Failure 403 {object} handler.ErrorResponse
// @Failure 500 {object} handler.InternalErrorResponse
// @Router /bookings/my [get]
func (h *BookingHandler) BookingsMy() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authInfo, ok := domain.AuthFromContext(r.Context())
		fmt.Println(authInfo)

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

		bs, err := h.bookingUC.GetActiveUserBooking(r.Context(), authInfo.UserID)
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
		render.JSON(w, r, MyBookingsResponse{
			Bookings: bookings,
		})
	}
}

// BookingsIDCancel godoc
// @Summary Отменить бронь (только своя бронь, только user)
// @Description Доступно только роли user. Пользователь может отменить только свою бронь. Операция **идемпотентна**: повторный вызов на уже отменённой брони не является ошибкой и возвращает 200 с актуальным состоянием брони (status: cancelled). При попытке отменить чужую бронь — 403. При отсутствии брони с указанным ID — 404.
// @Tags Bookings
// @Security BearerAuth
// @Produce json
// @Param bookingId path string true "Идентификатор брони" format(uuid)
// @Success 200 {object} CancelBookingResponse
// @Failure 401 {object} handler.ErrorResponse
// @Failure 403 {object} handler.ErrorResponse
// @Failure 404 {object} handler.ErrorResponse
// @Failure 500 {object} handler.InternalErrorResponse
// @Router /bookings/{bookingId}/cancel [post]
func (h *BookingHandler) BookingsIDCancel() http.HandlerFunc {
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
			return
		}

		b, err := h.bookingUC.CancelBooking(r.Context(), authInfo.UserID, bookingID)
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
		render.JSON(w, r, CancelBookingResponse{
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
