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

// Training хранит данные о тренировке пользователя, включает количество шагов,
// продолжительность, тип тренировки и личные данные
type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

// Parse парсит строку формата "3456,Ходьба,3h00m" и записывает данные в
// Training шаги, тип тренировки и длительность
func (t *Training) Parse(datastring string) (err error) {
	newstr := strings.Split(datastring, ",")
	if len(newstr) != 3 {
		return errors.New("Ошибка: параметры заданы неверно")
	}
	steps, err := strconv.Atoi(newstr[0])
	if err != nil || steps <= 0 {
		return errors.New("Ошибка: неверный формат шагов")
	}
	t.Steps = steps
	t.TrainingType = newstr[1]
	duration, err := time.ParseDuration(newstr[2])
	if err != nil || duration <= 0 {
		return errors.New("Ошибка: неверный формат времени")
	}
	t.Duration = duration
	return nil
}

// ActionInfo выводит данные о тренировке пользователя в виде
/*Тип тренировки: Бег
Длительность: 0.75 ч.
Дистанция: 10.00 км.
Скорость: 13.34 км/ч
Сожгли калорий: 18621.75 */
func (t Training) ActionInfo() (string, error) {
	var msg string
	distance := spentenergy.Distance(t.Steps, t.Personal.Height)
	avgSpeed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)
	switch t.TrainingType {
	case "Ходьба":
		caloriesWalk, err := spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", err
		}
		msg = fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			t.TrainingType, t.Duration.Hours(), distance, avgSpeed, caloriesWalk)

	case "Бег":
		caloriesRun, err := spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", err
		}
		msg = fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			t.TrainingType, t.Duration.Hours(), distance, avgSpeed, caloriesRun)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	return msg, nil
}
