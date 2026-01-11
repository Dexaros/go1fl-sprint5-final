// Пакет trainings обрабатывает данные о структурированных тренировках.
// Нужен для работы с формализованными спортивными активностями (бег, ходьба).
package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

// Training представляет данные о тренировочной сессии.
// Структура объединяет метрики активности (шаги, время) с персональными данными.
type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

// Извлекает данные о тренировке из строкового представления.
func (t *Training) Parse(datastring string) (err error) {
	arr := strings.Split(datastring, ",")
	if len(arr) != 3 {
		return fmt.Errorf("неверные входные данные: ожидается 3 поля")
	}

	steps, err := strconv.Atoi(arr[0])
	if err != nil {
		return fmt.Errorf("ошибка при преобразовании шагов: %v", err)
	}
	if steps <= 0 {
		return fmt.Errorf("неверное количество шагов: steps <= 0")
	}

	t.Steps = steps
	t.TrainingType = arr[1]

	duration, err := time.ParseDuration(arr[2])
	if err != nil {
		return fmt.Errorf("ошибка преобразования в duration: %v", err)
	}
	if duration <= 0 {
		return fmt.Errorf("неверная продолжительность: duration <= 0")
	}
	t.Duration = duration

	return nil
}

// Формирует сводный отчет о тренировке.
func (t Training) ActionInfo() (string, error) {
	if t.Steps <= 0 || t.Height <= 0 || t.Weight <= 0 || t.Duration <= 0 {
		return "", fmt.Errorf("некорректные данные тренировки")
	}

	dist := spentenergy.Distance(t.Steps, t.Height)
	mean := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var kal float64
	var err error
	trainingType := strings.ToLower(t.TrainingType)

	switch trainingType {
	case "ходьба":
		kal, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "бег":
		kal, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	if err != nil {
		return "", err
	}

	res1 := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\n", t.TrainingType, float64(t.Duration.Hours()))
	res2 := fmt.Sprintf("Дистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", dist, mean, kal)
	resFinal := res1 + res2
	return resFinal, nil
}
