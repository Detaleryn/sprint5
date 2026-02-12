package actioninfo

import (
	"fmt"
	"log"
)

// DataParser описывает тип, который парсит данные и возвращает информацию
// об активности.
type DataParser interface {
	Parse(data string) error
	ActionInfo() (string, error)
}

// Info обрабатывает строки dataset с помощью dp и печатает информацию.
func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		err := dp.Parse(data)
		if err != nil {
			log.Println(err)
			continue
		}
		info, err := dp.ActionInfo()
		if err != nil {
			log.Println(err)
			continue
		}

		fmt.Println(info)
	}

}
