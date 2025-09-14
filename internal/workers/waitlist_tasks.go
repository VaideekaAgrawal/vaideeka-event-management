package workers
import (
	"context"
	"encoding/json"
	"fmt"
	"time"
	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"github.com/sirupsen/logrus"
)
type WaitlistNotificationPayload struct {
	UserID  string `json:"user_id"`
	EventID string `json:"event_id"`
}
func (w *Worker) handleWaitlistProcessing(ctx context.Context, t *asynq.Task) error {
	eventIDStr := string(t.Payload())
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		return fmt.Errorf("invalid event ID: %w", err)
	}
	w.logger.WithField("event_id", eventID).Info("Processing waitlist for event")
	time.Sleep(100 * time.Millisecond)
	w.logger.WithField("event_id", eventID).Info("Waitlist processing completed")
	return nil
}
func (w *Worker) handleWaitlistNotification(ctx context.Context, t *asynq.Task) error {
	var payload WaitlistNotificationPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}
	userID, err := uuid.Parse(payload.UserID)
	if err != nil {
		return fmt.Errorf("invalid user ID: %w", err)
	}
	eventID, err := uuid.Parse(payload.EventID)
	if err != nil {
		return fmt.Errorf("invalid event ID: %w", err)
	}
	w.logger.WithFields(logrus.Fields{
		"user_id":  userID,
		"event_id": eventID,
	}).Info("Sending waitlist notification")
	time.Sleep(50 * time.Millisecond)
	w.logger.WithFields(logrus.Fields{
		"user_id":  userID,
		"event_id": eventID,
	}).Info("Waitlist notification sent")
	return nil
}
