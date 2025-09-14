package main
import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
	"evently/internal/config"
	"evently/internal/infrastructure"
	"evently/internal/infrastructure/repositories"
	"evently/internal/services"
	"evently/internal/workers"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}
	logger := initLogger(cfg.Logging)
	db, err := infrastructure.NewDatabase(cfg.Database.GetDSN(), logger)
	if err != nil {
		logger.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	redisClient := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := redisClient.Ping(ctx).Err(); err != nil {
		logger.Fatalf("Failed to connect to Redis: %v", err)
	}
	userRepo := repositories.NewUserRepository(db, logger)
	eventRepo := repositories.NewEventRepository(db, logger)
	seatRepo := repositories.NewSeatRepository(db, logger)
	bookingRepo := repositories.NewBookingRepository(db, logger)
	seatBookingRepo := repositories.NewSeatBookingRepository(db, logger)
	waitlistRepo := repositories.NewWaitlistRepository(db, logger)
	auditRepo := repositories.NewBookingAuditRepository(db, logger)
	dailyAggRepo := repositories.NewEventDailyAggRepository(db, logger)
	bookingService := services.NewBookingService(userRepo, eventRepo, seatRepo, bookingRepo, seatBookingRepo, waitlistRepo, auditRepo, db, logger)
	analyticsService := services.NewAnalyticsService(eventRepo, bookingRepo, auditRepo, dailyAggRepo, logger)
	worker := workers.NewWorker(redisClient, bookingService, analyticsService, logger)
	worker.ScheduleReservationCleanup()
	go func() {
		logger.Info("Starting background worker...")
		if err := worker.Start(); err != nil {
			logger.Fatalf("Failed to start worker: %v", err)
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Shutting down worker...")
	worker.Stop()
	logger.Info("Worker exited")
}
func initLogger(cfg config.LoggingConfig) *logrus.Logger {
	logger := logrus.New()
	level, err := logrus.ParseLevel(cfg.Level)
	if err != nil {
		level = logrus.InfoLevel
	}
	logger.SetLevel(level)
	switch cfg.Format {
	case "json":
		logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: time.RFC3339,
		})
	default:
		logger.SetFormatter(&logrus.TextFormatter{
			TimestampFormat: time.RFC3339,
			FullTimestamp:   true,
		})
	}
	switch cfg.Output {
	case "stdout":
		logger.SetOutput(os.Stdout)
	case "stderr":
		logger.SetOutput(os.Stderr)
	default:
		file, err := os.OpenFile(cfg.Output, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			logger.SetOutput(os.Stdout)
		} else {
			logger.SetOutput(file)
		}
	}
	return logger
}
