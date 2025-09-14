package workers
import (
	"context"
	"fmt"
	"time"
	"evently/internal/services"
	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)
type Worker struct {
	server           *asynq.Server
	client           *asynq.Client
	bookingService   *services.BookingService
	analyticsService *services.AnalyticsService
	logger           *logrus.Logger
}
func NewWorker(
	redisClient *redis.Client,
	bookingService *services.BookingService,
	analyticsService *services.AnalyticsService,
	logger *logrus.Logger,
) *Worker {
	server := asynq.NewServer(
		asynq.RedisClientOpt{
			Addr:     redisClient.Options().Addr,
			Password: redisClient.Options().Password,
			DB:       redisClient.Options().DB,
		},
		asynq.Config{
			Concurrency: 10,
			Queues: map[string]int{
				"critical": 6,
				"default":  3,
				"low":      1,
			},
			ErrorHandler: asynq.ErrorHandlerFunc(func(ctx context.Context, task *asynq.Task, err error) {
				logger.WithFields(logrus.Fields{
					"task_type": task.Type(),
					"payload":   string(task.Payload()),
					"error":     err,
				}).Error("Task failed")
			}),
			Logger: logger,
		},
	)
	client := asynq.NewClient(
		asynq.RedisClientOpt{
			Addr:     redisClient.Options().Addr,
			Password: redisClient.Options().Password,
			DB:       redisClient.Options().DB,
		},
	)
	return &Worker{
		server:           server,
		client:           client,
		bookingService:   bookingService,
		analyticsService: analyticsService,
		logger:           logger,
	}
}
func (w *Worker) Start() error {
	mux := asynq.NewServeMux()
	mux.HandleFunc("waitlist:process", w.handleWaitlistProcessing)
	mux.HandleFunc("waitlist:notify", w.handleWaitlistNotification)
	mux.HandleFunc("analytics:daily", w.handleDailyAnalytics)
	mux.HandleFunc("analytics:event", w.handleEventAnalytics)
	mux.HandleFunc("reservation:cleanup", w.handleReservationCleanup)
	mux.HandleFunc("notification:email", w.handleEmailNotification)
	mux.HandleFunc("notification:sms", w.handleSMSNotification)
	w.logger.Info("Starting background worker server...")
	return w.server.Run(mux)
}
func (w *Worker) Stop() {
	w.server.Shutdown()
	w.client.Close()
}
func (w *Worker) EnqueueWaitlistProcessing(eventID string) error {
	task := asynq.NewTask("waitlist:process", []byte(eventID))
	_, err := w.client.Enqueue(task, asynq.Queue("critical"))
	return err
}
func (w *Worker) EnqueueWaitlistNotification(userID, eventID string) error {
	payload := fmt.Sprintf(`{"user_id":"%s","event_id":"%s"}`, userID, eventID)
	task := asynq.NewTask("waitlist:notify", []byte(payload))
	_, err := w.client.Enqueue(task, asynq.Queue("default"))
	return err
}
func (w *Worker) EnqueueDailyAnalytics(date time.Time) error {
	payload := fmt.Sprintf(`{"date":"%s"}`, date.Format(time.RFC3339))
	task := asynq.NewTask("analytics:daily", []byte(payload))
	_, err := w.client.Enqueue(task, asynq.Queue("low"))
	return err
}
func (w *Worker) EnqueueEventAnalytics(eventID string) error {
	task := asynq.NewTask("analytics:event", []byte(eventID))
	_, err := w.client.Enqueue(task, asynq.Queue("low"))
	return err
}
func (w *Worker) EnqueueReservationCleanup() error {
	task := asynq.NewTask("reservation:cleanup", []byte{})
	_, err := w.client.Enqueue(task, asynq.Queue("default"))
	return err
}
func (w *Worker) EnqueueEmailNotification(to, subject, body string) error {
	payload := fmt.Sprintf(`{"to":"%s","subject":"%s","body":"%s"}`, to, subject, body)
	task := asynq.NewTask("notification:email", []byte(payload))
	_, err := w.client.Enqueue(task, asynq.Queue("default"))
	return err
}
func (w *Worker) EnqueueSMSNotification(to, message string) error {
	payload := fmt.Sprintf(`{"to":"%s","message":"%s"}`, to, message)
	task := asynq.NewTask("notification:sms", []byte(payload))
	_, err := w.client.Enqueue(task, asynq.Queue("default"))
	return err
}
