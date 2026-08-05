package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ============================================================
//  1. 接口定义 —— 隐式多态
//     任何实现了 Evaluate(string) (float64, error) 的类型
//     都自动实现了 Evaluator 接口，无需显式声明
//
// ============================================================
type Evaluator interface {
	Evaluate(expr string) (float64, error)
}

// ============================================================
//  2. 结构体 —— 封装数据
//     Calculator 用 map 存储运算符优先级
//     用指针接收者方法操作自身数据
//
// ============================================================
type Calculator struct {
	precedence map[rune]int // 运算符 → 优先级 ，值越大越优先
}

// NewCalculator 构造函数，返回结构体指针
func NewCalculator() *Calculator {
	return &Calculator{
		precedence: map[rune]int{
			'+': 1,
			'-': 1, // + - 优先级低
			'*': 2,
			'/': 2, // * / 优先级高
		},
	}
}

// ============================================================
// 3. 核心算法：双栈法求值
//    Evaluate 实现 Evaluator 接口（隐式满足）
//
//    算法思想：
//    - 准备两个切片当栈用：nums([]float64)、ops([]rune)
//    - 扫描表达式，遇到数字压 nums，遇到运算符压 ops
//    - 关键规则：当前运算符优先级 ≤ 栈顶优先级时，
//      先弹出栈顶运算符计算（保证高优先级先算）
//    - 括号内的表达式是独立子问题，遇到 ')' 就弹出 ops
//      一直算到 '(' 为止
// ============================================================

// applyOp 从栈中弹出一个运算符和两个操作数，执行计算，结果压回 nums
// 这是双栈算法的"一步计算"原子操作
func (c *Calculator) applyOp(nums *[]float64, ops *[]rune) error {
	// 栈为空 → 参数不足
	if len(*ops) == 0 {
		return fmt.Errorf("缺少运算符")
	}
	if len(*nums) < 2 {
		return fmt.Errorf("缺少操作数")
	}

	// 弹出运算符（ops 栈顶）
	op := (*ops)[len(*ops)-1]
	*ops = (*ops)[:len(*ops)-1]

	// 弹出两个操作数（注意：后弹出的是右操作数）
	right := (*nums)[len(*nums)-1]
	*nums = (*nums)[:len(*nums)-1]
	left := (*nums)[len(*nums)-1]
	*nums = (*nums)[:len(*nums)-1]

	// 根据运算符类型执行计算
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
	default:
		return fmt.Errorf("未知运算符: %c", op)
	}

	// 计算结果压回 nums 栈
	*nums = append(*nums, result)
	return nil
}

// isOperator 判断字符是否为合法运算符
func (c *Calculator) isOperator(ch rune) bool {
	_, exists := c.precedence[ch]
	return exists
}

// Evaluate 求值主函数（实现 Evaluator 接口）
func (c *Calculator) Evaluate(expr string) (float64, error) {
	// 用切片模拟两个栈
	nums := make([]float64, 0) // 操作数栈
	ops := make([]rune, 0)     // 运算符栈

	runes := []rune(expr) // string → []rune，正确处理中文等多字节字符

	// needOperand 标记：当前是否需要一个操作数
	// 用在表达式开头、左括号后、运算符后 —— 这些位置的 '-' 是一元负号
	// 例如 "-5+3" → needOperand=true，'-' 是一元负号 → 转为 "0-5+3"
	// 而 "3-5" → needOperand=false，'-' 是普通的二元减号
	needOperand := true

	for i := 0; i < len(runes); i++ {
		ch := runes[i]

		// --- 跳过空格 ---
		if ch == ' ' {
			continue
		}

		// --- 情况1：数字（含小数）---
		if (ch >= '0' && ch <= '9') || ch == '.' {
			start := i
			for i < len(runes) && ((runes[i] >= '0' && runes[i] <= '9') || runes[i] == '.') {
				i++
			}
			numStr := string(runes[start:i])
			val, err := strconv.ParseFloat(numStr, 64)
			if err != nil {
				return 0, fmt.Errorf("无效数字: %s", numStr)
			}
			nums = append(nums, val)
			needOperand = false // 刚读完数字，下一个 '-' 是二元运算符
			i--                 // 回退，外层 for 会 i++
			continue
		}

		// --- 情况2：左括号，直接入运算符栈 ---
		if ch == '(' {
			ops = append(ops, ch)
			needOperand = true // '(' 后面等待新表达式，'-' 是一元负号
			continue
		}

		// --- 情况3：右括号，一直算到左括号为止 ---
		if ch == ')' {
			foundLeft := false
			for len(ops) > 0 {
				if ops[len(ops)-1] == '(' {
					ops = ops[:len(ops)-1] // 弹出 '('
					foundLeft = true
					break
				}
				if err := c.applyOp(&nums, &ops); err != nil {
					return 0, err
				}
			}
			if !foundLeft {
				return 0, fmt.Errorf("括号不匹配：缺少 '('")
			}
			needOperand = false // ')' 后面 '-' 是二元运算符
			continue
		}

		// --- 情况4：运算符 + - * / ---
		if c.isOperator(ch) {
			// ★ 一元负号检测 ★
			// 在表达式开头/左括号后/其他运算符后的 '-' 是一元负号
			// 处理方式：补一个 0 变成 "0 - ..."
			if ch == '-' && needOperand {
				nums = append(nums, 0) // 补 0 作为左操作数
			}

			// ★ 优先级控制的核心 ★
			// 栈顶运算符优先级 >= 当前运算符 → 先算栈顶（高优先级先算）
			for len(ops) > 0 && ops[len(ops)-1] != '(' {
				top := ops[len(ops)-1]
				if c.precedence[top] >= c.precedence[ch] {
					if err := c.applyOp(&nums, &ops); err != nil {
						return 0, err
					}
				} else {
					break
				}
			}
			ops = append(ops, ch)
			needOperand = true // 运算符后等待操作数
			continue
		}

		// --- 非法字符 ---
		return 0, fmt.Errorf("非法字符: %c", ch)
	}

	// --- 表达式扫描完毕，弹出剩余运算符逐一计算 ---
	for len(ops) > 0 {
		if ops[len(ops)-1] == '(' {
			return 0, fmt.Errorf("括号不匹配：缺少 ')'")
		}
		if err := c.applyOp(&nums, &ops); err != nil {
			return 0, err
		}
	}

	// --- 栈中应只剩最终结果 ---
	if len(nums) == 0 {
		return 0, fmt.Errorf("表达式为空")
	}

	return nums[0], nil
}

func main() {
	fmt.Println("=== 算术表达式求值器 (双栈算法) ===")
	fmt.Println("支持: +, -, *, /, 括号 ()")
	fmt.Println("输入 exit 退出")
	fmt.Println()

	// Evaluator 接口变量指向 Calculator 实例 —— 多态
	var eval Evaluator = NewCalculator()

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("请输入表达式: ")
		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}
		if input == "exit" || input == "quit" {
			fmt.Println("再见!")
			break
		}

		result, err := eval.Evaluate(input)
		if err != nil {
			fmt.Printf("错误: %v\n\n", err)
		} else {
			// 整数结果不显示小数点：14 而不是 14.00
			if result == float64(int64(result)) {
				fmt.Printf("结果: %d\n\n", int64(result))
			} else {
				fmt.Printf("结果: %g\n\n", result)
			}
		}
	}
}
