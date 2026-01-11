// Пакет daysteps обрабатывает данные о повседневной двигательной активности.
// Нужен для отслеживания нетренировочной активности (бытовая ходьба).
package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

// Представляет дневную нетренировочную активность.
// Необходима для учета общей двигательной активности в течение дня.
type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

// Преобразует строку с данными о дневной активности в структурированную форму.
// Метод обрабатывает упрощенный формат данных (без указания типа активности).
func (ds *DaySteps) Parse(datastring string) (err error) {

	arr := strings.Split(datastring, ",")
	if len(arr) != 2 {
		return fmt.Errorf("неверные входные данные: ожидается 2 поля")
	}

	steps, err := strconv.Atoi(arr[0])
	if err != nil {
		return fmt.Errorf("ошибка преобразования шагов: %v", err)
	}
	if steps <= 0 {
		return fmt.Errorf("неверное количество шагов: steps <= 0")
	}

	ds.Steps = steps

	duration, err := time.ParseDuration(arr[1])
	if err != nil {
		return fmt.Errorf("ошибка преобразования в duration: %v", err)
	}
	if duration <= 0 {
		return fmt.Errorf("неверная продолжительность: duration <= 0")
	}
	ds.Duration = duration
	return nil

}

// Генерирует отчет о дневной активности с акцентом на общую двигательную нагрузку.
func (ds DaySteps) ActionInfo() (string, error) {
	if ds.Steps <= 0 || ds.Height <= 0 || ds.Weight <= 0 || ds.Duration <= 0 {
		return "", fmt.Errorf("некорректные данные для расчета")
	}
	dist := spentenergy.Distance(ds.Steps, ds.Height)
	kal, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("ошибка расчета калорий: %v", err)
	}

	res := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps, dist, kal)
	return res, nil
}
