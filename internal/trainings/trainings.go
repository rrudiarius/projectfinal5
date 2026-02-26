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
	splitStr := strings.Split(datastring, ",")

	if len(splitStr) != 3 {
		return errors.New("не вероное количество параметров")
	}

	step, err := strconv.Atoi(splitStr[0])
	if err != nil {
		return err
	}
	if step <= 0 {
		return errors.New("значение шагов меньше или равно 0")
	}

	t.Steps = step
	t.TrainingType = splitStr[1]

	duration, err := time.ParseDuration(splitStr[2])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return errors.New("длительность времени меньше или равно 0")
	}

	t.Duration = duration

	return nil

}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	actionDistance := spentenergy.Distance(t.Steps, float64(t.Personal.Height))
	actionAvgSpeed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)

	switch t.TrainingType {
	case "Ходьба":
		cal, err := spentenergy.WalkingSpentCalories(
			t.Steps, float64(t.Personal.Weight), float64(t.Personal.Height), t.Duration)
		if err != nil {
			return "", errors.New("пустая строка")
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			t.TrainingType, t.Duration.Hours(), actionDistance, actionAvgSpeed, cal), nil
	case "Бег":
		cal, err := spentenergy.RunningSpentCalories(
			t.Steps, float64(t.Personal.Weight), float64(t.Personal.Height), t.Duration)
		if err != nil {
			return "", errors.New("пустая строка")
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			t.TrainingType, t.Duration.Hours(), actionDistance, actionAvgSpeed, cal), nil
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

}
