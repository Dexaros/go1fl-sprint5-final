// Пакет spentenergy предоставляет функционал для расчета физической активности.
// Необходим для централизации вычислений, связанных с физической активностью.
package spentenergy

import (
	"fmt"
	"time"
)

const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

// Позволяет рассчитать энергозатраты при ходьбе.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("неверные входные данные")
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	res := (weight * meanSpeed * durationInMinutes) / minInH
	res *= walkingCaloriesCoefficient

	return res, nil
}

// Позволяет рассчитать энергозатраты при беге.
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("неверные входные данные")
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	res := (weight * meanSpeed * durationInMinutes) / minInH

	return res, nil
}

// Вычисляет среднюю скорость движения.
// Нужна при анализе эффективности тренировки и расчета калорий.
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 || height <= 0 || duration <= 0 {
		return 0
	}

	dist := Distance(steps, height)
	av := dist / float64(duration.Hours())

	return av
}

// Рассчитывает пройденную дистанцию на основе шагов и роста.
// Преобразование шагов в километры.
func Distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	res := (float64(steps) * stepLength) / float64(mInKm)

	return res
}
