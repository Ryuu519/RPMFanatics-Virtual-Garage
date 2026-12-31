package repositories

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/models"
)

type MeetRepository struct {
	db *gorm.DB
}

func NewMeetRepository(db *gorm.DB) *MeetRepository {
	return &MeetRepository{db: db}
}

func (r *MeetRepository) Create(m *models.Meet) error {
	return r.db.Omit(clause.Associations).Create(m).Error
}

func (r *MeetRepository) FindByID(id uint) (*models.Meet, error) {
	var m models.Meet
	if err := r.db.First(&m, id).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *MeetRepository) Update(m *models.Meet) error {
	return r.db.Omit(clause.Associations).Save(m).Error
}

func (r *MeetRepository) Delete(id uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("meet_id = ?", id).Delete(&models.Registration{}).Error; err != nil {
			return err
		}
		return tx.Delete(&models.Meet{}, id).Error
	})
}
