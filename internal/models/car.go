package models

import "time"

type Car struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	UserID      uint      `gorm:"not null;index" json:"user_id"`
	Make        string    `gorm:"not null" json:"make"`
	Model       string    `gorm:"not null" json:"model"`
	Year        int       `gorm:"not null" json:"year"`
	Engine      string    `json:"engine"`
	Horsepower  int       `json:"horsepower"`
	FuelType    string    `json:"fuel_type"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`

	Modification []Modification `json:"modifications,omitempty"`
}
