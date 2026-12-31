package services

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"

	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/models"
	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/repositories"
)

const MaxModificationPerCar = 50

var (
	ErrModificationNotFound = errors.New("modification not found")
	ErrModificationLimit    = errors.New("maximum number of modifications reached for this car")
)

type ModificationInput struct {
	Title       string
	Category    string
	Description string
	Date        string // parsed in service string (frontend) to date type
	Cost        *float64
}

type ModificationService struct {
	mods     *repositories.ModificationRepository
	cars     *CarService
	createMu sync.Mutex
}

func NewModificationService(mods *repositories.ModificationRepository, cars *CarService) *ModificationService {
	return &ModificationService{mods: mods, cars: cars}
}

func validateModification(in ModificationInput) (time.Time, error) {
	if strings.TrimSpace(in.Title) == "" {
		return time.Time{}, fmt.Errorf("%w: title is required", ErrValidation)
	}

	if !models.IsValidModificationCategory(in.Category) {
		return time.Time{}, fmt.Errorf("%w: category must be one of: %s", ErrValidation, strings.Join(models.ModificationCategories, ", "))
	}

	date, err := time.Parse("2006-01-02", in.Date)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: date must be in YYYY-MM-DD format", ErrValidation)
	}
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	if date.After(today) {
		return time.Time{}, fmt.Errorf("%w: date cannot be in the future", ErrValidation)
	}

	if in.Cost != nil && *in.Cost < 0 {
		return time.Time{}, fmt.Errorf("%w: cost cannot be negative", ErrValidation)
	}

	return date, nil
}

func (s *ModificationService) getModification(id uint) (*models.Modification, error) {
	m, err := s.mods.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrModificationNotFound
		}
		return nil, err
	}
	return m, nil
}

func (s *ModificationService) Create(carID, userID uint, role string, in ModificationInput) (*models.Modification, error) {
	car, err := s.cars.GetByID(carID)
	if err != nil {
		return nil, err
	}

	if !canModify(car, userID, role) {
		return nil, ErrForbidden
	}

	date, err := validateModification(in)
	if err != nil {
		return nil, err
	}

	s.createMu.Lock()
	defer s.createMu.Unlock()

	count, err := s.mods.CountByCarID(carID)
	if err != nil {
		return nil, err
	}
	if count >= MaxModificationPerCar {
		return nil, ErrModificationLimit
	}

	m := models.Modification{
		CarID:       carID,
		Title:       strings.TrimSpace(in.Title),
		Category:    in.Category,
		Description: in.Description,
		Date:        date,
		Cost:        in.Cost,
	}

	if err := s.mods.Create(&m); err != nil {
		return nil, err
	}

	return &m, nil
}

func (s *ModificationService) Update(id, userID uint, role string, in ModificationInput) (*models.Modification, error) {
	m, err := s.getModification(id)
	if err != nil {
		return nil, err
	}

	car, err := s.cars.GetByID(m.CarID)
	if err != nil {
		return nil, err
	}

	if !canModify(car, userID, role) {
		return nil, ErrForbidden
	}

	date, err := validateModification(in)
	if err != nil {
		return nil, err
	}

	m.Title = strings.TrimSpace(in.Title)
	m.Category = in.Category
	m.Description = in.Description
	m.Date = date
	m.Cost = in.Cost

	if err := s.mods.Update(m); err != nil {
		return nil, err
	}

	return m, nil
}

func (s *ModificationService) Delete(id, userID uint, role string) error {
	m, err := s.getModification(id)
	if err != nil {
		return err
	}

	car, err := s.cars.GetByID(m.CarID)
	if err != nil {
		return err
	}

	if !canModify(car, userID, role) {
		return ErrForbidden
	}

	return s.mods.Delete(id)
}
