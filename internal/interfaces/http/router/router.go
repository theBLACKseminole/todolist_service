package router

import (
	"todolist_service/internal/domain"
	"todolist_service/internal/interfaces/http/handler"

	"github.com/gin-gonic/gin"
)

func SetupRouter(reminderService domain.ReminderService) *gin.Engine {
	r := gin.Default()

	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	reminderHandler := handler.NewReminderHandler(reminderService)

	api := r.Group("/api/v1")
	{
		reminders := api.Group("/reminders")
		{
			reminders.POST("/", reminderHandler.CreateReminder)
			reminders.GET("/", reminderHandler.GetAllReminders)
			reminders.GET("/completed", reminderHandler.GetCompletedReminders)
			reminders.GET("/pending", reminderHandler.GetPendingReminders)
			reminders.GET("/priority/:priority", reminderHandler.GetRemindersByPriority)
			reminders.GET("/:id", reminderHandler.GetReminder)
			reminders.PUT("/:id", reminderHandler.UpdateReminder)
			reminders.DELETE("/:id", reminderHandler.DeleteReminder)
			reminders.PATCH("/:id/complete", reminderHandler.MarkAsCompleted)
		}
	}

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	return r
}
