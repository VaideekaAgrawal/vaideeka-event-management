package workers
import (
	"context"
	"encoding/json"
	"fmt"
	"time"
	"github.com/hibiken/asynq"
	"github.com/sirupsen/logrus"
)
type EmailNotificationPayload struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}
type SMSNotificationPayload struct {
	To      string `json:"to"`
	Message string `json:"message"`
}
func (w *Worker) handleEmailNotification(ctx context.Context, t *asynq.Task) error {
	var payload EmailNotificationPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal email payload: %w", err)
	}
	w.logger.WithFields(logrus.Fields{
		"to":      payload.To,
		"subject": payload.Subject,
	}).Info("Sending email notification")
	time.Sleep(100 * time.Millisecond)
	w.logger.WithFields(logrus.Fields{
		"to":      payload.To,
		"subject": payload.Subject,
	}).Info("Email notification sent")
	return nil
}
func (w *Worker) handleSMSNotification(ctx context.Context, t *asynq.Task) error {
	var payload SMSNotificationPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal SMS payload: %w", err)
	}
	w.logger.WithFields(logrus.Fields{
		"to": payload.To,
	}).Info("Sending SMS notification")
	time.Sleep(50 * time.Millisecond)
	w.logger.WithFields(logrus.Fields{
		"to": payload.To,
	}).Info("SMS notification sent")
	return nil
}
