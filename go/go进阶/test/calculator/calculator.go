package calculator

import (
	"fmt"
)

func Add(a, b int) int {
	return a + b
}

func Sub(a, b int) int {
	return a - b
}

func Mul(a, b int) int {
	return a * b
}

func Div(a, b int) int {
	if b == 0 {
		fmt.Println("除数不能为0")
		return 0
	}
	return a / b
}

func IsEven(num int) bool {
	if num%2 == 0 {
		return true
	}
	return false
}
