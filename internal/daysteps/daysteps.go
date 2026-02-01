package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"log" 
	//"github.com/golang/protobuf/ptypes/duration"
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
	//заполняем слайс 
	parts := strings.Split(data, ",")

	//проверяем длину слайса, должно быть 2(количество шагов и время)
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("неверный формат строки, должно быть 'шаги,продолжительность' в формате 678,0h50m")
	}
	
	//переводим строку с шагами в число
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, fmt.Errorf("ошибка преобразования количества шагов: %v", err)
	}

	//проверяем шаги, долбжно быть не меньше 0
	if steps <= 0 {
		return 0, 0, fmt.Errorf("шагов должно быть больше 0, текущие шаги: %d", steps)
	}

	//переводим строку с продолжительностью в число
	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return 0, 0, fmt.Errorf("ошибка преобразования продолжительности: %v", err)
	}
	//проверяем продолжительность,должно быть больше 0
	if duration <= 0{
		return 0, 0, fmt.Errorf("продолжительность должно быть больше 0, текущее значение: %v", duration )
	}

	//возвращяем после проверок шаги, длительность и nil ошибку
	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию

	//Получаем данные с parsePackage() возвращаем пустую строку  случае ошибки
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	//проверяем шаги, должно быть не меньше 0
	if steps <=0 {
		fmt.Println("ошибка: количество шагов должно быть больше 0")
		return ""
	}
	
	//вычесляем дистанцию и преводим в км
	distanceKm := (float64(steps) * stepLength)/float64(mInKm)

	//расчет колорий
	caloriesOnWalk,err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		fmt.Println(err)
    return ""
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", 
        steps, distanceKm, caloriesOnWalk)	
	
	
	
	
	
	



	

}
