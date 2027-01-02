package services

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/models"
)

func (s *MeetService) getRegistration(id uint) (*models.Registration, error) {
	reg, err := s.regs.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRegistrationNotFound
		}
		return nil, err
	}
	return reg, nil
}

func (s *MeetService) Register(meetID, userID, carID uint) (*models.Registration, error) {
	meet, err := s.getMeet(meetID)
	if err != nil {
		return nil, err
	}

	if meet.EndsAt.Before(time.Now()) {
		return nil, ErrMeetEnded
	}
	if meet.OrganizerID == userID {
		return nil, fmt.Errorf("%w: organizers cannot register for their own meet", ErrValidation)
	}

	car, err := s.cars.GetByID(carID)
	if err != nil {
		return nil, err
	}
	if car.UserID != userID {
		return nil, fmt.Errorf("%w: you can only register with your own car", ErrValidation)
	}

	_, err = s.regs.FindByMeetAndUser(meetID, userID)
	if err == nil {
		return nil, ErrAlreadyRegistered
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	reg := models.Registration{
		MeetID: meetID,
		UserID: userID,
		CarID:  carID,
		Status: models.RegistrationPending,
	}
	if err := s.regs.Create(&reg); err != nil {
		return nil, err
	}

	return &reg, nil
}

func (s *MeetService) Withdraw(meetID, userID uint) error {
	reg, err := s.regs.FindByMeetAndUser(meetID, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrRegistrationNotFound
		}
		return err
	}

	if reg.Status == models.RegistrationRejected {
		return ErrForbidden
	}

	return s.regs.Delete(reg.ID)
}

func (s *MeetService) ListRegistrations(meetID, userID uint, role string) ([]models.Registration, error) {
	meet, err := s.getMeet(meetID)
	if err != nil {
		return nil, err
	}

	if !canManageMeet(meet, userID, role) {
		return nil, ErrForbidden
	}

	return s.regs.ListByMeet(meetID)
}

func (s *MeetService) loadForDecision(regID, userID uint, role string) (*models.Registration, *models.Meet, error) {
	reg, err := s.getRegistration(regID)
	if err != nil {
		return nil, nil, err
	}

	meet, err := s.getMeet(reg.MeetID)
	if err != nil {
		return nil, nil, err
	}

	if !canManageMeet(meet, userID, role) {
		return nil, nil, ErrForbidden
	}
	if reg.Status != models.RegistrationPending {
		return nil, nil, ErrNotPending
	}

	return reg, meet, nil
}

func (s *MeetService) Approve(regID, userID uint, role string) (*models.Registration, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	reg, meet, err := s.loadForDecision(regID, userID, role)
	if err != nil {
		return nil, err
	}

	approved, err := s.regs.CountApproved(meet.ID)
	if err != nil {
		return nil, err
	}
	if approved >= int64(meet.Capacity) {
		return nil, ErrMeetFull
	}

	reg.Status = models.RegistrationApproved
	if err := s.regs.Update(reg); err != nil {
		return nil, err
	}

	return reg, nil
}

func (s *MeetService) Reject(regID, userID uint, role string) (*models.Registration, error) {
	reg, _, err := s.loadForDecision(regID, userID, role)
	if err != nil {
		return nil, err
	}

	reg.Status = models.RegistrationRejected
	if err := s.regs.Update(reg); err != nil {
		return nil, err
	}

	return reg, nil
}
