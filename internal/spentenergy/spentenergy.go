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

// WalkingSpentCalories расчет калл. пользователя при ходьбе
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if weight <= 0 || height <= 0 {
		return 0, errors.New("Ошибка: параметры рост или вес заданы неверно")
	}
	if steps <= 0 {
		return 0, errors.New("Ошибка: параметр шаги задан неверно")
	}
	if duration <= 0 {
		return 0, errors.New("Ошибка: параметр длительность задан неверно")
	}
	return ((weight * MeanSpeed(steps, height, duration) * duration.Minutes()) / minInH) * walkingCaloriesCoefficient, nil
}

// RunningSpentCalories расчет калл. пользователя при беге
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if weight <= 0 || height <= 0 {
		return 0, errors.New("Ошибка: параметры рост или вес заданы неверно")
	}
	if steps <= 0 {
		return 0, errors.New("Ошибка: параметр шаги задан неверно")
	}
	if duration <= 0 {
		return 0, errors.New("Ошибка: параметр длительность задан неверно")
	}
	return (weight * MeanSpeed(steps, height, duration) * duration.Minutes()) / minInH, nil
}

// MeanSpeed средняя скорость пользователя
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 || steps <= 0 {
		return 0
	}
	return Distance(steps, height) / duration.Hours()
}

// Distance расчет дистанции
func Distance(steps int, height float64) float64 {
	return (float64(steps) * stepLengthCoefficient * height) / mInKm
}
