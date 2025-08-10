package domain

import (
	"time"
)

type Priority int

const (
	Low Priority = iota
	Medium
	High
	Critical
)

func (p Priority) String() string {
	switch p {
	case Low:
		return "low"
	case Medium:
		return "medium"
	case High:
		return "high"
	case Critical:
		return "critical"
	default:
		return "unknown"
	}
}

type Reminder struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Message     string    `json:"message" gorm:"not null"`
	CreatedAt   time.Time `json:"created_at" gorm:"not null"`
	ScheduledAt time.Time `json:"scheduled_at" gorm:"not null"`
	Priority    Priority  `json:"priority" gorm:"not null"`
	IsCompleted bool      `json:"is_completed" gorm:"default:false"`
}

type ReminderRepository interface {
	Create(reminder *Reminder) error
	GetByID(id uint) (*Reminder, error)
	GetAll() ([]Reminder, error)
	Update(reminder *Reminder) error
	Delete(id uint) error
	GetByPriority(priority Priority) ([]Reminder, error)
	GetCompleted() ([]Reminder, error)
	GetPending() ([]Reminder, error)
}

type ReminderService interface {
	CreateReminder(message string, scheduledAt time.Time, priority Priority) (*Reminder, error)
	GetReminder(id uint) (*Reminder, error)
	GetAllReminders() ([]Reminder, error)
	UpdateReminder(id uint, message string, scheduledAt time.Time, priority Priority, isCompleted bool) (*Reminder, error)
	DeleteReminder(id uint) error
	MarkAsCompleted(id uint) error
	GetRemindersByPriority(priority Priority) ([]Reminder, error)
	GetCompletedReminders() ([]Reminder, error)
	GetPendingReminders() ([]Reminder, error)
}
