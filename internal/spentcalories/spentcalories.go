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
	dataSlice := strings.Split(data, ",")
	if len(dataSlice) != 3 {
		return 0, "", 0, fmt.Errorf("invalid format of data")
	}

	stepsCount, err := strconv.ParseInt(dataSlice[0], 10, 0)
	if err != nil {
		return 0, "", 0, err
	}
	if stepsCount <= 0 {
		return 0, "", 0, fmt.Errorf("number of steps is less or equal than 0")
	}

	duration, err := time.ParseDuration(dataSlice[2])
	if err != nil {
		return 0, "", 0, err
	}
	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("duration <= 0")
	}

	return int(stepsCount), dataSlice[1], duration, nil
}

func distance(steps int, height float64) float64 {
	stepLen := height * stepLengthCoefficient
	return float64(steps) * stepLen / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}

	distance := distance(steps, height)
	return distance / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	stepsCount, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
	}

	distance := distance(stepsCount, height)
	meanSpeed := meanSpeed(stepsCount, height, duration)
	var calories float64

	switch activity {
	case "Бег":
		calories, err = RunningSpentCalories(stepsCount, weight, height, duration)
		if err != nil {
			log.Println(err)
		}
	case "Ходьба": 
		calories, err = WalkingSpentCalories(stepsCount, weight, height, duration)
		if err != nil {
			log.Println(err)
		}
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activity, float64(duration.Hours()), distance, meanSpeed, calories), nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if weight <= 0 || height <= 0 {
		return 0, fmt.Errorf("invalid parameters of weight or height")
	}
	if steps <= 0 {
		return 0, fmt.Errorf("number of steps is less or equal than 0")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("duration <= 0")
	}

	meanSpeed := meanSpeed(steps, height, duration)
	calories := (weight * meanSpeed * duration.Minutes()) / minInH
	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if weight <= 0 || height <= 0 {
		return 0, fmt.Errorf("invalid parameters of weight or height")
	}
	if steps <= 0 {
		return 0, fmt.Errorf("number of steps is less or equal than 0")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("duration <= 0")
	}

	meanSpeed := meanSpeed(steps, height, duration)
	calories := ( (weight * meanSpeed * duration.Minutes()) / minInH ) * walkingCaloriesCoefficient
	return calories, nil
}
