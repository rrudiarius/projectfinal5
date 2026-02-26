package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	// TODO: добавить методы
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функцию
	for _, val := range dataset {
		if err := dp.Parse(val); err != nil {
			log.Printf("ошибка")
			continue
		}
		str, err := dp.ActionInfo()
		if err != nil {
			log.Printf("ошибка")
			continue
		}
		fmt.Println(str)
	}
}
