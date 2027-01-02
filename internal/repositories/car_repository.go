package repositories

import (
	"gorm.io/gorm"

	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/models"
)

type CarRepository struct {
	db *gorm.DB
}

func NewCarRepository(db *gorm.DB) *CarRepository {
	return &CarRepository{db: db}
}

func (r *CarRepository) Create(car *models.Car) error {
	return r.db.Create(car).Error
}

func (r *CarRepository) FindByID(id uint) (*models.Car, error) {
	var car models.Car
	err := r.db.Preload("Modifications").First(&car, id).Error

	if err != nil {
		return nil, err
	}

	return &car, nil
}

func (r *CarRepository) Update(car *models.Car) error {
	return r.db.Omit("Modifications").Save(car).Error
}

func (r *CarRepository) Delete(id uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("car_id = ?", id).Delete(&models.Modification{}).Error; err != nil {
			return err
		} // if an error is faced, GORM does a rollback by default
		if err := tx.Where("car_id = ?", id).Delete(&models.Registration{}).Error; err != nil {
			return err
		}
		/*if err := tx.Where("car_id = ?", id).Delete(&models.Like{}).Error; err != nil {
			return err
		}*/
		return tx.Delete(&models.Car{}, id).Error
	})
}
