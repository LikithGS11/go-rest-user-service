package service

import (
	"testing"
	"time"
)

func TestCalculateAge(t *testing.T) {
	tests := []struct {
		name     string
		dob      time.Time
		expected int
	}{
		{
			name:     "person born 30 years ago before birthday this year",
			dob:      time.Date(1994, 6, 15, 0, 0, 0, 0, time.UTC),
			expected: 30,
		},
		{
			name:     "person born 25 years ago after birthday this year",
			dob:      time.Date(1999, 1, 1, 0, 0, 0, 0, time.UTC),
			expected: 25,
		},
		{
			name:     "person born today 20 years ago",
			dob:      time.Date(time.Now().Year()-20, time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, time.UTC),
			expected: 20,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			age := CalculateAge(tt.dob)
			if age != tt.expected {
				t.Errorf("CalculateAge(%v) = %d, want %d", tt.dob, age, tt.expected)
			}
		})
	}
}
