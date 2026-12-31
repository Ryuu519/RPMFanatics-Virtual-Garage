package models

import "time"

const (
	RegistrationPending  = "pending"
	RegistrationApproved = "approved"
	RegistrationRejected = "rejected"
)

type Registration struct {
	ID     uint `gorm:"primaryKey" json:"id"`
	MeetID uint `gorm:"not null;uniqueIndex:idx_meet_user" json:"meet_id"`
	UserID uint `gorm:"not null;uniqueIndex:idx_meet_user" json:"user_id"`
	// composed uniqueIndex so the database refuses a registration of the same user to the same meet
	CarID     uint      `gorm:"not null;index" json:"car_id"`
	Status    string    `gorm:"not null;default;pending;index" json:"status"`
	CreatedAt time.Time `json:"created_at"`

	Meet Meet `json:"-"`
	User User `json:"-"`
	Car  Car  `json:"-"`
}
