package actioninfo

import "log"

type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функцию
	for _, value := range dataset {
		if dp.Parse(value) != nil {
			log.Println("ошибка при определении количества шагов")
		} else {
			_, err := dp.ActionInfo()
			if err != nil {
				log.Println("ошибка при определении количества шагов")
			}
		}

	}
}
