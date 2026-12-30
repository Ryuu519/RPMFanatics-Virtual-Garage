package services

import (
	"errors"
	"testing"
	"time"
)

func floatPtr(f float64) *float64 { return &f }

func validModificationInput() ModificationInput {
	return ModificationInput{
		Title:    "Akrapovic exhaust",
		Category: "exhaust",
		Date:     "2024-05-10",
		Cost:     floatPtr(3200.5),
	}
}

func TestValidateModification(t *testing.T) {
	const layout = "2006-01-02"

	tests := []struct {
		name    string
		mutate  func(in *ModificationInput)
		wantErr bool
	}{
		{"valid modification", func(in *ModificationInput) {}, false},
		{"cost is optional", func(in *ModificationInput) { in.Cost = nil }, false},
		{"zero cost is valid", func(in *ModificationInput) { in.Cost = floatPtr(0) }, false},
		{"today is valid", func(in *ModificationInput) { in.Date = time.Now().Format(layout) }, false},
		{"negative cost", func(in *ModificationInput) { in.Cost = floatPtr(-5) }, true},
		{"empty title", func(in *ModificationInput) { in.Title = "" }, true},
		{"whitespace-only title", func(in *ModificationInput) { in.Title = "  " }, true},
		{"invalid category", func(in *ModificationInput) { in.Category = "magic" }, true},
		{"empty category", func(in *ModificationInput) { in.Category = "" }, true},
		{"wrong date format", func(in *ModificationInput) { in.Date = "10/05/2024" }, true},
		{"impossible date", func(in *ModificationInput) { in.Date = "2024-02-31" }, true},
		{"empty date", func(in *ModificationInput) { in.Date = "" }, true},
		{"date in the future", func(in *ModificationInput) { in.Date = time.Now().AddDate(0, 0, 2).Format(layout) }, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := validModificationInput()
			tt.mutate(&in)

			_, err := validateModification(in)

			if (err != nil) != tt.wantErr {
				t.Fatalf("validateModification() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && !errors.Is(err, ErrValidation) {
				t.Errorf("error should wrap ErrValidation, got %v", err)
			}
		})
	}
}

func TestValidateModificationReturnsParsedDate(t *testing.T) {
	date, err := validateModification(validModificationInput())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if date.Year() != 2024 || date.Month() != time.May || date.Day() != 10 {
		t.Errorf("parsed date = %v, want 2024-05-10", date)
	}
}
