package repository

import (
	"todolist_service/internal/domain"
	"gorm.io/gorm"
)

type ReminderRepository struct {
	db *gorm.DB
}

func NewReminderRepository(db *gorm.DB) domain.ReminderRepository {
	return &ReminderRepository{db: db}
}

func (r *ReminderRepository) Create(reminder *domain.Reminder) error {
	return r.db.Create(reminder).Error
}

func (r *ReminderRepository) GetByID(id uint) (*domain.Reminder, error) {
	var reminder domain.Reminder
	err := r.db.First(&reminder, id).Error
	if err != nil {
		return nil, err
	}
	return &reminder, nil
}

func (r *ReminderRepository) GetAll() ([]domain.Reminder, error) {
	var reminders []domain.Reminder
	err := r.db.Order("scheduled_at ASC").Find(&reminders).Error
	return reminders, err
}

func (r *ReminderRepository) Update(reminder *domain.Reminder) error {
	return r.db.Save(reminder).Error
}

func (r *ReminderRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Reminder{}, id).Error
}

func (r *ReminderRepository) GetByPriority(priority domain.Priority) ([]domain.Reminder, error) {
	var reminders []domain.Reminder
	err := r.db.Where("priority = ?", priority).Order("scheduled_at ASC").Find(&reminders).Error
	return reminders, err
}

func (r *ReminderRepository) GetCompleted() ([]domain.Reminder, error) {
	var reminders []domain.Reminder
	err := r.db.Where("is_completed = ?", true).Order("scheduled_at ASC").Find(&reminders).Error
	return reminders, err
}

func (r *ReminderRepository) GetPending() ([]domain.Reminder, error) {
	var reminders []domain.Reminder
	err := r.db.Where("is_completed = ?", false).Order("scheduled_at ASC").Find(&reminders).Error
	return reminders, err
} 