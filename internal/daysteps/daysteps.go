package daysteps

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	const expParts = 2
	parts := strings.Split(data, ",")

	if len(parts) != expParts {
		return 0, 0, fmt.Errorf("invalid input format: expected %d segments, got %d", expParts, len(parts))
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, fmt.Errorf("parse steps: %w", err)
	}

	if steps <= 0 {
		return 0, 0, fmt.Errorf("steps must be positive, got %d", steps)
	}

	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return 0, 0, fmt.Errorf("parse duration: %w", err)
	}
	if duration <= 0 {
		return 0, 0, fmt.Errorf("duration must be positive, got %d", duration)
	}

	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}

	distance := (float64(steps) * stepLength) / mInKm

	cal, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		// fmt.Println(err)
		log.Println(err)
		return ""
	}

	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distance, cal)

	return result
}
