package models

import "time"

var FuelTypes = []string{"petrol", "diesel", "electric", "hybrid", "lpg", "cng"}

func IsValidFuelType(f string) bool {
	for _, ft := range FuelTypes {
		if ft == f {
			return true
		}
	}
	return false
}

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

	Modifications []Modification `json:"modifications,omitempty"`
}
