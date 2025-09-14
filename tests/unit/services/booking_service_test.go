package services
import (
	"context"
	"testing"
	"evently/internal/domain"
	"evently/internal/services"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)
type MockUserRepository struct {
	mock.Mock
}
func (m *MockUserRepository) Create(ctx context.Context, user *domain.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}
func (m *MockUserRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*domain.User), args.Error(1)
}
func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	args := m.Called(ctx, email)
	return args.Get(0).(*domain.User), args.Error(1)
}
func (m *MockUserRepository) Update(ctx context.Context, user *domain.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}
func (m *MockUserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}
func (m *MockUserRepository) List(ctx context.Context, req domain.PaginationRequest) (*domain.PaginatedResponse[domain.User], error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*domain.PaginatedResponse[domain.User]), args.Error(1)
}
type MockEventRepository struct {
	mock.Mock
}
func (m *MockEventRepository) Create(ctx context.Context, event *domain.Event) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}
func (m *MockEventRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Event, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*domain.Event), args.Error(1)
}
func (m *MockEventRepository) Update(ctx context.Context, event *domain.Event) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}
func (m *MockEventRepository) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}
func (m *MockEventRepository) List(ctx context.Context, req domain.EventListRequest) (*domain.PaginatedResponse[domain.Event], error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*domain.PaginatedResponse[domain.Event]), args.Error(1)
}
func (m *MockEventRepository) GetByOrganizer(ctx context.Context, organizerID uuid.UUID, req domain.PaginationRequest) (*domain.PaginatedResponse[domain.Event], error) {
	args := m.Called(ctx, organizerID, req)
	return args.Get(0).(*domain.PaginatedResponse[domain.Event]), args.Error(1)
}
func (m *MockEventRepository) IncrementTicketsSold(ctx context.Context, eventID uuid.UUID, quantity int) (int, int, error) {
	args := m.Called(ctx, eventID, quantity)
	return args.Int(0), args.Int(1), args.Error(2)
}
func (m *MockEventRepository) DecrementTicketsSold(ctx context.Context, eventID uuid.UUID, quantity int) error {
	args := m.Called(ctx, eventID, quantity)
	return args.Error(0)
}
type MockBookingRepository struct {
	mock.Mock
}
func (m *MockBookingRepository) Create(ctx context.Context, booking *domain.Booking) error {
	args := m.Called(ctx, booking)
	return args.Error(0)
}
func (m *MockBookingRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Booking, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*domain.Booking), args.Error(1)
}
func (m *MockBookingRepository) GetByUserID(ctx context.Context, userID uuid.UUID, req domain.PaginationRequest) (*domain.PaginatedResponse[domain.Booking], error) {
	args := m.Called(ctx, userID, req)
	return args.Get(0).(*domain.PaginatedResponse[domain.Booking]), args.Error(1)
}
func (m *MockBookingRepository) GetByEventID(ctx context.Context, eventID uuid.UUID, req domain.PaginationRequest) (*domain.PaginatedResponse[domain.Booking], error) {
	args := m.Called(ctx, eventID, req)
	return args.Get(0).(*domain.PaginatedResponse[domain.Booking]), args.Error(1)
}
func (m *MockBookingRepository) GetByEventAndUser(ctx context.Context, eventID, userID uuid.UUID) (*domain.Booking, error) {
	args := m.Called(ctx, eventID, userID)
	return args.Get(0).(*domain.Booking), args.Error(1)
}
func (m *MockBookingRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.BookingStatus) error {
	args := m.Called(ctx, id, status)
	return args.Error(0)
}
func (m *MockBookingRepository) GetByIdempotencyKey(ctx context.Context, key string) (*domain.Booking, error) {
	args := m.Called(ctx, key)
	return args.Get(0).(*domain.Booking), args.Error(1)
}
func (m *MockBookingRepository) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}
func (m *MockBookingRepository) CreateWithTransaction(ctx context.Context, booking *domain.Booking, seatBookings []domain.SeatBooking) error {
	args := m.Called(ctx, booking, seatBookings)
	return args.Error(0)
}
func (m *MockBookingRepository) UpdateStatusWithTransaction(ctx context.Context, id uuid.UUID, status domain.BookingStatus, seatBookings []domain.SeatBooking) error {
	args := m.Called(ctx, id, status, seatBookings)
	return args.Error(0)
}
type MockSeatRepository struct{ mock.Mock }
type MockSeatBookingRepository struct{ mock.Mock }
type MockWaitlistRepository struct{ mock.Mock }
type MockBookingAuditRepository struct{ mock.Mock }
type MockDatabase struct{ mock.Mock }
func TestBookingService_CreateBooking(t *testing.T) {
	tests := []struct {
		name           string
		request        domain.BookingRequest
		userID         uuid.UUID
		eventID        uuid.UUID
		setupMocks     func(*MockUserRepository, *MockEventRepository, *MockBookingRepository, *MockSeatRepository, *MockSeatBookingRepository, *MockWaitlistRepository, *MockBookingAuditRepository, *MockDatabase)
		expectedError  string
		expectedResult bool
	}{
		{
			name: "successful booking creation",
			request: domain.BookingRequest{
				Quantity:       2,
				IdempotencyKey: "test-key-123",
			},
			userID:  uuid.New(),
			eventID: uuid.New(),
			setupMocks: func(userRepo *MockUserRepository, eventRepo *MockEventRepository, bookingRepo *MockBookingRepository, seatRepo *MockSeatRepository, seatBookingRepo *MockSeatBookingRepository, waitlistRepo *MockWaitlistRepository, auditRepo *MockBookingAuditRepository, db *MockDatabase) {
				event := &domain.Event{
					ID:          uuid.New(),
					Name:        "Test Event",
					Capacity:    100,
					TicketsSold: 50,
					IsSeated:    false,
					Metadata:    map[string]any{"price_cents": 1000},
				}
				eventRepo.On("GetByID", mock.Anything, mock.Anything).Return(event, nil)
				bookingRepo.On("GetByIdempotencyKey", mock.Anything, "test-key-123").Return(nil, domain.ErrNotFound)
				eventRepo.On("IncrementTicketsSold", mock.Anything, mock.Anything, 2).Return(52, 100, nil)
				bookingRepo.On("CreateWithTransaction", mock.Anything, mock.Anything, mock.Anything).Return(nil)
				auditRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
			},
			expectedError:  "",
			expectedResult: true,
		},
		{
			name: "event sold out",
			request: domain.BookingRequest{
				Quantity:       5,
				IdempotencyKey: "test-key-456",
			},
			userID:  uuid.New(),
			eventID: uuid.New(),
			setupMocks: func(userRepo *MockUserRepository, eventRepo *MockEventRepository, bookingRepo *MockBookingRepository, seatRepo *MockSeatRepository, seatBookingRepo *MockSeatBookingRepository, waitlistRepo *MockWaitlistRepository, auditRepo *MockBookingAuditRepository, db *MockDatabase) {
				event := &domain.Event{
					ID:          uuid.New(),
					Name:        "Test Event",
					Capacity:    100,
					TicketsSold: 100,
					IsSeated:    false,
					Metadata:    map[string]any{"price_cents": 1000},
				}
				eventRepo.On("GetByID", mock.Anything, mock.Anything).Return(event, nil)
				bookingRepo.On("GetByIdempotencyKey", mock.Anything, "test-key-456").Return(nil, domain.ErrNotFound)
				eventRepo.On("IncrementTicketsSold", mock.Anything, mock.Anything, 5).Return(0, 0, domain.ErrEventSoldOut)
			},
			expectedError:  "event sold out",
			expectedResult: false,
		},
		{
			name: "duplicate booking with idempotency key",
			request: domain.BookingRequest{
				Quantity:       1,
				IdempotencyKey: "duplicate-key",
			},
			userID:  uuid.New(),
			eventID: uuid.New(),
			setupMocks: func(userRepo *MockUserRepository, eventRepo *MockEventRepository, bookingRepo *MockBookingRepository, seatRepo *MockSeatRepository, seatBookingRepo *MockSeatBookingRepository, waitlistRepo *MockWaitlistRepository, auditRepo *MockBookingAuditRepository, db *MockDatabase) {
				existingBooking := &domain.Booking{
					ID:              uuid.New(),
					UserID:          uuid.New(),
					EventID:         uuid.New(),
					Quantity:        1,
					Status:          domain.BookingStatusActive,
					IdempotencyKey:  &[]string{"duplicate-key"}[0],
				}
				bookingRepo.On("GetByIdempotencyKey", mock.Anything, "duplicate-key").Return(existingBooking, nil)
			},
			expectedError:  "",
			expectedResult: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userRepo := &MockUserRepository{}
			eventRepo := &MockEventRepository{}
			bookingRepo := &MockBookingRepository{}
			seatRepo := &MockSeatRepository{}
			seatBookingRepo := &MockSeatBookingRepository{}
			waitlistRepo := &MockWaitlistRepository{}
			auditRepo := &MockBookingAuditRepository{}
			db := &MockDatabase{}
			tt.setupMocks(userRepo, eventRepo, bookingRepo, seatRepo, seatBookingRepo, waitlistRepo, auditRepo, db)
			logger := &mockLogger{}
			service := services.NewBookingService(userRepo, eventRepo, seatRepo, bookingRepo, seatBookingRepo, waitlistRepo, auditRepo, db, logger)
			ctx := context.Background()
			booking, err := service.CreateBooking(ctx, tt.request, tt.userID, tt.eventID)
			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, booking)
			} else {
				assert.NoError(t, err)
				if tt.expectedResult {
					assert.NotNil(t, booking)
				}
			}
			userRepo.AssertExpectations(t)
			eventRepo.AssertExpectations(t)
			bookingRepo.AssertExpectations(t)
		})
	}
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
