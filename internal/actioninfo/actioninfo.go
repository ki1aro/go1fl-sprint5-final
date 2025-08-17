package actioninfo

import "fmt"

type DataParser interface {
	Parse(data string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		if err := dp.Parse(data); err != nil {
			fmt.Printf("ошибка парсинга: %v\n", err)
			continue
		}
		infoStr, err := dp.ActionInfo()
		if err != nil {
			fmt.Printf("ошибка получения результата: %v\n", err)
			continue
		}
		fmt.Println(infoStr)
	}
}
