package service

import (
	"time"
	"todolist_service/internal/domain"
)

type ReminderService struct {
	repo domain.ReminderRepository
}

func NewReminderService(repo domain.ReminderRepository) domain.ReminderService {
	return &ReminderService{repo: repo}
}

func (s *ReminderService) CreateReminder(message string, scheduledAt time.Time, priority domain.Priority) (*domain.Reminder, error) {
	reminder := &domain.Reminder{
		Message:     message,
		CreatedAt:   time.Now(),
		ScheduledAt: scheduledAt,
		Priority:    priority,
		IsCompleted: false,
	}

	err := s.repo.Create(reminder)
	if err != nil {
		return nil, err
	}

	return reminder, nil
}

func (s *ReminderService) GetReminder(id uint) (*domain.Reminder, error) {
	return s.repo.GetByID(id)
}

func (s *ReminderService) GetAllReminders() ([]domain.Reminder, error) {
	return s.repo.GetAll()
}

func (s *ReminderService) UpdateReminder(id uint, message string, scheduledAt time.Time, priority domain.Priority, isCompleted bool) (*domain.Reminder, error) {
	reminder, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	reminder.Message = message
	reminder.ScheduledAt = scheduledAt
	reminder.Priority = priority
	reminder.IsCompleted = isCompleted

	err = s.repo.Update(reminder)
	if err != nil {
		return nil, err
	}

	return reminder, nil
}

func (s *ReminderService) DeleteReminder(id uint) error {
	return s.repo.Delete(id)
}

func (s *ReminderService) MarkAsCompleted(id uint) error {
	reminder, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	reminder.IsCompleted = true
	return s.repo.Update(reminder)
}

func (s *ReminderService) GetRemindersByPriority(priority domain.Priority) ([]domain.Reminder, error) {
	return s.repo.GetByPriority(priority)
}

func (s *ReminderService) GetCompletedReminders() ([]domain.Reminder, error) {
	return s.repo.GetCompleted()
}

func (s *ReminderService) GetPendingReminders() ([]domain.Reminder, error) {
	return s.repo.GetPending()
} 