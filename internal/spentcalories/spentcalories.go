package spentcalories

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	// TODO: реализовать функцию
	parts := strings.Split(data, ",")
	if len(parts) != 3 {
		return 0, "", 0, fmt.Errorf("неккоректный формат")
	}
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", 0, err
	}
	durationOfActivity, err := time.ParseDuration(parts[2])
	if err != nil {
		return 0, "", 0, err
	}
	return steps, parts[1], durationOfActivity, nil
}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	lenStepUser := height * stepLengthCoefficient
	return float64(steps) * lenStepUser / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
		return 0
	}
	dist := distance(steps, height)
	return dist / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, trainingType, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	var dist float64
	var averageSpeed float64
	var calories float64

	switch trainingType {
	case "бег":
		dist := distance(steps, height)
		averageSpeed = meanSpeed(steps, height, duration)
		calories, err = RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		result := fmt.Sprintf("Тип тренировки: Бег\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			duration.Hours(), dist, averageSpeed, calories)
		return result, nil
	case "ходьба":
		dist = distance(steps, height)
		averageSpeed = meanSpeed(steps, height, duration)
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		result := fmt.Sprintf("Тип тренировки: Бег\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			duration.Hours(), dist, averageSpeed, calories)
		return result, nil
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, fmt.Errorf("отрицательное кол-во шагов")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("отрицательный вес")
	}
	if height <= 0 {
		return 0, fmt.Errorf("отрицательный рост")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("отрицательная продолжительность")
	}
	averageSpeed := meanSpeed(steps, height, duration)
	calorise := weight * averageSpeed * duration.Minutes() / minInH
	return calorise, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, fmt.Errorf("отрицательное кол-во шагов")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("отрицательный вес")
	}
	if height <= 0 {
		return 0, fmt.Errorf("отрицательный рост")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("отрицательная продолжительность")
	}
	averageSpeed := meanSpeed(steps, height, duration)

	calories := weight * averageSpeed * duration.Minutes() / minInH

	return calories * walkingCaloriesCoefficient, nil
}
