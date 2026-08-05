package main

import (
	"fmt"
	"reflect"
)

type User struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
	Sex  string `json:"sex"`
}

func main() {
	user := User{"zjh", 18, "男"}
	data, err := StructToMap(user)
	if err != nil {
		fmt.Println(err)
		return
	}
	for k, v := range data {
		fmt.Printf("key: %v\tvalue: %v\n", k, v)
	}
}

func StructToMap(obj any) (map[string]any, error) {
	result := make(map[string]any)
	v := reflect.ValueOf(obj)
	t := reflect.TypeOf(obj)
	for i := 0; i < v.NumField(); i++ {
		key := t.Field(i).Tag.Get("json")
		if key == "" {
			key = t.Field(i).Name
		}
		result[key] = v.Field(i).Interface()
	}
	return result, nil
}
