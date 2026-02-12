package personaldata

import "fmt"

// Personal хранит данные пользователя
type Personal struct {
	Name   string
	Weight float64
	Height float64
}

// Print выводит данные в виде
/*Имя: <Имя_пользователя>
Вес: <Вес_пользователя>
Рост: <Рост_пользователя> */
func (p Personal) Print() {
	fmt.Printf("Имя: %s\nВес: %.2f кг.\nРост: %.2f м.\n", p.Name, p.Weight, p.Height)
}
