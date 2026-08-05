package main

import (
	"fmt"
	"reflect"
)

//type User struct {
//	Name string
//	Age  int
//}

func main() {
	result := CreateSlice(reflect.TypeOf([]int{}), 5)
	fmt.Println(result)
}

func CreateSlice(t reflect.Type, len int) any {
	sli := reflect.MakeSlice(t, len, len)
	return sli.Interface()
}
