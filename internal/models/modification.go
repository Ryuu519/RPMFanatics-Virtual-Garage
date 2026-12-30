package models

import "time"

var ModificationCategories = []string{
	"engine", "exhaust", "suspension", "wheels", "brakes",
	"interior", "exterior", "electronics", "other",
}

func IsValidModificationCategory(c string) bool {
	for _, mc := range ModificationCategories {
		if mc == c {
			return true
		}
	}
	return false
}

type Modification struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	CarID       uint      `gorm:"not null;index" json:"car_id"`
	Title       string    `gorm:"not null" json:"title"`
	Category    string    `json:"category"`
	Description string    `json:"description"`
	Date        time.Time `json:"date"`
	Cost        *float64  `json:"cost,omitempty"`
}
