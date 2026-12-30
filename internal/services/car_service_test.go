package services

import (
	"errors"
	"testing"
	"time"

	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/models"
)

func validCarInput() CarInput {
	return CarInput{
		Make:       "BMW",
		Model:      "M3",
		Year:       2015,
		Engine:     "3.0 biturbo",
		Horsepower: 431,
		FuelType:   "petrol",
	}
}

func TestValidateCar(t *testing.T) {
	maxYear := time.Now().Year() + 1

	tests := []struct {
		name    string
		mutate  func(in *CarInput)
		wantErr bool
	}{
		{"valid car", func(in *CarInput) {}, false},
		{"engine is optional", func(in *CarInput) { in.Engine = "" }, false},
		{"electric fuel", func(in *CarInput) { in.FuelType = "electric" }, false},
		{"empty make", func(in *CarInput) { in.Make = "" }, true},
		{"whitespace-only make", func(in *CarInput) { in.Make = "   " }, true},
		{"empty model", func(in *CarInput) { in.Model = "" }, true},
		{"year too old", func(in *CarInput) { in.Year = 1885 }, true},
		{"oldest valid year", func(in *CarInput) { in.Year = 1886 }, false},
		{"next year is valid", func(in *CarInput) { in.Year = maxYear }, false},
		{"two years ahead", func(in *CarInput) { in.Year = maxYear + 1 }, true},
		{"zero horsepower", func(in *CarInput) { in.Horsepower = 0 }, true},
		{"horsepower at limit", func(in *CarInput) { in.Horsepower = 3000 }, false},
		{"horsepower over limit", func(in *CarInput) { in.Horsepower = 3001 }, true},
		{"invalid fuel type", func(in *CarInput) { in.FuelType = "kerosene" }, true},
		{"empty fuel type", func(in *CarInput) { in.FuelType = "" }, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := validCarInput()
			tt.mutate(&in)

			err := validateCar(in)

			if (err != nil) != tt.wantErr {
				t.Fatalf("validateCar() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && !errors.Is(err, ErrValidation) {
				t.Errorf("error should wrap ErrValidation, got %v", err)
			}
		})
	}
}

func TestCanModify(t *testing.T) {
	car := &models.Car{UserID: 1}

	tests := []struct {
		name   string
		userID uint
		role   string
		want   bool
	}{
		{"owner can modify", 1, models.RoleMember, true},
		{"other member cannot modify", 2, models.RoleMember, false},
		{"admin who is not the owner can modify", 2, models.RoleAdmin, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := canModify(car, tt.userID, tt.role); got != tt.want {
				t.Errorf("canModify() = %v, want %v", got, tt.want)
			}
		})
	}
}
