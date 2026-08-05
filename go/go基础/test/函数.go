package main

import "fmt"

type animal interface {
	sayHello()
}

type cat struct {
	name string
}

func (c cat) sayHello() {
	fmt.Println("Hello Hello")
}

func touch(a animal) {
	a.sayHello()
}

func main() {

}
