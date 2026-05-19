package main

import (
	"fmt"
	"time"
)

type Todo struct{
	Title        string
	Discription  string
	Completed    bool
	CreatedAt    time.Time
	CompletedAt  *time.Time
}

type Todos []Todo

func main() {
	fmt.Println("Inside main in todo app")

}

func (todos *Todos) add(title, discription string){
	todo := Todo{
		Title: title,
		Discription: discription,
		Completed: false,
		CompletedAt: nil,
		CreatedAt: time.Now(),
	}

	*todos = append(*todos,todo)
}
