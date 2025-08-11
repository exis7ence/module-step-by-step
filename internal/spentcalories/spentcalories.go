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
	separation := strings.Split(data, ",")
	if len(separation) != 3 {
		return 0, "", 0, fmt.Errorf("неверный формат строки")
	}

	amount, err := strconv.Atoi(separation[0])
	if err != nil || amount <= 0 {
		return 0, "", 0, fmt.Errorf("ошибка парсинга числа: %w", err)
	}

	duration, err := time.ParseDuration(separation[2])
	if err != nil {
		return 0, "", 0, fmt.Errorf("ошибка парсинга длительности: %w", err)
	}

	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("некорректная длительность: %v", duration)
	}

	return amount, separation[1], duration, nil
}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	stepLength := height * stepLengthCoefficient
	allStepLength := stepLength * float64(steps)
	return allStepLength / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
		return 0
	}
	distance := distance(steps, height)
	hours := duration.Hours()
	return distance / hours

}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	distance := distance(steps, height)
	avarageSpeed := meanSpeed(steps, height, duration)

	var calories float64
	switch strings.ToLower(activity) {
	case "бег":
		calories, err = RunningSpentCalories(steps, weight, height, duration)
	case "ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки: %s", activity)
	}

	if err != nil {
		return "", err
	}

	rows := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activity, duration.Hours(), distance, avarageSpeed, calories)

	return rows, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("неверные данные")
	}

	averageSpeed := meanSpeed(steps, height, duration)
	minutes := duration.Minutes()

	calories := (weight * averageSpeed * minutes) / minInH
	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("неверные данные")
	}

	averageSpeed := meanSpeed(steps, height, duration)
	minutes := duration.Minutes()

	calories := (weight * averageSpeed * minutes) / minInH
	return calories * walkingCaloriesCoefficient, nil
}
