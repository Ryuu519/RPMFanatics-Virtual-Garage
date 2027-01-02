package models

import "time"

type Like struct {
	UserID    uint      `gorm:"primaryKey" json:"user_id"`
	CarID     uint      `gorm:"primaryKey" json:"car_id"`
	CreatedAt time.Time `json:"created_at"`

	User User `json:"-"`
	Car  Car  `json:"-"`
}
