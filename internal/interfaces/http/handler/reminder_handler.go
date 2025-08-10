package handler

import (
	"net/http"
	"strconv"
	"todolist_service/internal/domain"
	"todolist_service/internal/interfaces/http/dto"

	"github.com/gin-gonic/gin"
)

type ReminderHandler struct {
	service domain.ReminderService
}

func NewReminderHandler(service domain.ReminderService) *ReminderHandler {
	return &ReminderHandler{service: service}
}

func (h *ReminderHandler) CreateReminder(c *gin.Context) {
	var req dto.CreateReminderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
		return
	}

	priority, err := dto.PriorityFromString(req.Priority)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid priority"})
		return
	}

	reminder, err := h.service.CreateReminder(req.Message, req.ScheduledAt, priority)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, dto.ReminderToResponse(reminder))
}

func (h *ReminderHandler) GetReminder(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid ID"})
		return
	}

	reminder, err := h.service.GetReminder(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "Reminder not found"})
		return
	}

	c.JSON(http.StatusOK, dto.ReminderToResponse(reminder))
}

func (h *ReminderHandler) GetAllReminders(c *gin.Context) {
	reminders, err := h.service.GetAllReminders()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.RemindersToResponse(reminders))
}

func (h *ReminderHandler) UpdateReminder(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid ID"})
		return
	}

	var req dto.UpdateReminderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
		return
	}

	priority, err := dto.PriorityFromString(req.Priority)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid priority"})
		return
	}

	reminder, err := h.service.UpdateReminder(uint(id), req.Message, req.ScheduledAt, priority, req.IsCompleted)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.ReminderToResponse(reminder))
}

func (h *ReminderHandler) DeleteReminder(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid ID"})
		return
	}

	err = h.service.DeleteReminder(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Reminder deleted successfully"})
}

func (h *ReminderHandler) MarkAsCompleted(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid ID"})
		return
	}

	err = h.service.MarkAsCompleted(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Reminder marked as completed"})
}

func (h *ReminderHandler) GetRemindersByPriority(c *gin.Context) {
	priorityStr := c.Param("priority")
	priority, err := dto.PriorityFromString(priorityStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid priority"})
		return
	}

	reminders, err := h.service.GetRemindersByPriority(priority)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.RemindersToResponse(reminders))
}

func (h *ReminderHandler) GetCompletedReminders(c *gin.Context) {
	reminders, err := h.service.GetCompletedReminders()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.RemindersToResponse(reminders))
}

func (h *ReminderHandler) GetPendingReminders(c *gin.Context) {
	reminders, err := h.service.GetPendingReminders()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.RemindersToResponse(reminders))
}
