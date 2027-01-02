package services

import (
	"errors"
	"testing"
	"time"
)

func rfc3339In(d time.Duration) string {
	return time.Now().Add(d).UTC().Format(time.RFC3339)
}

func validMeetInput() MeetInput {
	return MeetInput{
		Title:    "Spring Meet",
		City:     "Iasi",
		Location: "Palas parking",
		StartsAt: rfc3339In(48 * time.Hour),
		EndsAt:   rfc3339In(52 * time.Hour),
		Capacity: 50,
	}
}

func TestValidateMeet(t *testing.T) {
	tests := []struct {
		name          string
		requireFuture bool
		mutate        func(in *MeetInput)
		wantErr       bool
	}{
		{"valid meet", true, func(in *MeetInput) {}, false},
		{"empty title", true, func(in *MeetInput) { in.Title = "" }, true},
		{"empty city", true, func(in *MeetInput) { in.City = "" }, true},
		{"whitespace-only location", true, func(in *MeetInput) { in.Location = "  " }, true},
		{"capacity zero", true, func(in *MeetInput) { in.Capacity = 0 }, true},
		{"capacity at limit", true, func(in *MeetInput) { in.Capacity = MaxMeetCapacity }, false},
		{"capacity over limit", true, func(in *MeetInput) { in.Capacity = MaxMeetCapacity + 1 }, true},
		{"invalid starts_at format", true, func(in *MeetInput) { in.StartsAt = "tomorrow" }, true},
		{"date without time is rejected", true, func(in *MeetInput) { in.EndsAt = "2027-09-12" }, true},
		{"ends before it starts", true, func(in *MeetInput) { in.EndsAt = rfc3339In(24 * time.Hour) }, true},
		{"ends exactly when it starts", true, func(in *MeetInput) { in.EndsAt = in.StartsAt }, true},
		{"starts in the past on create", true, func(in *MeetInput) {
			in.StartsAt = rfc3339In(-48 * time.Hour)
			in.EndsAt = rfc3339In(-44 * time.Hour)
		}, true},
		{"starts in the past on update", false, func(in *MeetInput) {
			in.StartsAt = rfc3339In(-48 * time.Hour)
			in.EndsAt = rfc3339In(-44 * time.Hour)
		}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := validMeetInput()
			tt.mutate(&in)

			_, _, err := validateMeet(in, tt.requireFuture)

			if (err != nil) != tt.wantErr {
				t.Fatalf("validateMeet() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && !errors.Is(err, ErrValidation) {
				t.Errorf("error should wrap ErrValidation, got %v", err)
			}
		})
	}
}
