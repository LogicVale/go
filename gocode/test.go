package main

import "fmt"

func main() {
	slice := []int{1, 2, 3}
	slice = append(slice, 4)
	slice[1] = 5
	for i := 0; i < len(slice); i++ {
		fmt.Println(slice[i])
	}
	slice2 := slice[1:]
	fmt.Println(slice2)
	slice3 := append(slice2, slice...)
	fmt.Println(slice3)
	
}
