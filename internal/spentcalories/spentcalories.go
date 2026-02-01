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
	//заполняем слайс
	parts := strings.Split(data, ",")

	//проверяем длину слайса, должно быть 3(количество шагов, вид активности и время)
	if len(parts) != 3 {
		return 0, "", 0, fmt.Errorf("неверный формат строки, должно быть: 'шаги,вид активности, продолжительность' в формате '3456,Ходьба,3h00m'")
	}

	//переводим строку с шагами в число
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", 0, fmt.Errorf("ошибка преобразования количества шагов: %v", err)
	}

	//проверяем шаги, долбжно быть не меньше 0
	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("шагов должно быть больше 0, текущие шаги: %d", steps)
	}

	//переводим строку с продолжительностью в число
	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return 0, "", 0, fmt.Errorf("ошибка преобразования продолжительности: %v", err)
	}
	//проверяем продолжительность,должно быть больше 0
	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("продолжительность должно быть больше 0, текущее значение: %d", duration)
	}

	//возвращяем после проверок шаги, длительность и nil ошибку
	return steps, parts[1], duration, nil
}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию

	//Расичтываем длину шага
	stepLenght := height * stepLengthCoefficient

	//вычесляем дистанцию и преводим в км
	distanceKm := (float64(steps) * stepLenght) / float64(mInKm)

	return distanceKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию

	//проверяем время, время должно быть больше 0
	if duration <= 0 {
		return 0
	}

	//расчитываем дистанцию
	dist := distance(steps, height)

	//перобразем время в часы
	hours := duration.Hours()

	//расчитывем и возвращаем среднюю скорость
	return dist / hours
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию

	//Получаем данные с parseTraining() возвращаем пустую строку в случае ошибки
	steps, activityType, duration, err := parseTraining(data)
	if err != nil {
		log.Println("Ошибка преобразавания", err)
		return "", err
	}

	//определяем тип тренеровки и и вычесляем параметры
	var distanceKm, speedKmph, calories float64

	switch activityType {
	case "Бег":
		distanceKm = distance(steps, height)
		speedKmph = meanSpeed(steps, height, duration)
		calories, err = RunningSpentCalories(steps, weight, height, duration)

	case "Ходьба":
		distanceKm = distance(steps, height)
		speedKmph = meanSpeed(steps, height, duration)
		calories, err = WalkingSpentCalories(steps, weight, height, duration)

	default:
		err := fmt.Errorf("неизвестный тип тренировкиж %s", activityType)
		return "", err
	}

	// 5. Форматируем время в часах с двумя знаками после запятой
	durationHours := duration.Hours()

	// 6. Форматируем результат
	result := fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		activityType,
		durationHours,
		distanceKm,
		speedKmph,
		calories,
	)

	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию

	// Количество шагов должно быть положительным
	if steps <= 0 {
		return 0, fmt.Errorf("количество шагов должно быть положительным: %d", steps)
	}

	// Вес должен быть положительным
	if weight <= 0 {
		return 0, fmt.Errorf("вес должен быть положительным: %.2f", weight)
	}

	// Продолжительность должна быть положительной
	if duration <= 0 {
		return 0, fmt.Errorf("продолжительность должна быть положительной: %v", duration)
	}

	// Рассчитываем среднюю скорость
	speed := meanSpeed(steps, height, duration)

	// Проверяем, что скорость больше 0
	if speed <= 0 {
		return 0, fmt.Errorf("некорректная скорость: %.2f км/ч", speed)
	}

	// Переводим продолжительность в минуты
	durationMinutes := duration.Minutes()

	// Рассчитываем количество калорий
	calories := (weight * speed * durationMinutes) / float64(minInH)

	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию

	// Количество шагов должно быть положительным
	if steps <= 0 {
		return 0, fmt.Errorf("количество шагов должно быть положительным: %d", steps)
	}

	// Вес должен быть положительным
	if weight <= 0 {
		return 0, fmt.Errorf("вес должен быть положительным: %.2f", weight)
	}

	// Рост должен быть положительным
	if height <= 0 {
		return 0, fmt.Errorf("рост должен быть положительным: %.2f", height)
	}

	// Продолжительность должна быть положительной
	if duration <= 0 {
		return 0, fmt.Errorf("продолжительность должна быть положительной: %v", duration)
	}

	// Рассчитываем среднюю скорость
	speed := meanSpeed(steps, height, duration)

	// Проверяем, что скорость больше 0
	if speed <= 0 {
		return 0, fmt.Errorf("некорректная скорость: %.2f км/ч", speed)
	}

	// Переводим продолжительность в минуты
	durationMinutes := duration.Minutes()

	// Рассчитываем количество калорий
	calories := (weight * speed * durationMinutes) / float64(minInH) * walkingCaloriesCoefficient

	return calories, nil
}
