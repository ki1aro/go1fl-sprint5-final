package spentenergy

import (
	"fmt"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0.0, fmt.Errorf("количество шагов не может быть меньше 0")
	}
	if weight <= 0 {
		return 0.0, fmt.Errorf("вес не может быть меньше 0")
	}
	if height <= 0 {
		return 0.0, fmt.Errorf("рост не может быть меньше 0")
	}
	if duration <= 0 {
		return 0.0, fmt.Errorf("время не может быть меньше 0")
	}

	avertageSpeed := MeanSpeed(steps, height, duration)
	minutsDuration := duration.Minutes()
	result := (weight * avertageSpeed * minutsDuration) / minInH

	return result * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0.0, fmt.Errorf("количество шагов не может быть меньше 0")
	}
	if weight <= 0 {
		return 0.0, fmt.Errorf("вес не может быть меньше 0")
	}
	if height <= 0 {
		return 0.0, fmt.Errorf("рост не может быть меньше 0")
	}
	if duration <= 0 {
		return 0.0, fmt.Errorf("время не может быть меньше 0")
	}

	avertageSpeed := MeanSpeed(steps, height, duration)
	minutsDuration := duration.Minutes()
	result := weight * avertageSpeed * minutsDuration

	return result / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 || duration <= 0 {
		return 0
	}
	hoursDuration := duration.Hours()

	return Distance(steps, height) / hoursDuration
}

func Distance(steps int, height float64) float64 {
	lengthStep := height * stepLengthCoefficient
	distance := float64(steps) * lengthStep

	return distance / mInKm
}
