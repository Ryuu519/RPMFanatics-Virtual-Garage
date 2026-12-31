package models

import "time"

type Meet struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	OrganizerID uint      `gorm:"not null;index" json:"organizer_id"`
	Title       string    `gorm:"not null" json:"title"`
	Description string    `json:"description"`
	City        string    `gorm:"not null;index" json:"city"`
	Location    string    `gorm:"not null" json:"location"`
	StartsAt    time.Time `gorm:"not null;index" json:"starts_at"`
	EndsAt      time.Time `gorm:"not null" json:"ends_at"`
	Capacity    int       `gorm:"not null" json:"capacity"`
	CreatedAt   time.Time `json:"created_at"`

	Organizer     User           `json:"-"`
	Registrations []Registration `json:"-"`
}
