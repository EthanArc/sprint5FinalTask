package trainings

import (
	"errors"
	"fmt"
	"sprint5FinalTask/internal/personaldata"
	"sprint5FinalTask/internal/spentenergy"
	"strconv"
	"strings"
	"time"
	//"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	// TODO: добавить поля
	Steps        int           // Количество шагов
	TrainingType string        // Тип тренировки
	Duration     time.Duration // Длительность тренировки
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	subData := strings.Split(datastring, ",") // 1. Разделим строку data на слайс строк.

	if len(subData) != 3 { // 2. Проверим, чтобы длина слайса была равна 3 (количество шагов, вид активности, продолжительность).
		return errors.New("количество параметров отличатеся от 3")
	}

	steps, err := strconv.Atoi(subData[0]) // 3. Преобразуем первый элемент слайса в int с обработкой ошибок
	if err != nil {
		return errors.New("ошибка при парсинге количества шагов")
	}

	timer, err := time.ParseDuration(subData[2]) //4. Преобразование третьей подстроки слайса (длительность тренировки)
	if err != nil {
		return errors.New("ошибка расчета длительности тренировки")
	}

	activType := subData[1] // Вид активности, полученная при вызове функции

	if (timer <= 0) || (steps <= 0) { // Проверяем, что продолжительность больше 0
		return errors.New("продолжительность тренировки и количество шагов должны быть больше 0")
	}

	t.Steps = steps
	t.TrainingType = activType
	t.Duration = timer

	return nil
}

func formatTrainingOutput(trainingType string, durationHours, distanceKM, speedAvr, caloriesBurned float64) string {

	FormatedOut := fmt.Sprintf("Тип тренировки: %s\n", trainingType) + fmt.Sprintf("Длительность: %.2f ч.\n", durationHours)
	FormatedOut += fmt.Sprintf("Дистанция: %.2f км.\n", distanceKM) + fmt.Sprintf("Скорость: %.2f км/ч\n", speedAvr)
	FormatedOut += fmt.Sprintf("Сожгли калорий: %.2f\n", caloriesBurned)

	return FormatedOut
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
