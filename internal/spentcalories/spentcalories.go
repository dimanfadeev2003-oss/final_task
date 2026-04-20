package spentcalories

import (
	"errors"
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

// Количество шагов, вид активности, продолжительность активности в одной строке.
// На вывод вышеперечисленное, но уже разделенное.
func parseTraining(data string) (int, string, time.Duration, error) {
	// TODO: реализовать функцию
	ss := strings.Split(data, ",")
	if len(ss) != 3 {
		return 0, "", 0, errors.New("error")
	}
	shag, err := strconv.Atoi(ss[0])
	if err != nil {
		return 0, "", 0, errors.New("error")
	}
	if shag <= 0 {
		return 0, "", 0, errors.New("invalid steps value")
	}
	times, err := time.ParseDuration(ss[2])
	if err != nil {
		return 0, "", 0, errors.New("error")
	}
	if times <= 0 {
		return 0, "", 0, errors.New("invalid duration value")
	}
	return shag, ss[1], times, nil
}

// Количество шагов и рост пользователя.
// На вывод дистанция.
func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	stepLength := height * stepLengthCoefficient
	shag := float64(steps) * stepLength
	distance := shag / mInKm
	return distance
}

// Количество шагов, рост пользователя и продолжительность активности.
// На вывод средняя скорость.
func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
		return 0
	}
	distance := distance(steps, height)
	speed := distance / duration.Hours()
	return speed
}

// Количество шагов, вид активности и продолжительность активности в одной строке, вес (кг) и рост (м) пользователя.
// На вывод строка с информацией о тренировке.
func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию
	var strStep string
	var strRunning string
	shag, activity, typeActivity, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	switch activity {
	case "Ходьба":
		distanceStep := distance(shag, height)
		speedStep := meanSpeed(shag, height, typeActivity)
		caloriesStep, err := WalkingSpentCalories(shag, weight, height, typeActivity)
		if err != nil {
			return "", errors.New("error")
		}
		strStep = "Тип тренировки: " + activity + "\n" +
			"Длительность: " + strconv.FormatFloat((typeActivity.Hours()), 'f', 2, 64) + " ч." + "\n" +
			"Дистанция: " + strconv.FormatFloat(float64(distanceStep), 'f', 2, 64) + " км." + "\n" +
			"Скорость: " + strconv.FormatFloat(float64(speedStep), 'f', 2, 64) + " км/ч" + "\n" +
			"Сожгли калорий: " + strconv.FormatFloat(float64(caloriesStep), 'f', 2, 64) + "\n"
		return strStep, nil
	case "Бег":
		distanceRunning := distance(shag, height)
		speedRunning := meanSpeed(shag, height, typeActivity)
		caloriesRunning, err := RunningSpentCalories(shag, weight, height, typeActivity)
		if err != nil {
			return "", errors.New("error")
		}
		strRunning = "Тип тренировки: " + activity + "\n" +
			"Длительность: " + strconv.FormatFloat((typeActivity.Hours()), 'f', 2, 64) + " ч." + "\n" +
			"Дистанция: " + strconv.FormatFloat(float64(distanceRunning), 'f', 2, 64) + " км." + "\n" +
			"Скорость: " + strconv.FormatFloat(float64(speedRunning), 'f', 2, 64) + " км/ч" + "\n" +
			"Сожгли калорий: " + strconv.FormatFloat(float64(caloriesRunning), 'f', 2, 64) + "\n"
		return strRunning, nil
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
}

// Количество шагов, вес(кг) и рост(м) пользоватля и продолжительность бега.
// На вывод количество потраченных калорий при беге.
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("error")
	}
	speed := meanSpeed(steps, height, duration)
	calories := weight * speed * duration.Minutes() / minInH
	return calories, nil
}

// Количество шагов, вес(кг) и рост(м) пользоватля и продолжительность ходьбы.
// На вывод количество потраченных калорий при ходьбе.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("error")
	}
	speed := meanSpeed(steps, height, duration)
	calories := (weight * speed * duration.Minutes()) / minInH
	caloriesShag := calories * walkingCaloriesCoefficient
	return caloriesShag, nil
}
