package main

import (
	"errors"
	"fmt"
)

func main() {
	s, err := ok(1.5)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(s)

	q := 10
	fmt.Printf("%T", q)
	var i *int = &q
	fmt.Println(*i)
	*i = 20
	fmt.Println(*i)
	fmt.Println(q)
}

type fly interface {
	flying()
}

type cat struct {
	name string
}

func (c *cat) flying() {
	fmt.Println("cat is flying")
}

func ok(i interface{}) (s string, e error) {
	switch v := i.(type) {
	case string:
		fmt.Println(v)
		return s, nil
	case int:
		fmt.Println(v + 1)
		s1 := fmt.Sprintf("%d", v)
		return s1, nil
	default:
		fmt.Println("I don't know about type that")
	}
	return "", errors.New("当前数据有误")
}
