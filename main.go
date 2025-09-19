package main

import "fmt"

type Human struct {
	Name   string
	Age    int
	Gender string
}

type Action struct {
	human Human
	Run   bool
	Walk  bool
}

func main() {
	action := Action{
		human: Human{
			Name:   "Georgiy",
			Age:    18,
			Gender: "М",
		},
		Run:  true,
		Walk: false,
	}
	fmt.Println("=== Все параметры ===")
	fmt.Printf("Имя: %s\n", action.human.Name)
	fmt.Printf("Возраст: %d\n", action.human.Age)
	fmt.Printf("Пол: %s\n", action.human.Gender)
	fmt.Printf("Бег: %v\n", action.Run)
	fmt.Printf("Ходьба: %v\n", action.Walk)
}
