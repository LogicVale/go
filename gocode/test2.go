package main

import "fmt"

//var a int = 10

func main() {
	//q := 20
	//fmt.Println(a)
	//fmt.Println(q)
	////map slice 函数参数区别
	////slice := []int{1, 2, 3}
	//slice2 := make([]int, 3, 4)
	//slice2[0] = 1
	//slice2[1] = 2
	//slice2[2] = 3
	//slice3 := test1.txt(slice2)
	//fmt.Println(cap(slice2))
	//fmt.Println(len(slice2))
	//fmt.Println(slice3)
	//fmt.Println(slice2[0:4])

	map1 := map[string]int{"a": 1, "b": 2}
	fmt.Printf("外面加&符号%p\n", &map1)
	fmt.Printf("外面map不加&符号%p\n", map1)
	fmt.Println()
	test2(map1)
}

//func test1.txt(s []int) []int {
//	slice := append(s, 5)
//	return slice
//}

func test2(m map[string]int) {
	fmt.Printf("函数内加&符号%p\n", &m)
	fmt.Printf("函数内map不加&符号%p\n", m)
}
