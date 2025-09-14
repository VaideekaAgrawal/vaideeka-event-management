package main
import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"evently/internal/config"
	"evently/internal/handlers"
	"evently/internal/infrastructure"
	"evently/internal/infrastructure/repositories"
	"evently/internal/middleware"
	"evently/internal/services"
	"evently/internal/workers"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus/promhttp"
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
	userService := services.NewUserService(userRepo, logger)
	eventService := services.NewEventService(userRepo, eventRepo, seatRepo, db, logger)
	bookingService := services.NewBookingService(userRepo, eventRepo, seatRepo, bookingRepo, seatBookingRepo, waitlistRepo, auditRepo, db, logger)
	waitlistService := services.NewWaitlistService(userRepo, eventRepo, waitlistRepo, logger)
	analyticsService := services.NewAnalyticsService(eventRepo, bookingRepo, auditRepo, dailyAggRepo, db, logger)
	
	// New services for admin features
	templateRepo := repositories.NewEventTemplateRepository(db, logger)
	exportJobRepo := repositories.NewExportJobRepository(db, logger)
	auditLogRepo := repositories.NewAuditLogRepository(db, logger)
	templateService := services.NewEventTemplateService(templateRepo, eventRepo, db, logger)
	exportService := services.NewExportService(exportJobRepo, eventRepo, userRepo, bookingRepo, analyticsService, db, logger, "./exports")
	auditService := services.NewAuditService(auditLogRepo, logger)
	
	worker := workers.NewWorker(redisClient, bookingService, analyticsService, logger)
	
	// Handlers
	userHandler := handlers.NewUserHandler(userService, logger)
	eventHandler := handlers.NewEventHandler(eventService, logger)
	bookingHandler := handlers.NewBookingHandler(bookingService, logger)
	waitlistHandler := handlers.NewWaitlistHandler(waitlistService, logger)
	analyticsHandler := handlers.NewAnalyticsHandler(analyticsService, logger)
	adminHandler := handlers.NewAdminHandler(userService, eventService, analyticsService, templateService, exportService, auditService, logger)
	healthHandler := handlers.NewHealthHandler()
	authMiddleware := middleware.NewAuthMiddleware(cfg.JWT.Secret, logger)
	loggingMiddleware := middleware.NewLoggingMiddleware(logger)
	rateLimitMiddleware := middleware.NewRateLimitMiddleware(redisClient, logger)
	corsMiddleware := middleware.NewCORSMiddleware()
	recoveryMiddleware := middleware.NewRecoveryMiddleware(logger)
	if cfg.Server.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()
	router.Use(recoveryMiddleware.Recovery())
	router.Use(loggingMiddleware.Logger())
	router.Use(loggingMiddleware.RequestID())
	router.Use(loggingMiddleware.ErrorLogger())
	router.Use(corsMiddleware.CORS())
	router.GET("/health", healthHandler.HealthCheck)
	router.GET("/ready", healthHandler.ReadinessCheck)
	router.GET("/live", healthHandler.LivenessCheck)
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))
	v1 := router.Group("/api/v1")
	{
		public := v1.Group("")
		{
			public.GET("/events", eventHandler.ListEvents)
			public.GET("/events/:id", eventHandler.GetEvent)
			public.GET("/events/:id/capacity", eventHandler.GetEventCapacity)
			public.GET("/events/:id/seats", eventHandler.GetAvailableSeats)
			public.GET("/organizers/:id/events", eventHandler.GetEventsByOrganizer)
		}
		protected := v1.Group("")
		protected.Use(authMiddleware.RequireAuth())
		{
			protected.GET("/users/:id", userHandler.GetUser)
			protected.PUT("/users/:id", userHandler.UpdateUser)
			protected.DELETE("/users/:id", userHandler.DeleteUser)
			protected.GET("/users/:id/bookings", bookingHandler.GetUserBookings)
			protected.POST("/events/:id/book", rateLimitMiddleware.BookingRateLimit(cfg.RateLimit.BookingRequests, cfg.RateLimit.BookingWindow), bookingHandler.CreateBooking)
			protected.GET("/bookings/:id", bookingHandler.GetBooking)
			protected.POST("/bookings/:id/cancel", bookingHandler.CancelBooking)
			protected.POST("/events/:id/waitlist", waitlistHandler.JoinWaitlist)
			protected.DELETE("/events/:id/waitlist", waitlistHandler.LeaveWaitlist)
			protected.GET("/events/:id/waitlist/status", waitlistHandler.GetWaitlistStatus)
			protected.GET("/analytics", analyticsHandler.GetAnalytics)
			protected.GET("/analytics/popular-events", analyticsHandler.GetMostPopularEvents)
			protected.GET("/analytics/revenue", analyticsHandler.GetRevenueAnalytics)
			protected.GET("/events/:id/analytics", analyticsHandler.GetEventAnalytics)
			protected.GET("/events/:id/bookings", analyticsHandler.GetEventBookings)
			protected.GET("/bookings/:id/audit", analyticsHandler.GetBookingAuditTrail)
			protected.GET("/events/:id/audit", analyticsHandler.GetEventAuditTrail)
		}
		admin := v1.Group("/admin")
		admin.Use(authMiddleware.RequireAuth())
		admin.Use(authMiddleware.RequireRole("admin"))
		{
			// Event Management
			admin.GET("/events", eventHandler.ListEvents)
			admin.POST("/events", eventHandler.CreateEvent)
			admin.PUT("/events/:id", eventHandler.UpdateEvent)
			admin.DELETE("/events/:id", eventHandler.DeleteEvent)
			
			// Bulk Operations
			admin.POST("/events/bulk", adminHandler.BulkEventOperation)
			admin.POST("/users/bulk", adminHandler.BulkUserOperation)
			
			// Event Templates
			admin.GET("/templates", adminHandler.ListEventTemplates)
			admin.POST("/templates", adminHandler.CreateEventTemplate)
			admin.GET("/templates/:id", adminHandler.GetEventTemplate)
			admin.PUT("/templates/:id", adminHandler.UpdateEventTemplate)
			admin.DELETE("/templates/:id", adminHandler.DeleteEventTemplate)
			admin.POST("/templates/:id/events", adminHandler.CreateEventFromTemplate)
			
			// Advanced Analytics
			admin.GET("/analytics/advanced", adminHandler.GetAdvancedAnalytics)
			admin.GET("/analytics/dashboard", adminHandler.GetAnalyticsDashboard)
			
			// Data Export
			admin.POST("/exports", adminHandler.CreateExportJob)
			admin.GET("/exports", adminHandler.ListExportJobs)
			admin.GET("/exports/:id", adminHandler.GetExportJob)
			admin.GET("/exports/:id/download", adminHandler.DownloadExport)
			admin.GET("/exports/quick/csv", adminHandler.QuickExportCSV)
			
			// Enhanced User Management
			admin.GET("/users", adminHandler.ListUsers)
			admin.PUT("/users/:id/role", adminHandler.UpdateUserRole)
			
			// Audit Logs
			admin.GET("/audit-logs", adminHandler.GetAuditLogs)
			
			// Waitlist Management
			admin.GET("/events/:id/waitlist", waitlistHandler.GetEventWaitlist)
		}
		auth := v1.Group("/auth")
		{
			auth.POST("/register", userHandler.CreateUser)
		}
		test := v1.Group("/test")
		{
			test.GET("/token", func(c *gin.Context) {
				organizerID, _ := uuid.Parse("550e8400-e29b-41d4-a716-446655440002")
				token, err := authMiddleware.GenerateToken(organizerID, "organizer@example.com", true)
				if err != nil {
					c.JSON(500, gin.H{"error": "Failed to generate token"})
					return
				}
				c.JSON(200, gin.H{"token": token})
			})
		}
	}
	go func() {
		if err := worker.Start(); err != nil {
			logger.Fatalf("Failed to start worker: %v", err)
		}
	}()
	worker.ScheduleReservationCleanup()
	srv := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}
	go func() {
		logger.WithField("addr", srv.Addr).Info("Starting server")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("Failed to start server: %v", err)
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Shutting down server...")
	ctx, cancel = context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	worker.Stop()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatalf("Server forced to shutdown: %v", err)
	}
	logger.Info("Server exited")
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
