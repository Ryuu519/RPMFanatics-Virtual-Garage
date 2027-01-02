package services

import (
	"errors"
	"fmt"

	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/models"
	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/repositories"
)

var (
	ErrAlreadyLiked = errors.New("you already liked this car")
	ErrLikeNotFound = errors.New("you have not liked this car")
)

type LikeService struct {
	likes *repositories.LikeRepository
	cars  *CarService
}

func NewLikeService(likes *repositories.LikeRepository, cars *CarService) *LikeService {
	return &LikeService{likes: likes, cars: cars}
}

func (s *LikeService) Like(userID, carID uint) (int64, error) {
	car, err := s.cars.GetByID(carID)
	if err != nil {
		return 0, err
	}

	if car.UserID == userID {
		return 0, fmt.Errorf("%w: you cannot like your own car", ErrValidation)
	}

	created, err := s.likes.Create(&models.Like{UserID: userID, CarID: carID})
	if err != nil {
		return 0, err
	}
	if !created {
		return 0, ErrAlreadyLiked
	}

	return s.likes.CountByCar(carID)
}

func (s *LikeService) Unlike(userID, carID uint) (int64, error) {
	if _, err := s.cars.GetByID(carID); err != nil {
		return 0, err
	}

	deleted, err := s.likes.Delete(userID, carID)
	if err != nil {
		return 0, err
	}
	if !deleted {
		return 0, ErrLikeNotFound
	}

	return s.likes.CountByCar(carID)
}

func (s *LikeService) Count(carID uint) (int64, error) {
	if _, err := s.cars.GetByID(carID); err != nil {
		return 0, err
	}

	return s.likes.CountByCar(carID)
}
