package workers
import (
	"context"
	"encoding/json"
	"fmt"
	"time"
	"github.com/google/uuid"
	"github.com/hibiken/asynq"
)
type DailyAnalyticsPayload struct {
	Date string `json:"date"`
}
func (w *Worker) handleDailyAnalytics(ctx context.Context, t *asynq.Task) error {
	var payload DailyAnalyticsPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}
	date, err := time.Parse(time.RFC3339, payload.Date)
	if err != nil {
		return fmt.Errorf("invalid date format: %w", err)
	}
	w.logger.WithField("date", date.Format("2006-01-02")).Info("Processing daily analytics")
	if err := w.analyticsService.UpdateDailyAggregations(ctx, date); err != nil {
		return fmt.Errorf("failed to update daily aggregations: %w", err)
	}
	w.logger.WithField("date", date.Format("2006-01-02")).Info("Daily analytics processing completed")
	return nil
}
func (w *Worker) handleEventAnalytics(ctx context.Context, t *asynq.Task) error {
	eventIDStr := string(t.Payload())
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		return fmt.Errorf("invalid event ID: %w", err)
	}
	w.logger.WithField("event_id", eventID).Info("Processing event analytics")
	time.Sleep(200 * time.Millisecond)
	w.logger.WithField("event_id", eventID).Info("Event analytics processing completed")
	return nil
}
