package actioninfo

import (
	"fmt"
	"log"
)

// DataParser описывает интерфейс для парсинга и вывода информации.
type DataParser interface {
	Parse(datastring string) (err error)
	ActionInfo() (string, error)
}

// Info выводит информацию обо всех активностях.
func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		if err := dp.Parse(data); err != nil {
			log.Println(err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			log.Println(err)
			continue
		}

		fmt.Print(info)
	}
}