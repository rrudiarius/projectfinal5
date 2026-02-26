package spentenergy

import (
	"errors"
	"time"
)

const (
	stepLengthCoefficient      = 0.45
	mInKm                      = 1000
	minInH                     = 60
	walkingCaloriesCoefficient = 0.5
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("количество шагов должно быть положительным")
	}
	if weight <= 0 {
		return 0, errors.New("вес должен быть положительным")
	}
	if height <= 0 {
		return 0, errors.New("рост должен быть положительным")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность должна быть положительной")
	}

	avgSpeed := MeanSpeed(steps, height, duration)
	calories := (weight * avgSpeed * duration.Minutes()) / minInH
	caloriesWalking := calories * walkingCaloriesCoefficient

	return caloriesWalking, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("количество шагов должно быть положительным")
	}
	if weight <= 0 {
		return 0, errors.New("вес должен быть положительным")
	}
	if height <= 0 {
		return 0, errors.New("рост должен быть положительным")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность должна быть положительной")
	}

	avgSpeed := MeanSpeed(steps, height, duration)
	calories := (weight * avgSpeed * duration.Minutes()) / minInH

	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 || duration <= 0 {
		return 0
	}

	distance := Distance(steps, height)
	avgSpeed := distance / duration.Hours()

	return avgSpeed
}

func Distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	distanceInMeters := float64(steps) * stepLength
	distanceInKm := distanceInMeters / mInKm

	return distanceInKm
}
