package main

import "fmt"

type Human struct {
	Name   string
	Age    int
	Gender string
}

func (h *Human) Speak() string {
	return "Привет, меня зовут " + h.Name
}

func (h *Human) GetAge() int {
	return h.Age
}

type Action struct {
	Human
	Run  bool
	Walk bool
}

func main() {
	action := Action{
		Human: Human{
			Name:   "Georgiy",
			Age:    18,
			Gender: "М",
		},
		Run:  true,
		Walk: false,
	}

	fmt.Println("=== Все параметры ===")
	fmt.Printf("Имя: %s\n", action.Name)
	fmt.Printf("Возраст: %d\n", action.Age)
	fmt.Printf("Пол: %s\n", action.Gender)
	fmt.Printf("Бег: %v\n", action.Run)
	fmt.Printf("Ходьба: %v\n", action.Walk)

	fmt.Println(action.Speak())
	fmt.Printf("Лет: %d\n", action.GetAge())
}
