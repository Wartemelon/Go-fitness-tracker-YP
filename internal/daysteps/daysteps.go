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
	dataSlice := strings.Split(data, ",")
	if len(dataSlice) != 2 {
		log.Println("invalid format of data")
		return 0, 0, fmt.Errorf("invalid format of data")
	}

	stepsCount, err := strconv.ParseInt(dataSlice[0], 10, 0)
	if err != nil {
		log.Println(err)
		return 0, 0, err
	}

	if stepsCount <= 0 {
		log.Println("number of steps is less or equal than 0")
		return 0, 0, fmt.Errorf("number of steps is less or equal than 0")
	}

	duration, err := time.ParseDuration(dataSlice[1])
	if err != nil {
		log.Println(err)
		return 0, 0, err
	}
	if duration <= 0 {
		log.Println("duration <= 0")
		return 0, 0, fmt.Errorf("duration <= 0")
	}

	return int(stepsCount), duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	stepsCount, duration, err := parsePackage(data)
	if err != nil {
		fmt.Println(err)
		return ""
	}

	if stepsCount <= 0 {
		return ""
	}

	distanceM := float64(stepsCount) * stepLength
	distanceKm := distanceM / mInKm
	
	calories, err := spentcalories.WalkingSpentCalories(stepsCount, weight, height, duration)
	if err != nil {
		fmt.Println(err)
		return ""
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", stepsCount, distanceKm, calories)
}
