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

// DaySteps хранит данные пользователя, количество шагов и продолжительность
type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

// Parse парсит строку формата "678,0h50m" и записывает данные в
// DaySteps шаги и продолжительность
func (ds *DaySteps) Parse(datastring string) (err error) {
	newstr := strings.Split(datastring, ",")
	if len(newstr) != 2 {
		return errors.New("Ошибка: параметры заданы неверно")
	}
	steps, err := strconv.Atoi(newstr[0])
	if err != nil || steps <= 0 {
		return errors.New("Ошибка: неверный формат шагов")
	}
	ds.Steps = steps
	duration, err := time.ParseDuration(newstr[1])
	if err != nil || duration <= 0 {
		return errors.New("Ошибка: неверный формат времени")
	}
	ds.Duration = duration
	return nil
}

// ActionInfo выводит строку в формате
/*Количество шагов: 792.
Дистанция составила 0.51 км.
Вы сожгли 221.33 ккал. */
func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Personal.Height)
	caloriesWalk, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	msg := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, caloriesWalk)
	return msg, nil
}
