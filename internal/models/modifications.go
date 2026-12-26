package models

import "time"

type Modification struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	CarID       uint      `gorm:"not null;index" json:"car_id"`
	Title       string    `gorm:"not null" json:"title"`
	Category    string    `json:"category"`
	Description string    `json:"description"`
	Date        time.Time `json:"date"`
	Cost        *float64  `json:"cost,omitempty"`
}
