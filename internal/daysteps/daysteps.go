package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	// TODO: добавить поля
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию

	subData := strings.Split(datastring, ",")

	if len(subData) != 2 {
		return errors.New("количество параметров во входной строке отличатеся от 2. Ожидается ровно 2")
	}

	steps, err := strconv.Atoi(subData[0])
	if err != nil {
		return errors.New("ошибка при парсинге количества шагов")
	}

	if steps <= 0 {
		return errors.New("количество шагов должно быть больше 0")
	}

	timer, err := time.ParseDuration(subData[1])
	if err != nil {
		return errors.New("ошибка расчета длительности тренировки")
	}

	if timer <= 0 {
		return errors.New("продолжительность тренировки должна быть больше 0")
	}

	ds.Steps = steps
	ds.Duration = timer

	return nil

}

func (ds DaySteps) ActionInfo() (string, error) {

	if ds.Steps <= 0 {
		return "", errors.New("количество шагов должно быть больше 0")
	}

	calSpent, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	if calSpent <= 0 {
		return "", errors.New("количество калорий отрицательное, либо равно нулю")
	}

	distKM := spentenergy.Distance(ds.Steps, ds.Personal.Height)

	result := fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps,
		distKM,
		calSpent,
	)

	return result, nil

}
