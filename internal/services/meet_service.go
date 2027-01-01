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

const MaxMeetCapacity = 250

var (
	ErrMeetNotFound         = errors.New("meet not found")
	ErrMeetFull             = errors.New("meet is full")
	ErrMeetEnded            = errors.New("this meet has already ended")
	ErrAlreadyRegistered    = errors.New("you already have a registration for this meet")
	ErrRegistrationNotFound = errors.New("registration not found")
	ErrNotPending           = errors.New("registration is not pending")
)

type MeetInput struct {
	Title       string
	Description string
	City        string
	Location    string
	StartsAt    string // RFC3339
	EndsAt      string // RFC3339
	Capacity    int
}

type MeetDetails struct {
	models.Meet
	ApprovedCount int64 `json:"approved_count"`
}

type MeetService struct {
	meets *repositories.MeetRepository
	regs  *repositories.RegistrationRepository
	cars  *CarService
	mu    sync.Mutex
}

func NewMeetService(
	meets *repositories.MeetRepository,
	regs *repositories.RegistrationRepository,
	cars *CarService,
) *MeetService {
	return &MeetService{meets: meets, regs: regs, cars: cars}
}

func validateMeet(in MeetInput, requireFuture bool) (time.Time, time.Time, error) {
	var zero time.Time

	if strings.TrimSpace(in.Title) == "" {
		return zero, zero, fmt.Errorf("%w: tittle is required", ErrValidation)
	}
	if strings.TrimSpace(in.City) == "" {
		return zero, zero, fmt.Errorf("%w: city is required", ErrValidation)
	}
	if strings.TrimSpace(in.Location) == "" {
		return zero, zero, fmt.Errorf("%w: location is required", ErrValidation)
	}
	if in.Capacity < 1 || in.Capacity > MaxMeetCapacity {
		return zero, zero, fmt.Errorf("%w: capacity must be between 1 and %d", ErrValidation,
			MaxMeetCapacity)
	}

	startsAt, err := time.Parse(time.RFC3339, in.StartsAt)
	if err != nil {
		return zero, zero, fmt.Errorf("%w: starts_at must be RFC3339, e.g. 2027-09-12T17:00:00Z",
			ErrValidation)
	}
	endsAt, err := time.Parse(time.RFC3339, in.EndsAt)
	if err != nil {
		return zero, zero, fmt.Errorf("%w: ends_at must be RFC3339, e.g. 2027-09-12T17:00:00Z",
			ErrValidation)
	}

	if !endsAt.After(startsAt) {
		return zero, zero, fmt.Errorf("%w: ends_at must be after starts_at", ErrValidation)
	}
	if requireFuture && !startsAt.After(time.Now()) {
		return zero, zero, fmt.Errorf("%w: starts_at must be in the future", ErrValidation)
	}

	return startsAt, endsAt, nil
}

func canManageMeet(meet *models.Meet, userID uint, role string) bool {
	return meet.OrganizerID == userID || role == models.RoleAdmin
}

func (s *MeetService) getMeet(id uint) (*models.Meet, error) {
	meet, err := s.meets.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrMeetNotFound
		}
		return nil, err
	}
	return meet, nil
}

func (s *MeetService) Create(organizerID uint, in MeetInput) (*models.Meet, error) {
	startsAt, endsAt, err := validateMeet(in, true)
	if err != nil {
		return nil, err
	}

	meet := models.Meet{
		OrganizerID: organizerID,
		Title:       strings.TrimSpace(in.Title),
		Description: in.Description,
		City:        strings.TrimSpace(in.City),
		Location:    strings.TrimSpace(in.Location),
		StartsAt:    startsAt,
		EndsAt:      endsAt,
		Capacity:    in.Capacity,
	}

	if err := s.meets.Create(&meet); err != nil {
		return nil, err
	}

	return &meet, nil
}

func (s *MeetService) GetDetails(id uint) (*MeetDetails, error) {
	meet, err := s.getMeet(id)
	if err != nil {
		return nil, err
	}

	approved, err := s.regs.CountApproved(id)
	if err != nil {
		return nil, err
	}

	return &MeetDetails{Meet: *meet, ApprovedCount: approved}, nil
}

func (s *MeetService) Update(id, userID uint, role string, in MeetInput) (*models.Meet, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	meet, err := s.getMeet(id)
	if err != nil {
		return nil, err
	}

	if !canManageMeet(meet, userID, role) {
		return nil, ErrForbidden
	}

	startsAt, endsAt, err := validateMeet(in, false)
	if err != nil {
		return nil, err
	}

	approved, err := s.regs.CountApproved(id)
	if err != nil {
		return nil, err
	}
	if int64(in.Capacity) < approved {
		return nil, fmt.Errorf("%w: capacity cannot be lower than the %d approved registrations",
			ErrValidation, approved)
	}

	meet.Title = strings.TrimSpace(in.Title)
	meet.Description = in.Description
	meet.City = strings.TrimSpace(in.City)
	meet.Location = strings.TrimSpace(in.Location)
	meet.StartsAt = startsAt
	meet.EndsAt = endsAt
	meet.Capacity = in.Capacity

	if err := s.meets.Update(meet); err != nil {
		return nil, err
	}

	return meet, nil
}

func (s *MeetService) Delete(id, userID uint, role string) error {
	meet, err := s.getMeet(id)
	if err != nil {
		return err
	}

	if !canManageMeet(meet, userID, role) {
		return ErrForbidden
	}

	return s.meets.Delete(id)
}
