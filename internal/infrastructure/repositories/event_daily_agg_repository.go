package repositories
import (
	"context"
	"database/sql"
	"fmt"
	"time"
	"evently/internal/domain"
	"evently/internal/infrastructure"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/sirupsen/logrus"
)
type eventDailyAggRepository struct {
	db     *infrastructure.Database
	logger *logrus.Logger
}
func NewEventDailyAggRepository(db *infrastructure.Database, logger *logrus.Logger) domain.EventDailyAggRepository {
	return &eventDailyAggRepository{
		db:     db,
		logger: logger,
	}
}
const (
	createEventDailyAggQuery = `
		INSERT INTO event_daily_agg (event_id, day, total_bookings, total_cancellations, net_tickets, revenue_cents)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (event_id, day) DO NOTHING`
	updateEventDailyAggQuery = `
		INSERT INTO event_daily_agg (event_id, day, total_bookings, total_cancellations, net_tickets, revenue_cents)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (event_id, day) 
		DO UPDATE SET 
			total_bookings = event_daily_agg.total_bookings + EXCLUDED.total_bookings,
			total_cancellations = event_daily_agg.total_cancellations + EXCLUDED.total_cancellations,
			net_tickets = event_daily_agg.net_tickets + EXCLUDED.net_tickets,
			revenue_cents = event_daily_agg.revenue_cents + EXCLUDED.revenue_cents`
	getEventDailyAggByEventAndDayQuery = `
		SELECT event_id, day, total_bookings, total_cancellations, net_tickets, revenue_cents
		FROM event_daily_agg
		WHERE event_id = $1 AND day = $2`
	getEventDailyAggByEventRangeQuery = `
		SELECT event_id, day, total_bookings, total_cancellations, net_tickets, revenue_cents
		FROM event_daily_agg
		WHERE event_id = $1 AND day >= $2 AND day <= $3
		ORDER BY day ASC`
	getAnalyticsQuery = `
		SELECT 
			SUM(total_bookings) as total_bookings,
			SUM(revenue_cents) as total_revenue,
			AVG(revenue_cents::float / NULLIF(total_bookings, 0)) as avg_booking_value,
			SUM(net_tickets) as net_tickets,
			SUM(CAST(net_tickets AS FLOAT) / NULLIF(SUM(net_tickets) OVER(), 0) * 100) as capacity_utilization
		FROM event_daily_agg
		WHERE day >= $1 AND day <= $2`
	getMostPopularEventsQuery = `
		SELECT DISTINCT ON (eda.event_id) 
			e.id, e.organizer_id, e.name, e.venue, e.address, e.start_time, e.end_time, 
			e.capacity, e.tickets_sold, e.is_seated, e.metadata, e.created_at
		FROM event_daily_agg eda
		JOIN events e ON eda.event_id = e.id
		WHERE eda.day >= $1 AND eda.day <= $2
		ORDER BY eda.event_id, eda.total_bookings DESC
		LIMIT 10`
)
func (r *eventDailyAggRepository) Create(ctx context.Context, agg *domain.EventDailyAgg) error {
	_, err := r.db.GetPool().Exec(ctx, createEventDailyAggQuery,
		agg.EventID, agg.Day, agg.TotalBookings, agg.TotalCancellations, agg.NetTickets, agg.RevenueCents)
	if err != nil {
		return fmt.Errorf("failed to create event daily aggregation: %w", err)
	}
	r.logger.WithFields(logrus.Fields{
		"event_id":            agg.EventID,
		"day":                 agg.Day,
		"total_bookings":      agg.TotalBookings,
		"total_cancellations": agg.TotalCancellations,
		"net_tickets":         agg.NetTickets,
		"revenue_cents":       agg.RevenueCents,
	}).Info("Event daily aggregation created successfully")
	return nil
}
func (r *eventDailyAggRepository) Update(ctx context.Context, agg *domain.EventDailyAgg) error {
	_, err := r.db.GetPool().Exec(ctx, updateEventDailyAggQuery,
		agg.EventID, agg.Day, agg.TotalBookings, agg.TotalCancellations, agg.NetTickets, agg.RevenueCents)
	if err != nil {
		return fmt.Errorf("failed to update event daily aggregation: %w", err)
	}
	r.logger.WithFields(logrus.Fields{
		"event_id":            agg.EventID,
		"day":                 agg.Day,
		"total_bookings":      agg.TotalBookings,
		"total_cancellations": agg.TotalCancellations,
		"net_tickets":         agg.NetTickets,
		"revenue_cents":       agg.RevenueCents,
	}).Info("Event daily aggregation updated successfully")
	return nil
}
func (r *eventDailyAggRepository) GetByEventAndDay(ctx context.Context, eventID uuid.UUID, day time.Time) (*domain.EventDailyAgg, error) {
	var agg domain.EventDailyAgg
	err := r.db.GetPool().QueryRow(ctx, getEventDailyAggByEventAndDayQuery, eventID, day).Scan(
		&agg.EventID, &agg.Day, &agg.TotalBookings, &agg.TotalCancellations, &agg.NetTickets, &agg.RevenueCents,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get event daily aggregation: %w", err)
	}
	return &agg, nil
}
func (r *eventDailyAggRepository) GetByEventRange(ctx context.Context, eventID uuid.UUID, from, to time.Time) ([]domain.EventDailyAgg, error) {
	rows, err := r.db.GetPool().Query(ctx, getEventDailyAggByEventRangeQuery, eventID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to get event daily aggregations by range: %w", err)
	}
	defer rows.Close()
	var aggs []domain.EventDailyAgg
	for rows.Next() {
		var agg domain.EventDailyAgg
		err := rows.Scan(
			&agg.EventID, &agg.Day, &agg.TotalBookings, &agg.TotalCancellations, &agg.NetTickets, &agg.RevenueCents,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan event daily aggregation: %w", err)
		}
		aggs = append(aggs, agg)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate event daily aggregations: %w", err)
	}
	return aggs, nil
}
func (r *eventDailyAggRepository) GetAnalytics(ctx context.Context, from, to time.Time) (*domain.AnalyticsResponse, error) {
	var analytics domain.AnalyticsResponse
	var totalBookings, totalRevenue, netTickets sql.NullInt64
	var avgBookingValue, capacityUtilization sql.NullFloat64
	err := r.db.GetPool().QueryRow(ctx, getAnalyticsQuery, from, to).Scan(
		&totalBookings, &totalRevenue, &avgBookingValue, &netTickets, &capacityUtilization,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return &domain.AnalyticsResponse{
				TotalBookings:       0,
				TotalRevenue:        0,
				AverageBookingValue: 0,
				CapacityUtilization: 0,
				MostPopularEvents:   []domain.Event{},
			}, nil
		}
		return nil, fmt.Errorf("failed to get analytics: %w", err)
	}
	analytics.TotalBookings = totalBookings.Int64
	analytics.TotalRevenue = totalRevenue.Int64
	if avgBookingValue.Valid {
		analytics.AverageBookingValue = int64(avgBookingValue.Float64)
	}
	if capacityUtilization.Valid {
		analytics.CapacityUtilization = capacityUtilization.Float64
	}
	rows, err := r.db.GetPool().Query(ctx, getMostPopularEventsQuery, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to get most popular events: %w", err)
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
			return nil, fmt.Errorf("failed to scan event: %w", err)
		}
		if organizerID.Valid {
			if parsedUUID, err := uuid.Parse(organizerID.UUID); err == nil {
				event.OrganizerID = &parsedUUID
			}
		}
		event.SeatsLeft = event.Capacity - event.TicketsSold
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate events: %w", err)
	}
	analytics.MostPopularEvents = events
	r.logger.WithFields(logrus.Fields{
		"from":                   from,
		"to":                     to,
		"total_bookings":         analytics.TotalBookings,
		"total_revenue":          analytics.TotalRevenue,
		"average_booking_value":  analytics.AverageBookingValue,
		"capacity_utilization":   analytics.CapacityUtilization,
		"popular_events_count":   len(analytics.MostPopularEvents),
	}).Info("Analytics retrieved successfully")
	return &analytics, nil
}
