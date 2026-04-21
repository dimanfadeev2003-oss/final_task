package daysteps

import (
	"errors"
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

// Количество шагов и время прогулки в одной строке.
// На вывод количество шагов и время прогулки.
func parsePackage(data string) (int, time.Duration, error) {
	// TODO: реализовать функцию
	dataSl := strings.Split(data, ",")
	if len(dataSl) != 2 {
		return 0, 0, errors.New("Слайс должен содержать 2 строки")
	}
	shag, err := strconv.Atoi(dataSl[0])
	if err != nil {
		return 0, 0, err
	}
	if shag <= 0 {
		return 0, 0, errors.New("Шагов не может быть 0 или меньше 0")
	}
	times, err := time.ParseDuration(dataSl[1])
	if err != nil {
		return 0, 0, err
	}
	if times <= 0 {
		return 0, 0, errors.New("Время не может быть 0 или меньше 0")
	}
	return shag, times, nil
}

// Количество шагов и продолжительность прогулки, вес пользователя (кг), рост пользователя (м).
// На вывод количество шагов, дистанция и соженные калории в одной строке.
func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
	shag, times, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	if shag <= 0 {
		return ""
	}
	if times <= 0 {
		return ""
	}
	quantityShag := float64(shag) * stepLength
	km := quantityShag / mInKm
	quantityCalories, err := spentcalories.WalkingSpentCalories(shag, weight, height, times)
	s := "Количество шагов: " + strconv.Itoa(shag) + "." + "\n" +
		"Дистанция составила " + strconv.FormatFloat(float64(km), 'f', 2, 64) + " км." + "\n" +
		"Вы сожгли " + strconv.FormatFloat(float64(quantityCalories), 'f', 2, 64) + " ккал." + "\n"
	return s
}
