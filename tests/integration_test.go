package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-sudo-odner/internal/app"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/config"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/http/handler/auth"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/http/handler/booking"
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/http/handler/rooms"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	"go.uber.org/zap"
)

func setupApp(t *testing.T) (*app.App, *config.Config) {
	ctx := context.Background()

	pgContainer, err := postgres.RunContainer(ctx,
		testcontainers.WithImage("postgres:15-alpine"),
		postgres.WithDatabase("test_db"),
		postgres.WithUsername("user"),
		postgres.WithPassword("pass"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(15*time.Second)),
	)
	require.NoError(t, err)

	t.Cleanup(func() {
		pgContainer.Terminate(ctx)
	})

	host, _ := pgContainer.Host(ctx)
	port, _ := pgContainer.MappedPort(ctx, "5432")
	connStr, _ := pgContainer.ConnectionString(ctx, "sslmode=disable")

	os.Setenv("CONFIG_PATH", "../config/local.yaml")
	cfg := config.MustLoad()

	cfg.PostgreConfig.Host = host
	cfg.PostgreConfig.Port = port.Port()
	cfg.PostgreConfig.User = "user"
	cfg.PostgreConfig.Password = "pass"
	cfg.PostgreConfig.DBName = "test_db"
	cfg.PostgreConfig.SSLMode = "disable"

	m, err := migrate.New("file://../migrations", connStr)
	require.NoError(t, err)
	err = m.Up()
	require.NoError(t, err)

	logger, _ := zap.NewDevelopment()
	application, err := app.New(cfg, logger)
	require.NoError(t, err)

	return application, cfg
}

func getTokens(t *testing.T, ts *httptest.Server) (adminToken, userToken string) {
	adminLoginReq, _ := json.Marshal(auth.DummyLoginRequest{Role: "admin"})
	resp, err := http.Post(ts.URL+"/dummyLogin", "application/json", bytes.NewReader(adminLoginReq))
	require.NoError(t, err)
	defer resp.Body.Close()
	var adminResp auth.DummyLoginResponse
	json.NewDecoder(resp.Body).Decode(&adminResp)
	adminToken = adminResp.Token

	userLoginReq, _ := json.Marshal(auth.DummyLoginRequest{Role: "user"})
	resp, err = http.Post(ts.URL+"/dummyLogin", "application/json", bytes.NewReader(userLoginReq))
	require.NoError(t, err)
	defer resp.Body.Close()
	var userResp auth.DummyLoginResponse
	json.NewDecoder(resp.Body).Decode(&userResp)
	userToken = userResp.Token

	return adminToken, userToken
}

func TestIntegration_BookingFlow(t *testing.T) {
	application, _ := setupApp(t)
	ts := httptest.NewServer(application.Router())
	defer ts.Close()

	adminToken, userToken := getTokens(t, ts)

	var roomID string
	t.Run("Step 1: Admin creates a room", func(t *testing.T) {
		roomReq, _ := json.Marshal(rooms.CreateRoomRequest{
			Name:        "Conference Room A",
			Description: "Large room",
			Capacity:    10,
		})
		req, _ := http.NewRequest(http.MethodPost, ts.URL+"/rooms/create", bytes.NewReader(roomReq))
		req.Header.Set("Authorization", "Bearer "+adminToken)
		req.Header.Set("Content-Type", "application/json")

		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusCreated, resp.StatusCode)
		var roomResp rooms.CreateRoomResponse
		json.NewDecoder(resp.Body).Decode(&roomResp)
		roomID = roomResp.Room.ID
		assert.NotEmpty(t, roomID)
	})

	t.Run("Step 2: Admin creates a schedule", func(t *testing.T) {
		scheduleReq, _ := json.Marshal(rooms.Schedule{
			DaysOfWeek: []int16{1, 2, 3, 4, 5, 6, 7},
			StartTime:  "09:00",
			EndTime:    "10:00",
		})
		url := fmt.Sprintf("%s/rooms/%s/schedule/create", ts.URL, roomID)
		req, _ := http.NewRequest(http.MethodPost, url, bytes.NewReader(scheduleReq))
		req.Header.Set("Authorization", "Bearer "+adminToken)
		req.Header.Set("Content-Type", "application/json")

		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusCreated, resp.StatusCode)
	})

	var slotID string
	t.Run("Step 3: User views available slots", func(t *testing.T) {
		date := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
		url := fmt.Sprintf("%s/rooms/%s/slots/list?date=%s", ts.URL, roomID, date)
		req, _ := http.NewRequest(http.MethodGet, url, nil)
		req.Header.Set("Authorization", "Bearer "+userToken)

		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		var slotsResp rooms.ListSlotsResponse
		json.NewDecoder(resp.Body).Decode(&slotsResp)
		require.NotEmpty(t, slotsResp.Slots)
		slotID = slotsResp.Slots[0].ID
	})

	var bookingID string
	t.Run("Step 4: User creates a booking", func(t *testing.T) {
		bookingReq, _ := json.Marshal(booking.CreateBookingRequest{
			SlotID: slotID,
		})
		req, _ := http.NewRequest(http.MethodPost, ts.URL+"/bookings/create", bytes.NewReader(bookingReq))
		req.Header.Set("Authorization", "Bearer "+userToken)
		req.Header.Set("Content-Type", "application/json")

		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusCreated, resp.StatusCode)
		var bResp booking.CreateBookingResponse
		json.NewDecoder(resp.Body).Decode(&bResp)
		bookingID = bResp.Booking.ID
		assert.Equal(t, "active", bResp.Booking.Status)
	})

	t.Run("Step 5: User cancels the booking", func(t *testing.T) {
		url := fmt.Sprintf("%s/bookings/%s/cancel", ts.URL, bookingID)
		req, _ := http.NewRequest(http.MethodPost, url, nil)
		req.Header.Set("Authorization", "Bearer "+userToken)

		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		var bResp booking.CancelBookingResponse
		json.NewDecoder(resp.Body).Decode(&bResp)
		assert.Equal(t, "cancelled", bResp.Booking.Status)
	})

	t.Run("Step 6: Verify slot is available again", func(t *testing.T) {
		date := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
		url := fmt.Sprintf("%s/rooms/%s/slots/list?date=%s", ts.URL, roomID, date)
		req, _ := http.NewRequest(http.MethodGet, url, nil)
		req.Header.Set("Authorization", "Bearer "+userToken)

		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		var slotsResp rooms.ListSlotsResponse
		json.NewDecoder(resp.Body).Decode(&slotsResp)

		found := false
		for _, s := range slotsResp.Slots {
			if s.ID == slotID {
				found = true
				break
			}
		}
		assert.True(t, found, "Slot should be available after cancellation")
	})
}

func TestIntegration_BusinessConstraints(t *testing.T) {
	application, _ := setupApp(t)
	ts := httptest.NewServer(application.Router())
	defer ts.Close()

	adminToken, userToken := getTokens(t, ts)

	roomReq, _ := json.Marshal(rooms.CreateRoomRequest{Name: "Constraint Room"})
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/rooms/create", bytes.NewReader(roomReq))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")
	resp, _ := http.DefaultClient.Do(req)
	var roomResp rooms.CreateRoomResponse
	json.NewDecoder(resp.Body).Decode(&roomResp)
	roomID := roomResp.Room.ID

	scheduleReq, _ := json.Marshal(rooms.Schedule{
		DaysOfWeek: []int16{1, 2, 3, 4, 5, 6, 7},
		StartTime:  "09:00",
		EndTime:    "10:00",
	})
	req, _ = http.NewRequest(http.MethodPost, ts.URL+"/rooms/"+roomID+"/schedule/create", bytes.NewReader(scheduleReq))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")
	http.DefaultClient.Do(req)

	date := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	req, _ = http.NewRequest(http.MethodGet, ts.URL+"/rooms/"+roomID+"/slots/list?date="+date, nil)
	req.Header.Set("Authorization", "Bearer "+userToken)
	resp, _ = http.DefaultClient.Do(req)
	var slotsResp rooms.ListSlotsResponse
	json.NewDecoder(resp.Body).Decode(&slotsResp)
	slotID := slotsResp.Slots[0].ID

	t.Run("Constraint: Admin cannot create a booking", func(t *testing.T) {
		bookingReq, _ := json.Marshal(booking.CreateBookingRequest{SlotID: slotID})
		req, _ := http.NewRequest(http.MethodPost, ts.URL+"/bookings/create", bytes.NewReader(bookingReq))
		req.Header.Set("Authorization", "Bearer "+adminToken)
		req.Header.Set("Content-Type", "application/json")

		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	})

	t.Run("Constraint: Cannot book a slot twice", func(t *testing.T) {
		bookingReq, _ := json.Marshal(booking.CreateBookingRequest{SlotID: slotID})

		req, _ := http.NewRequest(http.MethodPost, ts.URL+"/bookings/create", bytes.NewReader(bookingReq))
		req.Header.Set("Authorization", "Bearer "+userToken)
		req.Header.Set("Content-Type", "application/json")
		resp, _ := http.DefaultClient.Do(req)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		req, _ = http.NewRequest(http.MethodPost, ts.URL+"/bookings/create", bytes.NewReader(bookingReq))
		req.Header.Set("Authorization", "Bearer "+userToken)
		req.Header.Set("Content-Type", "application/json")
		resp, _ = http.DefaultClient.Do(req)
		assert.Equal(t, http.StatusConflict, resp.StatusCode)
	})

	t.Run("Constraint: Cancellation is idempotent", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, ts.URL+"/bookings/my", nil)
		req.Header.Set("Authorization", "Bearer "+userToken)
		resp, _ := http.DefaultClient.Do(req)
		var myResp booking.MyBookingsResponse
		json.NewDecoder(resp.Body).Decode(&myResp)
		bookingID := myResp.Bookings[0].ID

		cancelURL := ts.URL + "/bookings/" + bookingID + "/cancel"
		req, _ = http.NewRequest(http.MethodPost, cancelURL, nil)
		req.Header.Set("Authorization", "Bearer "+userToken)
		resp, _ = http.DefaultClient.Do(req)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		req, _ = http.NewRequest(http.MethodPost, cancelURL, nil)
		req.Header.Set("Authorization", "Bearer "+userToken)
		resp, _ = http.DefaultClient.Do(req)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var bResp booking.CancelBookingResponse
		json.NewDecoder(resp.Body).Decode(&bResp)
		assert.Equal(t, "cancelled", bResp.Booking.Status)
	})

	t.Run("Constraint: Info endpoint returns 200", func(t *testing.T) {
		resp, err := http.Get(ts.URL + "/_info")
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})
}
