package main

import (
	"testing"
)

// TestCalculator_Evaluate 表驱动测试（table-driven test1.txt）—— Go 测试的标准写法
// 用一个结构体切片定义多组 (输入, 期望输出)，
// 然后循环执行，覆盖各种边界情况
func TestCalculator_Evaluate(t *testing.T) {
	calc := NewCalculator()

	tests := []struct {
		name string // 测试用例名称，便于定位失败项
		expr string // 输入表达式
		want float64
	}{
		// 基础运算
		{name: "简单加法", expr: "2+3", want: 5},
		{name: "简单减法", expr: "10-3", want: 7},
		{name: "简单乘法", expr: "4*5", want: 20},
		{name: "简单除法", expr: "10/2", want: 5},

		// 优先级运算（乘除优先于加减）
		{name: "优先级-乘法先算", expr: "2+3*4", want: 14},
		{name: "优先级-除法先算", expr: "10-6/2", want: 7},
		{name: "优先级-混合", expr: "1+2*3-4/2", want: 5},

		// 括号改变优先级
		{name: "括号优先级", expr: "(2+3)*4", want: 20},
		{name: "多层括号", expr: "((2+3)*4)-5", want: 15},
		{name: "嵌套括号", expr: "2*(3+(4-1))", want: 12},

		// 空格处理
		{name: "带空格", expr: " 2 + 3 * 4 ", want: 14},
		{name: "无空格", expr: "2+3*4", want: 14},

		// 小数
		{name: "小数运算", expr: "2.5+3.5", want: 6},
		{name: "小数乘除", expr: "3.0*2.5", want: 7.5},

		// 边界
		{name: "单个数字", expr: "42", want: 42},
		{name: "零", expr: "0*100", want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := calc.Evaluate(tt.expr)
			if err != nil {
				t.Fatalf("Evaluate(%q) 出错: %v", tt.expr, err)
			}
			if got != tt.want {
				t.Errorf("Evaluate(%q) = %v, 期望 %v", tt.expr, got, tt.want)
			}
		})
	}
}

// TestCalculator_EvaluateErrors 测试错误处理
func TestCalculator_EvaluateErrors(t *testing.T) {
	calc := NewCalculator()

	errTests := []struct {
		name string
		expr string
	}{
		{name: "除零", expr: "10/0"},
		{name: "空表达式", expr: ""},
		{name: "括号不匹配1", expr: "(2+3"},
		{name: "括号不匹配2", expr: "2+3)"},
		{name: "非法字符", expr: "2+3&4"},
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := calc.Evaluate(tt.expr)
			if err == nil {
				t.Errorf("Evaluate(%q) 应该返回错误，但没有", tt.expr)
			}
		})
	}
}

// TestStack 测试泛型栈
func TestStack(t *testing.T) {
	t.Run("Push和Pop", func(t *testing.T) {
		s := NewStack[int]()
		s.Push(1)
		s.Push(2)
		s.Push(3)

		v, _ := s.Pop()
		if v != 3 {
			t.Errorf("期望 3, 得到 %d", v)
		}
		v, _ = s.Pop()
		if v != 2 {
			t.Errorf("期望 2, 得到 %d", v)
		}
	})

	t.Run("Peek不出栈", func(t *testing.T) {
		s := NewStack[string]()
		s.Push("hello")
		s.Push("world")

		v, _ := s.Peek()
		if v != "world" {
			t.Errorf("期望 world, 得到 %s", v)
		}
		if s.Len() != 2 {
			t.Errorf("Peek 不应该改变栈长度")
		}
	})

	t.Run("空栈Pop报错", func(t *testing.T) {
		s := NewStack[float64]()
		_, err := s.Pop()
		if err == nil {
			t.Error("空栈 Pop 应该返回错误")
		}
	})

	t.Run("IsEmpty", func(t *testing.T) {
		s := NewStack[rune]()
		if !s.IsEmpty() {
			t.Error("新栈应该为空")
		}
		s.Push('a')
		if s.IsEmpty() {
			t.Error("push 后栈不应该为空")
		}
	})
}
