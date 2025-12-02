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
	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return 0, "", 0, err
	}
	return steps, parts[1], duration, nil
}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	lenStepUser := height * stepLengthCoefficient
	allStep := float64(steps) * lenStepUser
	dist := allStep / mInKm
	return dist
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
		return 0
	}
	dist := distance(steps, height)
	averageSpeed := dist / duration.Hours()
	return averageSpeed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, trainingType, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	var distance float64
	var meanSpeed float64
	var calories float64

	switch trainingType {
	case "бег":
		distance = distance(steps, height)
		meanSpeed = meanSpeed(steps, height, duration)
		calories, err = RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
	case "ходьба":
		distance = distance(steps, height)
		meanSpeed = meanSpeed(steps, height, duration)
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
	default:
		return "", fmt.Errorf("Неизвестный тип тренировки")
	}

	resultString := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f",
		trainingType, duration.Hours(), distance, meanSpeed, calories)
	return resultString, nil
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
		return 0, fmt.Errorf("Отрицательный рост")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("отрицательная продолжительность")
	}
	speed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	userOne := weight * speed * durationInMinutes
	resultCalories := userOne / minInH
	return resultCalories, nil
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
		return 0, fmt.Errorf("Отрицательный рост")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("отрицательная продолжительность")
	}
	speed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	userOne := weight * speed * durationInMinutes
	resultCalories := userOne / minInH
	result := resultCalories * walkingCaloriesCoefficient
	return result, nil
}
