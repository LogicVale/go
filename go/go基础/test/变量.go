package main

import "fmt"

func main() {
	const (
		a = 10
		b
		c
		d = 20
		e
	)
	fmt.Println(a, b, c, d, e)

	i := sayHello()
	fmt.Println("外面的i", i)
}

func sayHello() int {
	i := 10
	defer func(i int) {
		i++
		fmt.Println(i)
	}(i)
	i += 2
	return i
}
