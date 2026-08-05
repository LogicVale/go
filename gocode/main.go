package main

import (
	"bufio"
	"fmt"
	"os"
	"unicode"
)

// getPriority 获取运算符优先级
func getPriority(op byte) int {
	switch op {
	case '+', '-':
		return 1
	case '*', '/':
		return 2
	case '(':
		return 0 // 左括号优先级最低，压栈不计算
	default:
		return 0
	}
}

// calc 计算 a op b
func calc(a, b int, op byte) int {
	switch op {
	case '+':
		return a + b
	case '-':
		return a - b
	case '*':
		return a * b
	case '/':
		if b == 0 {
			panic("错误：除数不能为0")
		}
		return a / b
	default:
		panic(fmt.Sprintf("非法运算符：%c", op))
	}
}

// popAndCalc 抽取重复逻辑：弹出两个数字+一个运算符计算，结果入数字栈
func popAndCalc(numStack *[]int, opStack *[]byte) {
	b := (*numStack)[len(*numStack)-1]
	*numStack = (*numStack)[:len(*numStack)-1]

	a := (*numStack)[len(*numStack)-1]
	*numStack = (*numStack)[:len(*numStack)-1]

	op := (*opStack)[len(*opStack)-1]
	*opStack = (*opStack)[:len(*opStack)-1]

	res := calc(a, b, op)
	*numStack = append(*numStack, res)
}

func calculate(expr string) int {
	var numStack []int // 数字栈
	var opStack []byte // 运算符栈
	n := len(expr)

	for i := 0; i < n; i++ {
		c := expr[i]
		// 跳过空格
		if c == ' ' {
			continue
		}

		// 1. 数字处理（含负数判断）
		if unicode.IsDigit(rune(c)) || c == '-' {
			val := 0
			negative := false
			// 判断是否为负号：两种场景
			if c == '-' {
				// 负号判定条件
				if i == 0 || expr[i-1] == '(' {
					negative = true
					i++ // 跳过负号，读取后面数字
					if i >= n || !unicode.IsDigit(rune(expr[i])) {
						panic("表达式格式错误，负号后无数字")
					}
				} else {
					// 普通减号，走下方运算符逻辑
					goto handleOp
				}
			}

			// 读取连续多位数字
			for ; i < n && unicode.IsDigit(rune(expr[i])); i++ {
				val = val*10 + int(expr[i]-'0')
			}
			i-- // 回退抵消外层循环i++

			if negative {
				val = -val
			}
			numStack = append(numStack, val)
			continue
		}

	handleOp:
		// 2. 左括号直接入栈
		if c == '(' {
			opStack = append(opStack, c)
			continue
		}

		// 3. 右括号：不断计算直到遇到左括号
		if c == ')' {
			for len(opStack) > 0 && opStack[len(opStack)-1] != '(' {
				popAndCalc(&numStack, &opStack)
			}
			if len(opStack) == 0 {
				panic("括号不匹配，缺少左括号")
			}
			// 弹出左括号丢弃
			opStack = opStack[:len(opStack)-1]
			continue
		}

		// 4. +-*/普通运算符：栈顶优先级>=当前则先计算
		for len(opStack) > 0 && getPriority(opStack[len(opStack)-1]) >= getPriority(c) {
			popAndCalc(&numStack, &opStack)
		}
		opStack = append(opStack, c)
	}

	// 遍历结束，清空剩余所有运算符
	for len(opStack) > 0 {
		topOp := opStack[len(opStack)-1]
		if topOp == '(' {
			panic("括号不匹配，缺少右括号")
		}
		popAndCalc(&numStack, &opStack)
	}

	if len(numStack) != 1 {
		panic("表达式格式错误，数字与运算符不匹配")
	}
	return numStack[0]
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("===== 整数计算器 =====")
	fmt.Println("请输入表达式：")

	// bufio读取完整一行，不会被空格截断
	if scanner.Scan() {
		exp := scanner.Text()
		result, err := func() (int, error) {
			defer func() {
				// recover捕获panic，避免程序直接崩溃
				if r := recover(); r != nil {
					fmt.Printf("计算异常：%v\n", r)
				}
			}()
			return calculate(exp), nil
		}()

		if err == nil {
			fmt.Printf("计算结果：%d\n", result)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("输入读取失败：%v\n", err)
	}
}
