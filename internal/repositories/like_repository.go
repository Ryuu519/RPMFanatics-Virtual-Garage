package repositories

import (
	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type LikeRepository struct {
	db *gorm.DB
}

func NewLikeRepository(db *gorm.DB) *LikeRepository {
	return &LikeRepository{db: db}
}

func (r *LikeRepository) Create(like *models.Like) (bool, error) {
	result := r.db.Omit(clause.Associations).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(like)
	return result.RowsAffected > 0, result.Error
}

func (r *LikeRepository) Delete(userID, carID uint) (bool, error) {
	result := r.db.Where("user_id = ? AND car_id = ?", userID, carID).Delete(&models.Like{})
	return result.RowsAffected > 0, result.Error
}

func (r *LikeRepository) CountByCar(carID uint) (int64, error) {
	var count int64
	err := r.db.Model(&models.Like{}).Where("car_id = ?", carID).Count(&count).Error
	return count, err
}
