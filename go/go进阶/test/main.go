package main

import "fmt"

func Add[T int | float64](a, b T) {
	fmt.Println(a + b)
}

func main() {
	Add(1, 2)
	Add(2, 2.5)
	a := 2
	b := 10
	Add[int](a, b)
}
