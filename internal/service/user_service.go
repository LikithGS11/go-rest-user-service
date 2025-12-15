package service

import (
	"time"
)

func CalculateAge(dob time.Time) int {
	now := time.Now()
	age := now.Year() - dob.Year()

	anniversary := dob.AddDate(age, 0, 0)
	if now.Before(anniversary) {
		age--
	}

	return age
}
