package repositories

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/models"
)

type RegistrationRepository struct {
	db *gorm.DB
}

func NewRegistrationRepository(db *gorm.DB) *RegistrationRepository {
	return &RegistrationRepository{db: db}
}

func (r *RegistrationRepository) Create(reg *models.Registration) error {
	return r.db.Omit(clause.Associations).Create(reg).Error
}

func (r *RegistrationRepository) FindByID(id uint) (*models.Registration, error) {
	var reg models.Registration
	if err := r.db.First(&reg, id).Error; err != nil {
		return nil, err
	}
	return &reg, nil
}

func (r *RegistrationRepository) FindByMeetAndUser(meetID, userID uint) (*models.Registration, error) {
	var reg models.Registration
	err := r.db.Where("meet_id = ? AND user_id = ?", meetID, userID).First(&reg).Error
	if err != nil {
		return nil, err
	}
	return &reg, nil
}

func (r *RegistrationRepository) ListByMeet(meetID uint) ([]models.Registration, error) {
	regs := []models.Registration{}
	err := r.db.Where("meet_id = ?", meetID).Order("created_at ASC").Find(&regs).Error
	return regs, err
}

func (r *RegistrationRepository) Update(reg *models.Registration) error {
	return r.db.Omit(clause.Associations).Save(reg).Error
}

func (r *RegistrationRepository) Delete(id uint) error {
	return r.db.Delete(&models.Registration{}, id).Error
}

func (r *RegistrationRepository) CountApproved(meetID uint) (int64, error) {
	var count int64
	err := r.db.Model(&models.Registration{}).
		Where("meet_id = ? AND status = ?", meetID, models.RegistrationApproved).
		Count(&count).Error
	return count, err
}
