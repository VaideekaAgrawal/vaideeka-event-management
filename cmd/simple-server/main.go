package main
import (
	"fmt"
	"log"
	"time"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)
type Event struct {
	ID          string                 `json:"id"`
	OrganizerID *string                `json:"organizer_id,omitempty"`
	Name        string                 `json:"name"`
	Venue       string                 `json:"venue"`
	Address     string                 `json:"address"`
	StartTime   *time.Time             `json:"start_time,omitempty"`
	EndTime     *time.Time             `json:"end_time,omitempty"`
	Capacity    int                    `json:"capacity"`
	TicketsSold int                    `json:"tickets_sold"`
	IsSeated    bool                   `json:"is_seated"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
}
type CreateEventRequest struct {
	Name      string                 `json:"name"`
	Venue     string                 `json:"venue"`
	Address   string                 `json:"address"`
	StartTime *time.Time             `json:"start_time,omitempty"`
	EndTime   *time.Time             `json:"end_time,omitempty"`
	Capacity  int                    `json:"capacity"`
	IsSeated  bool                   `json:"is_seated"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}
type EventListResponse struct {
	Events []Event `json:"events"`
	Count  int     `json:"count"`
}
var events []Event
func main() {
	events = []Event{
		{
			ID:          "660e8400-e29b-41d4-a716-446655440001",
			OrganizerID: stringPtr("550e8400-e29b-41d4-a716-446655440002"),
			Name:        "Music Festival 2024",
			Venue:       "Central Park",
			Address:     "456 Music Ave, New York, NY",
			Capacity:    1000,
			TicketsSold: 0,
			IsSeated:    true,
			Metadata:    map[string]interface{}{"price_cents": 7500, "category": "music"},
			CreatedAt:   time.Now(),
		},
		{
			ID:          "660e8400-e29b-41d4-a716-446655440002",
			OrganizerID: stringPtr("550e8400-e29b-41d4-a716-446655440002"),
			Name:        "Workshop: Go Programming",
			Venue:       "Tech Hub",
			Address:     "789 Code Blvd, Seattle, WA",
			Capacity:    30,
			TicketsSold: 0,
			IsSeated:    true,
			Metadata:    map[string]interface{}{"price_cents": 2500, "category": "education"},
			CreatedAt:   time.Now(),
		},
	}
	router := gin.Default()
	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization, X-Request-ID, X-Requested-With")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":    "healthy",
			"timestamp": time.Now().Format(time.RFC3339),
		})
	})
	v1 := router.Group("/api/v1")
	{
		public := v1.Group("")
		{
			public.GET("/events", func(c *gin.Context) {
				c.JSON(200, EventListResponse{
					Events: events,
					Count:  len(events),
				})
			})
			public.GET("/events/:id", func(c *gin.Context) {
				eventID := c.Param("id")
				for _, event := range events {
					if event.ID == eventID {
						c.JSON(200, event)
						return
					}
				}
				c.JSON(404, gin.H{"error": "Event not found"})
			})
		}
		admin := v1.Group("/admin")
		{
			admin.POST("/events", func(c *gin.Context) {
				var req CreateEventRequest
				if err := c.ShouldBindJSON(&req); err != nil {
					c.JSON(400, gin.H{"error": err.Error()})
					return
				}
				if req.Name == "" {
					c.JSON(400, gin.H{"error": "Event name is required"})
					return
				}
				if req.Capacity <= 0 {
					c.JSON(400, gin.H{"error": "Event capacity must be greater than 0"})
					return
				}
				event := Event{
					ID:          uuid.New().String(),
					OrganizerID: stringPtr("550e8400-e29b-41d4-a716-446655440002"),
					Name:        req.Name,
					Venue:       req.Venue,
					Address:     req.Address,
					StartTime:   req.StartTime,
					EndTime:     req.EndTime,
					Capacity:    req.Capacity,
					TicketsSold: 0,
					IsSeated:    req.IsSeated,
					Metadata:    req.Metadata,
					CreatedAt:   time.Now(),
				}
				events = append(events, event)
				c.JSON(201, event)
			})
			admin.PUT("/events/:id", func(c *gin.Context) {
				eventID := c.Param("id")
				var req CreateEventRequest
				if err := c.ShouldBindJSON(&req); err != nil {
					c.JSON(400, gin.H{"error": err.Error()})
					return
				}
				for i, event := range events {
					if event.ID == eventID {
						if req.Name != "" {
							events[i].Name = req.Name
						}
						if req.Venue != "" {
							events[i].Venue = req.Venue
						}
						if req.Address != "" {
							events[i].Address = req.Address
						}
						if req.StartTime != nil {
							events[i].StartTime = req.StartTime
						}
						if req.EndTime != nil {
							events[i].EndTime = req.EndTime
						}
						if req.Capacity > 0 {
							events[i].Capacity = req.Capacity
						}
						events[i].IsSeated = req.IsSeated
						if req.Metadata != nil {
							events[i].Metadata = req.Metadata
						}
						c.JSON(200, events[i])
						return
					}
				}
				c.JSON(404, gin.H{"error": "Event not found"})
			})
			admin.DELETE("/events/:id", func(c *gin.Context) {
				eventID := c.Param("id")
				for i, event := range events {
					if event.ID == eventID {
						events = append(events[:i], events[i+1:]...)
						c.JSON(200, gin.H{"message": "Event deleted successfully"})
						return
					}
				}
				c.JSON(404, gin.H{"error": "Event not found"})
			})
		}
	}
	fmt.Println("Starting simple test server on :8080")
	log.Fatal(router.Run(":8080"))
}
func stringPtr(s string) *string {
	return &s
}