package main

import "fmt"

type Animal struct {
	Name string
}

func (a *Animal) Speak() {
	fmt.Printf("%s发出声音\n", a.Name)
}

type Dog struct {
	Animal
	Breed string
}

func main() {
	dog := Dog{Animal{"wangwang"}, "haopin"}
	dog.Speak()
}
