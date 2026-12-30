package repositories

import (
	"gorm.io/gorm"

	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/models"
)

type ModificationRepository struct {
	db *gorm.DB
}

func NewModificationRepository(db *gorm.DB) *ModificationRepository {
	return &ModificationRepository{db: db}
}

func (r *ModificationRepository) Create(m *models.Modification) error {
	return r.db.Create(m).Error
}

func (r *ModificationRepository) FindByID(id uint) (*models.Modification, error) {
	var m models.Modification
	if err := r.db.First(&m, id).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *ModificationRepository) Update(m *models.Modification) error {
	return r.db.Save(m).Error
}

func (r *ModificationRepository) Delete(id uint) error {
	return r.db.Delete(&models.Modification{}, id).Error
}

func (r *ModificationRepository) CountByCarID(carID uint) (int64, error) {
	var count int64
	err := r.db.Model(&models.Modification{}).
		Where("car_id = ?", carID).
		Count(&count).Error
	return count, err
} // for limit-checking in service so the list does not go "beyond infinity"
