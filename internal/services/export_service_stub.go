package services

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"
	"evently/internal/domain"
	"evently/internal/infrastructure"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type ExportService struct {
	exportJobRepo domain.ExportJobRepository
	eventRepo     domain.EventRepository
	userRepo      domain.UserRepository
	bookingRepo   domain.BookingRepository
	analyticsService *AnalyticsService
	db            *infrastructure.Database
	logger        *logrus.Logger
	exportPath    string
}

func NewExportService(
	exportJobRepo domain.ExportJobRepository,
	eventRepo domain.EventRepository,
	userRepo domain.UserRepository,
	bookingRepo domain.BookingRepository,
	analyticsService *AnalyticsService,
	db *infrastructure.Database,
	logger *logrus.Logger,
	exportPath string,
) *ExportService {
	return &ExportService{
		exportJobRepo:    exportJobRepo,
		eventRepo:        eventRepo,
		userRepo:         userRepo,
		bookingRepo:      bookingRepo,
		analyticsService: analyticsService,
		db:               db,
		logger:           logger,
		exportPath:       exportPath,
	}
}

func (s *ExportService) CreateExportJob(ctx context.Context, req domain.ExportRequest, userID uuid.UUID) (*domain.ExportResponse, error) {
	exportJob := &domain.ExportJob{
		ID:        uuid.New(),
		UserID:    userID,
		DataType:  req.DataType,
		Format:    req.Format,
		Status:    "pending",
		Filters:   req.Filters,
		ExpiresAt: time.Now().Add(24 * time.Hour),
		CreatedAt: time.Now(),
	}

	// Create export job in database
	if err := s.exportJobRepo.Create(ctx, exportJob); err != nil {
		return nil, fmt.Errorf("failed to create export job: %w", err)
	}

	// Start async processing
	go s.processExportJob(context.Background(), exportJob)

	s.logger.WithFields(logrus.Fields{
		"export_id": exportJob.ID,
		"user_id":   userID,
		"data_type": req.DataType,
		"format":    req.Format,
	}).Info("Export job created successfully")

	return &domain.ExportResponse{
		ExportID:  exportJob.ID.String(),
		Status:    exportJob.Status,
		ExpiresAt: exportJob.ExpiresAt,
	}, nil
}

func (s *ExportService) GetExportJob(ctx context.Context, exportID uuid.UUID, userID uuid.UUID) (*domain.ExportResponse, error) {
	exportJob, err := s.exportJobRepo.GetByID(ctx, exportID)
	if err != nil {
		return nil, fmt.Errorf("failed to get export job: %w", err)
	}

	// Check if user owns this export job
	if exportJob.UserID != userID {
		return nil, domain.ErrForbidden
	}

	return &domain.ExportResponse{
		ExportID:    exportJob.ID.String(),
		Status:      exportJob.Status,
		DownloadURL: exportJob.DownloadURL,
		ExpiresAt:   exportJob.ExpiresAt,
		FileSize:    exportJob.FileSize,
	}, nil
}

func (s *ExportService) ListExportJobs(ctx context.Context, userID uuid.UUID, pagination domain.PaginationRequest) (*domain.PaginatedResponse[domain.ExportResponse], error) {
	exportJobs, total, err := s.exportJobRepo.ListByUserID(ctx, userID, pagination)
	if err != nil {
		return nil, fmt.Errorf("failed to list export jobs: %w", err)
	}

	var responses []domain.ExportResponse
	for _, job := range exportJobs {
		responses = append(responses, domain.ExportResponse{
			ExportID:    job.ID.String(),
			Status:      job.Status,
			DownloadURL: job.DownloadURL,
			ExpiresAt:   job.ExpiresAt,
			FileSize:    job.FileSize,
		})
	}

	totalPages := infrastructure.GetTotalPages(total, pagination.PageSize)

	return &domain.PaginatedResponse[domain.ExportResponse]{
		Data:       responses,
		Page:       pagination.Page,
		PageSize:   pagination.PageSize,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func (s *ExportService) GetExportFile(ctx context.Context, exportID uuid.UUID, userID uuid.UUID) (string, error) {
	exportJob, err := s.exportJobRepo.GetByID(ctx, exportID)
	if err != nil {
		return "", fmt.Errorf("failed to get export job: %w", err)
	}

	// Check if user owns this export job
	if exportJob.UserID != userID {
		return "", domain.ErrForbidden
	}

	// Check if job is completed
	if exportJob.Status != "completed" {
		return "", fmt.Errorf("export job is not completed yet, status: %s", exportJob.Status)
	}

	// Check if file exists
	if exportJob.FilePath == "" {
		return "", fmt.Errorf("export file path not found")
	}

	return exportJob.FilePath, nil
}

func (s *ExportService) processExportJob(ctx context.Context, exportJob *domain.ExportJob) {
	// Update status to processing
	exportJob.Status = "processing"
	s.exportJobRepo.Update(ctx, exportJob)

	// Create export directory if it doesn't exist
	if err := os.MkdirAll(s.exportPath, 0755); err != nil {
		s.logger.WithError(err).Error("Failed to create export directory")
		exportJob.Status = "failed"
		s.exportJobRepo.Update(ctx, exportJob)
		return
	}

	// Generate filename
	filename := fmt.Sprintf("%s_%s_%s.%s", 
		exportJob.DataType, 
		exportJob.ID.String()[:8], 
		time.Now().Format("20060102_150405"),
		exportJob.Format)
	
	filePath := filepath.Join(s.exportPath, filename)

	// Process export based on data type and format
	var err error
	switch exportJob.DataType {
	case "events":
		err = s.exportEvents(ctx, exportJob, filePath)
	case "users":
		err = s.exportUsers(ctx, exportJob, filePath)
	case "bookings":
		err = s.exportBookings(ctx, exportJob, filePath)
	case "analytics":
		err = s.exportAnalytics(ctx, exportJob, filePath)
	default:
		err = fmt.Errorf("unsupported data type: %s", exportJob.DataType)
	}

	if err != nil {
		s.logger.WithError(err).WithField("export_id", exportJob.ID).Error("Export job failed")
		exportJob.Status = "failed"
		s.exportJobRepo.Update(ctx, exportJob)
		return
	}

	// Get file size
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		s.logger.WithError(err).Warn("Failed to get file size")
		exportJob.FileSize = 0
	} else {
		exportJob.FileSize = fileInfo.Size()
	}

	// Update export job with completion details
	exportJob.Status = "completed"
	exportJob.FilePath = filePath
	exportJob.DownloadURL = fmt.Sprintf("/api/v1/admin/exports/%s/download", exportJob.ID.String())
	completedAt := time.Now()
	exportJob.CompletedAt = &completedAt
	s.exportJobRepo.Update(ctx, exportJob)

	s.logger.WithFields(logrus.Fields{
		"export_id":    exportJob.ID,
		"data_type":    exportJob.DataType,
		"format":       exportJob.Format,
		"file_path":    filePath,
		"file_size":    exportJob.FileSize,
	}).Info("Export job completed successfully")
}

func (s *ExportService) exportEvents(ctx context.Context, exportJob *domain.ExportJob, filePath string) error {
	// Get events data
	events, err := s.getEventsData(ctx, exportJob.Filters)
	if err != nil {
		return fmt.Errorf("failed to get events data: %w", err)
	}

	switch exportJob.Format {
	case "csv":
		return s.writeEventsCSV(events, filePath)
	case "json":
		return s.writeJSON(events, filePath)
	default:
		return fmt.Errorf("unsupported format: %s", exportJob.Format)
	}
}

func (s *ExportService) exportUsers(ctx context.Context, exportJob *domain.ExportJob, filePath string) error {
	// Get users data
	users, err := s.getUsersData(ctx, exportJob.Filters)
	if err != nil {
		return fmt.Errorf("failed to get users data: %w", err)
	}

	switch exportJob.Format {
	case "csv":
		return s.writeUsersCSV(users, filePath)
	case "json":
		return s.writeJSON(users, filePath)
	default:
		return fmt.Errorf("unsupported format: %s", exportJob.Format)
	}
}

func (s *ExportService) exportBookings(ctx context.Context, exportJob *domain.ExportJob, filePath string) error {
	// Get bookings data
	bookings, err := s.getBookingsData(ctx, exportJob.Filters)
	if err != nil {
		return fmt.Errorf("failed to get bookings data: %w", err)
	}

	switch exportJob.Format {
	case "csv":
		return s.writeBookingsCSV(bookings, filePath)
	case "json":
		return s.writeJSON(bookings, filePath)
	default:
		return fmt.Errorf("unsupported format: %s", exportJob.Format)
	}
}

func (s *ExportService) exportAnalytics(ctx context.Context, exportJob *domain.ExportJob, filePath string) error {
	// Get analytics data
	analytics, err := s.getAnalyticsData(ctx, exportJob.Filters)
	if err != nil {
		return fmt.Errorf("failed to get analytics data: %w", err)
	}

	switch exportJob.Format {
	case "csv":
		return s.writeAnalyticsCSV(analytics, filePath)
	case "json":
		return s.writeJSON(analytics, filePath)
	default:
		return fmt.Errorf("unsupported format: %s", exportJob.Format)
	}
}

// Data retrieval methods
func (s *ExportService) getEventsData(ctx context.Context, filters map[string]any) ([]domain.Event, error) {
	query := `SELECT id, organizer_id, name, venue, address, start_time, end_time, capacity, tickets_sold, is_seated, metadata, created_at FROM events`
	args := []interface{}{}

	// Apply filters if provided
	if startDate, ok := filters["start_date"].(string); ok && startDate != "" {
		query += " WHERE start_time >= $" + strconv.Itoa(len(args)+1)
		args = append(args, startDate)
	}

	rows, err := s.db.GetPool().Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []domain.Event
	for rows.Next() {
		var event domain.Event
		var organizerID infrastructure.NullableUUID
		err := rows.Scan(
			&event.ID, &organizerID, &event.Name, &event.Venue, &event.Address,
			&event.StartTime, &event.EndTime, &event.Capacity, &event.TicketsSold,
			&event.IsSeated, &event.Metadata, &event.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		if organizerID.Valid {
			if parsedUUID, err := uuid.Parse(organizerID.UUID); err == nil {
				event.OrganizerID = &parsedUUID
			}
		}
		events = append(events, event)
	}

	return events, nil
}

func (s *ExportService) getUsersData(ctx context.Context, filters map[string]any) ([]domain.User, error) {
	query := `SELECT id, email, name, phone, role, status, metadata, created_at FROM users`
	rows, err := s.db.GetPool().Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		var user domain.User
		err := rows.Scan(
			&user.ID, &user.Email, &user.Name, &user.Phone,
			&user.Role, &user.Status, &user.Metadata, &user.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

func (s *ExportService) getBookingsData(ctx context.Context, filters map[string]any) ([]domain.Booking, error) {
	query := `SELECT id, user_id, event_id, qty, status, price_cents, currency, idempotency_key, comment, created_at FROM bookings`
	rows, err := s.db.GetPool().Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []domain.Booking
	for rows.Next() {
		var booking domain.Booking
		var idempotencyKey infrastructure.NullableString
		err := rows.Scan(
			&booking.ID, &booking.UserID, &booking.EventID, &booking.Quantity,
			&booking.Status, &booking.PriceCents, &booking.Currency,
			&idempotencyKey, &booking.Comment, &booking.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		if idempotencyKey.Valid {
			booking.IdempotencyKey = &idempotencyKey.String
		}
		bookings = append(bookings, booking)
	}

	return bookings, nil
}

func (s *ExportService) getAnalyticsData(ctx context.Context, filters map[string]any) (map[string]interface{}, error) {
	// Get basic analytics for the current month
	now := time.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())

	analytics, err := s.analyticsService.GetAnalytics(ctx, monthStart, now)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"period":               fmt.Sprintf("%s to %s", monthStart.Format("2006-01-02"), now.Format("2006-01-02")),
		"total_bookings":       analytics.TotalBookings,
		"total_revenue_cents":  analytics.TotalRevenue,
		"average_booking_value_cents": analytics.AverageBookingValue,
		"capacity_utilization": analytics.CapacityUtilization,
		"most_popular_events_count": len(analytics.MostPopularEvents),
	}, nil
}

// File writing methods
func (s *ExportService) writeEventsCSV(events []domain.Event, filePath string) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{"ID", "Organizer ID", "Name", "Venue", "Address", "Start Time", "End Time", "Capacity", "Tickets Sold", "Is Seated", "Created At"}
	if err := writer.Write(header); err != nil {
		return err
	}

	// Write data
	for _, event := range events {
		record := []string{
			event.ID.String(),
			func() string {
				if event.OrganizerID != nil {
					return event.OrganizerID.String()
				}
				return ""
			}(),
			event.Name,
			event.Venue,
			event.Address,
			func() string {
				if event.StartTime != nil {
					return event.StartTime.Format(time.RFC3339)
				}
				return ""
			}(),
			func() string {
				if event.EndTime != nil {
					return event.EndTime.Format(time.RFC3339)
				}
				return ""
			}(),
			strconv.Itoa(event.Capacity),
			strconv.Itoa(event.TicketsSold),
			strconv.FormatBool(event.IsSeated),
			event.CreatedAt.Format(time.RFC3339),
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}

	return nil
}

func (s *ExportService) writeUsersCSV(users []domain.User, filePath string) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{"ID", "Email", "Name", "Phone", "Role", "Status", "Created At"}
	if err := writer.Write(header); err != nil {
		return err
	}

	// Write data
	for _, user := range users {
		record := []string{
			user.ID.String(),
			user.Email,
			user.Name,
			user.Phone,
			string(user.Role),
			string(user.Status),
			user.CreatedAt.Format(time.RFC3339),
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}

	return nil
}

func (s *ExportService) writeBookingsCSV(bookings []domain.Booking, filePath string) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{"ID", "User ID", "Event ID", "Quantity", "Status", "Price Cents", "Currency", "Idempotency Key", "Comment", "Created At"}
	if err := writer.Write(header); err != nil {
		return err
	}

	// Write data
	for _, booking := range bookings {
		record := []string{
			booking.ID.String(),
			booking.UserID.String(),
			booking.EventID.String(),
			strconv.Itoa(booking.Quantity),
			string(booking.Status),
			strconv.Itoa(booking.PriceCents),
			booking.Currency,
			func() string {
				if booking.IdempotencyKey != nil {
					return *booking.IdempotencyKey
				}
				return ""
			}(),
			booking.Comment,
			booking.CreatedAt.Format(time.RFC3339),
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}

	return nil
}

func (s *ExportService) writeAnalyticsCSV(analytics map[string]interface{}, filePath string) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{"Metric", "Value"}
	if err := writer.Write(header); err != nil {
		return err
	}

	// Write data
	for key, value := range analytics {
		record := []string{key, fmt.Sprintf("%v", value)}
		if err := writer.Write(record); err != nil {
			return err
		}
	}

	return nil
}

func (s *ExportService) writeJSON(data interface{}, filePath string) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}
