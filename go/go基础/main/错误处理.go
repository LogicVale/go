package main

import (
	"errors"
	"fmt"
)

func main() {
	err := errors.New("this is a test1.txt err")
	fmt.Println("直接输出err会出现什么：", err)
	s := err.Error()
	fmt.Println(s)
	err1 := fmt.Errorf("this is errorf")
	fmt.Println(err1)
	res := divCover(10, 0)
	fmt.Println("结果是", res)
}

func div(a int, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("除数不能为0")
	}
	return a / b, nil
}

func divCover(a, b int) int {
	defer func() {
		err := recover()
		if err != nil {
			fmt.Println("出错了~出错了~")
		}
	}()
	return a / b
}
