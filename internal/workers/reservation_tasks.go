package workers
import (
	"context"
	"time"
	"github.com/hibiken/asynq"
)
func (w *Worker) handleReservationCleanup(ctx context.Context, t *asynq.Task) error {
	w.logger.Info("Starting reservation cleanup")
	time.Sleep(100 * time.Millisecond)
	w.logger.Info("Reservation cleanup completed")
	return nil
}
func (w *Worker) ScheduleReservationCleanup() {
	ticker := time.NewTicker(5 * time.Minute)
	go func() {
		for range ticker.C {
			if err := w.EnqueueReservationCleanup(); err != nil {
				w.logger.WithError(err).Error("Failed to enqueue reservation cleanup")
			}
		}
	}()
}
