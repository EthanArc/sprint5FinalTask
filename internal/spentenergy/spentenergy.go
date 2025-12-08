package spentenergy

import (
	"errors"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	// 1. Functional - logical control
	if steps <= 0 {
		return 0, errors.New("количество шагов должно быть больше нуля")
	}
	if weight <= 0 {
		return 0, errors.New("вес должен быть больше нуля")
	}
	if height <= 0 {
		return 0, errors.New("рост должен быть больше нуля")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность должна быть больше нуля")
	}

	speedAvr := MeanSpeed(steps, height, duration) // 2. Calc average speed
	if speedAvr <= 0 {
		return 0, errors.New("невозможно рассчитать скорость, проверьте параметры")
	}

	durMin := duration.Minutes() // Get duration in minutes

	calRun := (weight * speedAvr * durMin) / minInH // 3. Cal calories

	return calRun, nil

}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию

	calRun, err := RunningSpentCalories(steps, weight, height, duration) // Calc calories per walk
	if err != nil {
		return 0, err
	}

	calWalk := calRun * walkingCaloriesCoefficient // Correction by coef

	return calWalk, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {

	// 1. Functional-logical control
	if steps <= 0 || height <= 0 || duration <= 0 {
		return 0
	}

	// 2. Calc distance (kilometrs)
	distanceWalkedKiloMet := Distance(steps, height)
	if distanceWalkedKiloMet <= 0 { // Check that distance is positive
		return 0
	}

	// 3. Calc average speed (kilometers per hour)
	averSpeedKmH := distanceWalkedKiloMet / duration.Hours()

	return averSpeedKmH

}

func Distance(steps int, height float64) float64 {

	// 0. Functional-logical control
	if steps <= 0 || height <= 0 {
		return 0
	}

	// 1. Calc the length of a step (meters)
	stepLengthMet := height * stepLengthCoefficient

	// 2. Find distance walked (meters)
	distanceWalkedMet := float64(steps) * stepLengthMet

	// 2. Find distance walked (kilometers)
	distanceWalkedKiloMet := distanceWalkedMet / mInKm

	return distanceWalkedKiloMet
}
