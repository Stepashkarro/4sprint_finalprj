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
	// для ревьюера: меня смущает, что в функциях пакета daysteps у нас есть средняя длина шага, как и тут,
	// но в функциях в этом пакете мы считаем длину шага на основе роста, а средняя длина нам не нужна
	// почему тогда в том пакете берётся среднее значение, и зачем здесь константа lenStep, если не используем её...
	//lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	dataSlice := strings.Split(data, ",")

	if len(dataSlice) != 3 {
		return 0, "", 0, fmt.Errorf("некорректные данные, количество элементов должно быть == 3")
	}

	steps, err := strconv.Atoi(dataSlice[0])
	if err != nil {
		return 0, "", 0, err
	}
	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("количество шагов не может быть <= 0")
	}

	duration, err := time.ParseDuration(dataSlice[2])
	if err != nil {
		return 0, "", 0, err
	}
	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("продолжительность не может быть <= 0")
	}

	return steps, dataSlice[1], duration, nil
}

func distance(steps int, height float64) float64 {
	if steps <= 0 {
		return 0
	}

	if height <= 0 {
		return 0
	}

	stepLength := height * stepLengthCoefficient
	return (float64(steps) * stepLength) / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 {
		return 0
	}

	if duration <= 0 {
		return 0
	}

	if height <= 0 {
		return 0
	}

	distance := distance(steps, height)
	return distance / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, types, duration, err := parseTraining(data)
	if err != nil {
		// нужен ли здесь вывод в лог? Ведь если parseTraining() вернула не верные значения, дальше нет смысла проводить вычисления
		// и получается, что выводим в лог значение ошибки, потом возвращаем в родительскую функцию main() ошибку, а она обрабатывает её
		// и ещё раз там выводит в лог с текстом "не получилось получить информацию о тренировке", или лучше оставить, чтоб больше информирования было?
		log.Println(err)
		return "", err
	}

	if weight <= 0 || height <= 0 {
		return "", fmt.Errorf("вес и/или рост не может быть <= 0")
	}

	distance := distance(steps, height)
	meanSpeed := meanSpeed(steps, height, duration)

	if distance == 0 || meanSpeed == 0 {
		return "", fmt.Errorf("некорретные данные, один из элементов == 0")
	}

	var calories float64

	switch types {
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", types, float64(duration.Minutes()/minInH), distance, meanSpeed, calories), nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("количество шагов не может быть <= 0")
	}

	if duration <= 0 {
		return 0, fmt.Errorf("продолжительность не может быть <= 0")
	}

	if weight <= 0 || height <= 0 {
		return 0, fmt.Errorf("вес и/или рост не может быть <= 0")
	}

	meanSpeed := meanSpeed(steps, height, duration)
	return (weight * meanSpeed * float64(duration.Minutes())) / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("количество шагов не может быть <= 0")
	}

	if duration <= 0 {
		return 0, fmt.Errorf("продолжительность не может быть <= 0")
	}

	if weight <= 0 || height <= 0 {
		return 0, fmt.Errorf("вес и/или рост не может быть <= 0")
	}

	meanSpeed := meanSpeed(steps, height, duration)
	calories := (weight * meanSpeed * float64(duration.Minutes())) / minInH
	return calories * walkingCaloriesCoefficient, nil
}
