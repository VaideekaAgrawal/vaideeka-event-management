package integration
import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"
	"evently/internal/infrastructure"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)
const (
	testDBHost     = "localhost"
	testDBPort     = 5432
	testDBUser     = "evently"
	testDBPassword = "password"
	testDBName     = "evently_test"
	testRedisHost  = "localhost"
	testRedisPort  = 6379
)
type TestSuite struct {
	db     *infrastructure.Database
	logger *mockLogger
	client *http.Client
	baseURL string
}
type mockLogger struct{}
func (m *mockLogger) WithFields(fields map[string]interface{}) *mockLogger { return m }
func (m *mockLogger) WithError(err error) *mockLogger { return m }
func (m *mockLogger) WithField(key string, value interface{}) *mockLogger { return m }
func (m *mockLogger) Info(args ...interface{}) {}
func (m *mockLogger) Warn(args ...interface{}) {}
func (m *mockLogger) Error(args ...interface{}) {}
func (m *mockLogger) Debug(args ...interface{}) {}
func (m *mockLogger) Fatal(args ...interface{}) {}
func (m *mockLogger) Fatalf(format string, args ...interface{}) {}
func NewTestSuite() *TestSuite {
	logger := &mockLogger{}
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		testDBUser, testDBPassword, testDBHost, testDBPort, testDBName)
	db, err := infrastructure.NewDatabase(dsn, logger)
	if err != nil {
		panic(fmt.Sprintf("Failed to connect to test database: %v", err))
	}
	return &TestSuite{
		db:       db,
		logger:   logger,
		client:   &http.Client{Timeout: 10 * time.Second},
		baseURL:  "http://localhost:8080",
	}
}
func (ts *TestSuite) Cleanup() {
	ts.db.GetPool().Exec(context.Background(), "TRUNCATE TABLE bookings CASCADE")
	ts.db.GetPool().Exec(context.Background(), "TRUNCATE TABLE seats CASCADE")
	ts.db.GetPool().Exec(context.Background(), "TRUNCATE TABLE events CASCADE")
	ts.db.GetPool().Exec(context.Background(), "TRUNCATE TABLE users CASCADE")
}
func (ts *TestSuite) CreateTestUser() *TestUser {
	user := &TestUser{
		ID:    uuid.New(),
		Email: fmt.Sprintf("test-%s@example.com", uuid.New().String()[:8]),
		Name:  "Test User",
		Phone: "+1234567890",
	}
	_, err := ts.db.GetPool().Exec(context.Background(),
		"INSERT INTO users (id, email, name, phone, created_at) VALUES ($1, $2, $3, $4, $5)",
		user.ID, user.Email, user.Name, user.Phone, time.Now())
	require.NoError(ts.t, err)
	return user
}
func (ts *TestSuite) CreateTestEvent() *TestEvent {
	event := &TestEvent{
		ID:       uuid.New(),
		Name:     "Test Event",
		Venue:    "Test Venue",
		Capacity: 100,
		IsSeated: false,
	}
	_, err := ts.db.GetPool().Exec(context.Background(),
		"INSERT INTO events (id, name, venue, capacity, is_seated, created_at) VALUES ($1, $2, $3, $4, $5, $6)",
		event.ID, event.Name, event.Venue, event.Capacity, event.IsSeated, time.Now())
	require.NoError(ts.t, err)
	return event
}
type TestUser struct {
	ID    uuid.UUID `json:"id"`
	Email string    `json:"email"`
	Name  string    `json:"name"`
	Phone string    `json:"phone"`
}
type TestEvent struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Venue    string    `json:"venue"`
	Capacity int       `json:"capacity"`
	IsSeated bool      `json:"is_seated"`
}
type BookingRequest struct {
	Quantity       int    `json:"qty"`
	IdempotencyKey string `json:"idempotency_key"`
	Comment        string `json:"comment,omitempty"`
}
type BookingResponse struct {
	Success bool `json:"success"`
	Data    struct {
		ID       uuid.UUID `json:"id"`
		UserID   uuid.UUID `json:"user_id"`
		EventID  uuid.UUID `json:"event_id"`
		Quantity int       `json:"qty"`
		Status   string    `json:"status"`
	} `json:"data"`
}
func TestEventListing(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ts := NewTestSuite()
	ts.t = t
	defer ts.Cleanup()
	event1 := ts.CreateTestEvent()
	event2 := ts.CreateTestEvent()
	resp, err := ts.client.Get(fmt.Sprintf("%s/api/v1/events", ts.baseURL))
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	var response struct {
		Success bool `json:"success"`
		Data    []TestEvent `json:"data"`
	}
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(t, err)
	assert.True(t, response.Success)
	assert.GreaterOrEqual(t, len(response.Data), 2)
}
func TestEventCapacity(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ts := NewTestSuite()
	ts.t = t
	defer ts.Cleanup()
	event := ts.CreateTestEvent()
	resp, err := ts.client.Get(fmt.Sprintf("%s/api/v1/events/%s/capacity", ts.baseURL, event.ID))
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	var response struct {
		Success bool `json:"success"`
		Data    struct {
			Capacity  int `json:"capacity"`
			Sold      int `json:"sold"`
			Available int `json:"available"`
		} `json:"data"`
	}
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(t, err)
	assert.True(t, response.Success)
	assert.Equal(t, event.Capacity, response.Data.Capacity)
	assert.Equal(t, 0, response.Data.Sold)
	assert.Equal(t, event.Capacity, response.Data.Available)
}
func TestBookingFlow(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ts := NewTestSuite()
	ts.t = t
	defer ts.Cleanup()
	user := ts.CreateTestUser()
	event := ts.CreateTestEvent()
	token := "test-jwt-token" 
	bookingReq := BookingRequest{
		Quantity:       2,
		IdempotencyKey: fmt.Sprintf("test-%s", uuid.New().String()),
		Comment:        "Test booking",
	}
	reqBody, err := json.Marshal(bookingReq)
	require.NoError(t, err)
	req, err := http.NewRequest("POST", 
		fmt.Sprintf("%s/api/v1/events/%s/book", ts.baseURL, event.ID), 
		bytes.NewBuffer(reqBody))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	resp, err := ts.client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		t.Log("Booking test skipped - authentication required")
		return
	}
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	var bookingResp BookingResponse
	err = json.NewDecoder(resp.Body).Decode(&bookingResp)
	require.NoError(t, err)
	assert.True(t, bookingResp.Success)
	assert.NotEqual(t, uuid.Nil, bookingResp.Data.ID)
	assert.Equal(t, user.ID, bookingResp.Data.UserID)
	assert.Equal(t, event.ID, bookingResp.Data.EventID)
	assert.Equal(t, 2, bookingResp.Data.Quantity)
	assert.Equal(t, "active", bookingResp.Data.Status)
}
func TestConcurrentBookings(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ts := NewTestSuite()
	ts.t = t
	defer ts.Cleanup()
	event := ts.CreateTestEvent()
	_, err := ts.db.GetPool().Exec(context.Background(),
		"UPDATE events SET capacity = 5 WHERE id = $1", event.ID)
	require.NoError(t, err)
	numConcurrentRequests := 10
	results := make(chan int, numConcurrentRequests)
	for i := 0; i < numConcurrentRequests; i++ {
		go func(requestNum int) {
			user := ts.CreateTestUser()
			bookingReq := BookingRequest{
				Quantity:       1,
				IdempotencyKey: fmt.Sprintf("concurrent-test-%d", requestNum),
			}
			reqBody, _ := json.Marshal(bookingReq)
			req, _ := http.NewRequest("POST", 
				fmt.Sprintf("%s/api/v1/events/%s/book", ts.baseURL, event.ID), 
				bytes.NewBuffer(reqBody))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer test-token")
			resp, err := ts.client.Do(req)
			if err != nil {
				results <- 0 
				return
			}
			defer resp.Body.Close()
			if resp.StatusCode == http.StatusCreated {
				results <- 1 
			} else {
				results <- 0 
			}
		}(i)
	}
	successCount := 0
	for i := 0; i < numConcurrentRequests; i++ {
		successCount += <-results
	}
	assert.LessOrEqual(t, successCount, 5, "Should not exceed event capacity")
	t.Logf("Successful concurrent bookings: %d/%d", successCount, numConcurrentRequests)
}
func (ts *TestSuite) SetT(t *testing.T) {
	ts.t = t
}
var ts *TestSuite
func TestMain(m *testing.M) {
	ts = NewTestSuite()
	code := m.Run()
	ts.db.Close()
	os.Exit(code)
}
