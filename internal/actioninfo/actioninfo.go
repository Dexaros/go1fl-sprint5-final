// Пакет actioninfo предоставляет обобщенный интерфейс для работы с разными типами активностей.
// Необходим для устранения дублирования кода при обработке Training и DaySteps.
package actioninfo

import (
	"fmt"
	"log"
)

// DataParser определяет контракт для обработки активностей.
// Позволяет функции Info работать с любым типом, реализующим Parse и ActionInfo.
type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

// Обрабатывает набор данных о активностях любого типа.
func Info(dataset []string, dp DataParser) {
	for i, s := range dataset {
		if s == "" {
			log.Printf("пропущена пустая строка на позиции %d", i)
			continue
		}

		err := dp.Parse(s)
		if err != nil {
			log.Printf("ошибка парсинга строки '%s' (позиция %d): %v", s, i, err)
			continue
		}

		res, err := dp.ActionInfo()
		if err != nil {
			log.Printf("ошибка формирования информации для строки '%s' (позиция %d): %v", s, i, err)
			continue
		}

		fmt.Println(res)
	}
}
