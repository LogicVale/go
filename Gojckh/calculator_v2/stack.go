package main

import (
	"fmt"
	"sync"
)

// Stack 是一个泛型栈数据结构
// T 可以是任意类型：float64（操作数栈）、rune（运算符栈）等
type Stack[T any] struct {
	data []T
	mu   sync.Mutex // 互斥锁，保证并发安全（处理并发表达式时使用）
}

// NewStack 创建一个新的空栈
// 等价于 make([]T, 0)，但封装在结构体中
func NewStack[T any]() *Stack[T] {
	return &Stack[T]{
		data: make([]T, 0),
	}
}

// Push 将元素压入栈顶
func (s *Stack[T]) Push(v T) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data = append(s.data, v)
}

// Pop 弹出并返回栈顶元素
// 如果栈为空，返回错误
func (s *Stack[T]) Pop() (T, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.data) == 0 {
		var zero T
		return zero, fmt.Errorf("stack is empty")
	}
	top := s.data[len(s.data)-1]
	s.data = s.data[:len(s.data)-1]
	return top, nil
}

// Peek 查看栈顶元素但不弹出
func (s *Stack[T]) Peek() (T, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.data) == 0 {
		var zero T
		return zero, fmt.Errorf("stack is empty")
	}
	return s.data[len(s.data)-1], nil
}

// IsEmpty 判断栈是否为空
func (s *Stack[T]) IsEmpty() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.data) == 0
}

// Len 返回栈中元素个数
func (s *Stack[T]) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.data)
}
