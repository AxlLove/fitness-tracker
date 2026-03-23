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
	// lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	const expParts = 3
	parts := strings.Split(data, ",")

	if len(parts) != expParts {
		return 0, "", 0, fmt.Errorf("invalid input format: expected %d segments, got %d", expParts, len(parts))
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", 0, fmt.Errorf("parse steps: %w", err)
	}

	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("steps must be positive, got %d", steps)
	}

	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return 0, "", 0, fmt.Errorf("parse duration: %w", err)
	}
	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("duration must be positive, got %d", duration)
	}

	action := parts[1]

	return steps, action, duration, nil
}

func distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient

	return (stepLength * float64(steps)) / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}

	distance := distance(steps, height)

	return distance / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	var spentCalories float64
	var result string
	steps, action, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", fmt.Errorf("parse data err: %w", err)
	}
	switch strings.ToLower(action) {
	case "ходьба":
		spentCalories, err = WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return result, fmt.Errorf("error calculate waking spent calories: %w", err)
		}
	case "бег":
		spentCalories, err = RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			return result, fmt.Errorf("error calculate running spent calories: %w", err)
		}
	default:
		return result, fmt.Errorf("неизвестный тип тренировки")
	}

	distance := distance(steps, height)
	meanSpeed := meanSpeed(steps, height, duration)

	result = fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", action, duration.Hours(), distance, meanSpeed, spentCalories)

	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return .0, fmt.Errorf("steps must be positive, got %d", steps)
	}

	if weight <= .0 {
		return .0, fmt.Errorf("weight must be positive, got: \n (weight: %.2f)", weight)
	}

	if height <= 0 {
		return .0, fmt.Errorf("height must be positive, got: (height: %.2f)", height)
	}

	if duration <= 0 {
		return .0, fmt.Errorf("duration must be positive, got %d", duration)
	}

	meanSpeed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()

	return (weight * meanSpeed * durationInMinutes) / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	runningSpentCalories, err := RunningSpentCalories(steps, weight, height, duration)
	if err != nil {
		return .0, fmt.Errorf("error calculate in running spent calories: %w", err)
	}

	return runningSpentCalories * walkingCaloriesCoefficient, nil
}
