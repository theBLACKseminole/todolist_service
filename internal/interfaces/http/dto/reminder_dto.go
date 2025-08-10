package dto

import (
	"time"
	"todolist_service/internal/domain"
)

type CreateReminderRequest struct {
	Message     string    `json:"message" binding:"required"`
	ScheduledAt time.Time `json:"scheduled_at" binding:"required"`
	Priority    string    `json:"priority" binding:"required,oneof=low medium high critical"`
}

type UpdateReminderRequest struct {
	Message     string    `json:"message" binding:"required"`
	ScheduledAt time.Time `json:"scheduled_at" binding:"required"`
	Priority    string    `json:"priority" binding:"required,oneof=low medium high critical"`
	IsCompleted bool      `json:"is_completed"`
}

type ReminderResponse struct {
	ID          uint      `json:"id"`
	Message     string    `json:"message"`
	CreatedAt   time.Time `json:"created_at"`
	ScheduledAt time.Time `json:"scheduled_at"`
	Priority    string    `json:"priority"`
	IsCompleted bool      `json:"is_completed"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func PriorityFromString(priorityStr string) (domain.Priority, error) {
	switch priorityStr {
	case "low":
		return domain.Low, nil
	case "medium":
		return domain.Medium, nil
	case "high":
		return domain.High, nil
	case "critical":
		return domain.Critical, nil
	default:
		return domain.Low, nil
	}
}

func ReminderToResponse(reminder *domain.Reminder) ReminderResponse {
	return ReminderResponse{
		ID:          reminder.ID,
		Message:     reminder.Message,
		CreatedAt:   reminder.CreatedAt,
		ScheduledAt: reminder.ScheduledAt,
		Priority:    reminder.Priority.String(),
		IsCompleted: reminder.IsCompleted,
	}
}

func RemindersToResponse(reminders []domain.Reminder) []ReminderResponse {
	response := make([]ReminderResponse, len(reminders))
	for i, reminder := range reminders {
		response[i] = ReminderToResponse(&reminder)
	}
	return response
} 