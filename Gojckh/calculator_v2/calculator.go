package main

import (
	"fmt"
	"strconv"
	"unicode"
)

// Evaluator 接口：任何实现了 Evaluate 方法的类型都可以当作表达式求值器
// 便于后续扩展（比如换成后缀表达式求值器、RPN 求值器等）
type Evaluator interface {
	Evaluate(expr string) (float64, error)
}

// Calculator 基于双栈算法（操作数栈 + 运算符栈）的表达式求值器
// 用 map 存储运算符优先级，直观且易于修改
type Calculator struct {
	precedence map[rune]int // 运算符优先级表
}

// NewCalculator 创建计算器实例
func NewCalculator() *Calculator {
	return &Calculator{
		precedence: map[rune]int{
			'+': 1,
			'-': 1, // + 和 - 优先级相同，都是最低
			'*': 2,
			'/': 2, // * 和 / 优先级相同，高于 + -
		},
	}
}

// Evaluate 对中缀表达式求值（实现 Evaluator 接口）
//
// 算法：双栈法（Dijkstra 的双栈算法变体）
// ─────────────────────────────────
//  操作数栈 (nums)：存放 float64 数字
//  运算符栈 (ops) ：存放 rune 运算符
//
// 扫描表达式中的每个字符：
//   数字        → 推入 nums
//   '('         → 推入 ops
//   ')'         → 持续弹出 ops 并计算，直到遇到 '('
//   运算符(+,-,*,/) → 当 ops 栈顶优先级 >= 当前运算符时，
//                     先弹出栈顶计算（保证高优先级先算），
//                     再将当前运算符推入 ops
// 扫描结束后，弹出 ops 中剩余运算符逐一计算
func (c *Calculator) Evaluate(expr string) (float64, error) {
	nums := NewStack[float64]() // 操作数栈
	ops := NewStack[rune]()     // 运算符栈

	runes := []rune(expr)
	for i := 0; i < len(runes); i++ {
		ch := runes[i]

		// 跳过空格
		if unicode.IsSpace(ch) {
			continue
		}

		// 1. 数字处理：连续读取完整数字（含小数点）
		if unicode.IsDigit(ch) || ch == '.' {
			j := i
			for j < len(runes) && (unicode.IsDigit(runes[j]) || runes[j] == '.') {
				j++
			}
			numStr := string(runes[i:j])
			val, err := strconv.ParseFloat(numStr, 64)
			if err != nil {
				return 0, fmt.Errorf("无效数字: %s", numStr)
			}
			nums.Push(val)
			i = j - 1 // 回退1，因为 for 循环会 i++
			continue
		}

		// 2. 左括号：直接入运算符栈
		if ch == '(' {
			ops.Push(ch)
			continue
		}

		// 3. 右括号：持续计算直到遇到左括号
		if ch == ')' {
			for {
				top, err := ops.Peek()
				if err != nil {
					return 0, fmt.Errorf("括号不匹配：缺少 '('")
				}
				if top == '(' {
					ops.Pop() // 弹出 '('
					break
				}
				if err := c.compute(nums, ops); err != nil {
					return 0, err
				}
			}
			continue
		}

		// 4. 运算符：+ - * /
		if c.isOperator(ch) {
			// 持续取出栈顶优先级 >= 当前运算符的运算符进行计算
			// 这就是优先级控制的核心：栈顶高优先级运算符"先算"
			for {
				top, err := ops.Peek()
				if err != nil || top == '(' {
					break
				}
				if c.precedence[top] >= c.precedence[ch] {
					if err := c.compute(nums, ops); err != nil {
						return 0, err
					}
				} else {
					break
				}
			}
			ops.Push(ch)
			continue
		}

		return 0, fmt.Errorf("非法字符: %c", ch)
	}

	// 5. 扫描结束，弹出剩余运算符逐一计算
	for !ops.IsEmpty() {
		top, _ := ops.Peek()
		if top == '(' {
			return 0, fmt.Errorf("括号不匹配：缺少 ')'")
		}
		if err := c.compute(nums, ops); err != nil {
			return 0, err
		}
	}

	if nums.IsEmpty() {
		return 0, fmt.Errorf("表达式为空")
	}

	result, _ := nums.Pop()
	return result, nil
}

// compute 从 ops 弹出一个运算符，从 nums 弹出两个操作数，执行计算并压回 nums
func (c *Calculator) compute(nums *Stack[float64], ops *Stack[rune]) error {
	op, err := ops.Pop()
	if err != nil {
		return fmt.Errorf("缺少运算符")
	}

	// 先弹出的是右操作数（栈是后进先出）
	right, err := nums.Pop()
	if err != nil {
		return fmt.Errorf("缺少操作数")
	}
	left, err := nums.Pop()
	if err != nil {
		return fmt.Errorf("缺少操作数")
	}

	var result float64
	switch op {
	case '+':
		result = left + right
	case '-':
		result = left - right
	case '*':
		result = left * right
	case '/':
		if right == 0 {
			return fmt.Errorf("除数不能为零")
		}
		result = left / right
	}

	nums.Push(result)
	return nil
}

// isOperator 判断字符是否是运算符
func (c *Calculator) isOperator(ch rune) bool {
	_, ok := c.precedence[ch]
	return ok
}
