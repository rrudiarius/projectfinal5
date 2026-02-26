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
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	parseStr := strings.Split(datastring, ",")

	if len(parseStr) != 2 {
		return errors.New("ожидалось, что будет два параметра")
	}

	step, err := strconv.Atoi(parseStr[0])
	if err != nil {
		return err
	}
	if step <= 0 {
		return errors.New("неверное количество шагов")
	}
	ds.Steps = step

	duration, err := time.ParseDuration(parseStr[1])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return errors.New("неверный формат времени")
	}
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distanceActionInfo := spentenergy.Distance(ds.Steps, ds.Personal.Height)

	cal, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Height, ds.Personal.Weight, ds.Duration)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps, distanceActionInfo, cal), nil
}
