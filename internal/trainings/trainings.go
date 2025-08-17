package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	parsedSlice := strings.Split(datastring, ",")
	if len(parsedSlice) != 3 {
		return fmt.Errorf("некорректные данные, длинна массива не ровна 3-м")
	}
	step, err := strconv.Atoi(parsedSlice[0])
	if err != nil {
		return fmt.Errorf("ошибка конверсии шагов")
	}
	if step <= 0 {
		return fmt.Errorf("количество шагов не может быть меньше 0")
	}

	t.Steps = step
	t.TrainingType = parsedSlice[1]

	durationTime, err := time.ParseDuration(parsedSlice[2])
	if err != nil {
		return fmt.Errorf("ошибка конверсии времени")
	}
	if durationTime <= 0 {
		return fmt.Errorf("время не может быть меньше 0")
	}
	t.Duration = durationTime
	return nil
}

func (t Training) ActionInfo() (string, error) {

	distance := spentenergy.Distance(t.Steps, t.Height)
	avertageSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	timeDuration := time.Duration(t.Duration)

	if timeDuration <= 0 {
		fmt.Println("время не может быть меньше 0")
	}

	switch t.TrainingType {
	case "Бег":
		result, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("ошибка рассчета каллорий")
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, timeDuration.Hours(), distance, avertageSpeed, result), nil
	case "Ходьба":
		result, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("ошибка рассчета каллорий")
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, timeDuration.Hours(), distance, avertageSpeed, result), nil
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
}
