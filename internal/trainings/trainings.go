package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	// TODO: добавить поля
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	subData := strings.Split(datastring, ",") // 1. Devide string to slices

	if len(subData) != 3 { // 2. Check that we have 3 slices
		return errors.New("количество параметров отличатеся от 3")
	}

	steps, err := strconv.Atoi(subData[0])
	if err != nil {
		return errors.New("ошибка при парсинге количества шагов")
	}

	timer, err := time.ParseDuration(subData[2])
	if err != nil {
		return errors.New("ошибка расчета длительности тренировки")
	}

	activType := subData[1]

	if (timer <= 0) || (steps <= 0) {
		return errors.New("продолжительность тренировки и количество шагов должны быть больше 0")
	}

	t.Steps = steps
	t.TrainingType = activType
	t.Duration = timer

	return nil
}

// It will be to long string without concatanation

func formatTrainingOutput(trainingType string, durationHours, distanceKM, speedAvr, caloriesBurned float64) string {

	formatedOut := fmt.Sprintf("Тип тренировки: %s\n", trainingType) + fmt.Sprintf("Длительность: %.2f ч.\n", durationHours)
	formatedOut += fmt.Sprintf("Дистанция: %.2f км.\n", distanceKM) + fmt.Sprintf("Скорость: %.2f км/ч\n", speedAvr)
	formatedOut += fmt.Sprintf("Сожгли калорий: %.2f\n", caloriesBurned)

	return formatedOut
}

func (t Training) ActionInfo() (string, error) {

	distKm := spentenergy.Distance(t.Steps, t.Personal.Height)
	speedAvr := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)

	switch t.TrainingType {

	case "Ходьба":

		calWalk, err := spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", err
		}
		return formatTrainingOutput(t.TrainingType, t.Duration.Hours(), distKm, speedAvr, calWalk), nil

	case "Бег":

		calRun, err := spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", err
		}
		return formatTrainingOutput(t.TrainingType, t.Duration.Hours(), distKm, speedAvr, calRun), nil

	default:
		return "", errors.New("неизвестный тип тренировки")
	}

}
