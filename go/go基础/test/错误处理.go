package main

import "fmt"

func main() {
	myE := myError{"this is Error", "zjh", 18}
	fmt.Println(myE)
}

type myError struct {
	errString string
	name      string
	age       int
}

func (m myError) Error() string {
	return m.errString
}
