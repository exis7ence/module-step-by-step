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
	// TODO: реализовать функцию
	separation := strings.Split(data, ",")
	if len(separation) != 2 {
		return 0, 0, fmt.Errorf("неверный формат строки")
	}

	amount, err := strconv.Atoi(separation[0])
	if err != nil || amount <= 0 {
		return 0, 0, fmt.Errorf("ошибка парсинга числа: %w", err)
	}

	duration, err := time.ParseDuration(separation[1])
	if err != nil {
		return 0, 0, fmt.Errorf("ошибка парсинга длительности: %w", err)
	}

	if duration <= 0 {
		return 0, 0, fmt.Errorf("некорректная длительность: %v", duration)
	}

	return amount, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
	amount, duration, err := parsePackage(data)
	if err != nil {
		log.Println("ошибка:", err)
		return ""
	}

	if amount <= 0 {
		return ""
	}

	distanceM := stepLength * float64(amount)
	distanceKm := distanceM / mInKm

	calories, err := spentcalories.WalkingSpentCalories(amount, weight, height, duration)
	if err != nil {
		fmt.Println("ошибка:", err)
		return ""
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", amount, distanceKm, calories)
}
