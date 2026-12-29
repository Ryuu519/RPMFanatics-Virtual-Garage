package services

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/models"
	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/repositories"
)

var (
	ErrCarNotFound = errors.New("car not found")
	ErrForbidden   = errors.New("you do not have permission to modify this car")
	ErrValidation  = errors.New("validation failed")
)

type CarInput struct {
	Make        string
	Model       string
	Year        int
	Engine      string
	Horsepower  int
	FuelType    string
	Description string
}

type CarService struct {
	cars *repositories.CarRepository
}

func NewCarService(cars *repositories.CarRepository) *CarService {
	return &CarService{cars: cars}
}

func validateCar(in CarInput) error {
	if strings.TrimSpace(in.Make) == "" {
		return fmt.Errorf("%w: make is required", ErrValidation)
	}
	if strings.TrimSpace(in.Model) == "" {
		return fmt.Errorf("%w: model is required", ErrValidation)
	}

	maxYear := time.Now().Year() + 1
	if in.Year < 1886 || in.Year > maxYear {
		return fmt.Errorf("%w: year must be between 1886 and %d", ErrValidation, maxYear)
	}

	if in.Horsepower < 1 || in.Horsepower > 3000 {
		return fmt.Errorf("%w: horsepower must be between 1 and 3000", ErrValidation)
	}

	if !models.IsValidFuelType(in.FuelType) {
		return fmt.Errorf("%w: fuel type must be one of: %s", ErrValidation, strings.Join(models.FuelTypes, ", "))
	}

	return nil
}

func canModify(car *models.Car, userID uint, role string) bool {
	return car.UserID == userID || role == models.RoleAdmin
}

func (s *CarService) GetByID(id uint) (*models.Car, error) {
	car, err := s.cars.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCarNotFound
		}
		return nil, err
	}
	return car, nil
}

func (s *CarService) Create(userID uint, in CarInput) (*models.Car, error) {
	if err := validateCar(in); err != nil {
		return nil, err
	}

	car := models.Car{
		UserID:      userID,
		Make:        strings.TrimSpace(in.Make),
		Model:       strings.TrimSpace(in.Model),
		Year:        in.Year,
		Engine:      in.Engine,
		Horsepower:  in.Horsepower,
		FuelType:    in.FuelType,
		Description: in.Description,
	}

	if err := s.cars.Create(&car); err != nil {
		return nil, err
	}

	return &car, nil
}

func (s *CarService) Update(id, userID uint, role string, in CarInput) (*models.Car, error) {
	car, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}

	if !canModify(car, userID, role) {
		return nil, ErrForbidden
	}

	if err := validateCar(in); err != nil {
		return nil, err
	}

	car.Make = strings.TrimSpace(in.Make)
	car.Model = strings.TrimSpace(in.Model)
	car.Year = in.Year
	car.Engine = in.Engine
	car.Horsepower = in.Horsepower
	car.FuelType = in.FuelType
	car.Description = in.Description

	if err := s.cars.Update(car); err != nil {
		return nil, err
	}

	return car, nil
}

func (s *CarService) Delete(id, userID uint, role string) error {
	car, err := s.GetByID(id)
	if err != nil {
		return err
	}

	if !canModify(car, userID, role) {
		return ErrForbidden
	}

	return s.cars.Delete(id)
}
