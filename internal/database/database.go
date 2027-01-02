package database

import (
	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/models"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func Connect(path string) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	err = db.AutoMigrate(
		&models.User{},
		&models.Car{},
		&models.Modification{},
		&models.Follow{},
		&models.Meet{},
		&models.Registration{},
		&models.Like{},
	)
	if err != nil {
		return nil, err
	}

	return db, nil
}
