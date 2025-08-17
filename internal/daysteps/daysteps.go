package daysteps

import (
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
	parsedSlice := strings.Split(datastring, ",")

	if len(parsedSlice) != 2 {
		return fmt.Errorf("некорректные данные, длинна массива не ровна 2-м")
	}
	step, err := strconv.Atoi(parsedSlice[0])
	if err != nil {
		return fmt.Errorf("ошибка конверсии шагов")
	}
	if step <= 0 {
		return fmt.Errorf("количество шагов не может быть меньше 0")
	}
	ds.Steps = step

	duration, err := time.ParseDuration(parsedSlice[1])
	if err != nil {
		return fmt.Errorf("ошибка конверсии времени")
	}
	if duration <= 0 {
		return fmt.Errorf("время не может быть меньше 0")
	}
	ds.Duration = duration
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	walking, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)

	if err != nil {
		return "", fmt.Errorf("ошибка рассчета каллорий")
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, walking), nil
}
