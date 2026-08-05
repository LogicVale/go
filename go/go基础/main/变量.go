package main

import "fmt"

func main() {
	// 1. 完整变量声明
	var a int = 10
	fmt.Println(a)

	// 2. 多变量声明
	var a1, a2 int = 10, 20
	fmt.Println(a1, a2)
	var (
		b1 int = 10
		b2 int = 20
	)
	fmt.Println(b1, b2)

	// 3. 短变量声明
	c := 20
	fmt.Println(c)

	// 4. 简写多变量
	d, e := 30, 40
	fmt.Println(d, e)

	q := 10.0 / 3
	fmt.Println(q)
	fmt.Printf("%.2f", q)
}

/*
:= 不能在包级全局使用，只能在函数内部；
同一作用域不能重复 var a int，但:=可以复用变量（至少一个新变量）

*/
