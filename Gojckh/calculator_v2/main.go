package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

func main() {
	// 根据命令行参数决定模式
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "file":
			// 文件模式：从文件读取表达式，并发求值
			if len(os.Args) < 3 {
				fmt.Println("用法: go run . file <文件名>")
				return
			}
			runFileMode(os.Args[2])
			return
		case "concurrent":
			// 演示并发模式
			runConcurrentDemo()
			return
		}
	}

	// 默认交互模式
	runInteractiveMode()
}

// ========== 交互模式 ==========
func runInteractiveMode() {
	fmt.Println("=== 算术表达式求值器 v2 (双栈算法) ===")
	fmt.Println("支持的运算符: +, -, *, /, 括号 ()")
	fmt.Println("输入 exit 或 quit 退出")
	fmt.Println()

	calc := NewCalculator()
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

		result, err := calc.Evaluate(input)
		if err != nil {
			fmt.Printf("错误: %v\n\n", err)
		} else {
			if result == float64(int64(result)) {
				fmt.Printf("结果: %d\n\n", int64(result))
			} else {
				fmt.Printf("结果: %g\n\n", result)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "读取输入出错: %v\n", err)
		os.Exit(1)
	}
}

// ========== 文件模式 ==========

// ExpressionResult 存储一个表达式的求值结果
type ExpressionResult struct {
	Expr   string  // 原始表达式
	Result float64 // 计算结果
	Err    error   // 错误信息（nil 表示成功）
}

// runFileMode 从文件读取表达式，使用 goroutine 并发求值
// 演示：文件 I/O + goroutine + channel + sync.WaitGroup + context 超时控制
func runFileMode(filename string) {
	// 1. 打开文件并读取所有行
	file, err := os.Open(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "打开文件失败: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	var expressions []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" && !strings.HasPrefix(line, "#") { // 跳过空行和注释
			expressions = append(expressions, line)
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "读取文件失败: %v\n", err)
		os.Exit(1)
	}

	if len(expressions) == 0 {
		fmt.Println("文件中没有有效的表达式")
		return
	}

	fmt.Printf("从文件读取到 %d 个表达式，开始并发求值...\n\n", len(expressions))

	// 2. 使用 context 设置超时（防止某个表达式计算卡死）
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 3. channel 用于收集结果
	results := make(chan ExpressionResult, len(expressions))

	// 4. WaitGroup 等待所有 goroutine 完成
	var wg sync.WaitGroup

	// 5. 启动 goroutine 并发求值每个表达式
	for _, expr := range expressions {
		wg.Add(1)
		// 闭包传参避免循环变量捕获问题
		go func(e string) {
			defer wg.Done()
			result := evaluateWithContext(ctx, e)
			results <- result
		}(expr)
	}

	// 6. 另起一个 goroutine 等所有 worker 完成后关闭 channel
	go func() {
		wg.Wait()
		close(results)
	}()

	// 7. 从 channel 收集结果
	successCount := 0
	failCount := 0
	for r := range results {
		if r.Err != nil {
			failCount++
			fmt.Printf("[失败] %s → 错误: %v\n", r.Expr, r.Err)
		} else {
			successCount++
			if r.Result == float64(int64(r.Result)) {
				fmt.Printf("[成功] %s = %d\n", r.Expr, int64(r.Result))
			} else {
				fmt.Printf("[成功] %s = %g\n", r.Expr, r.Result)
			}
		}
	}

	fmt.Printf("\n总计: %d 个表达式, 成功 %d, 失败 %d\n", len(expressions), successCount, failCount)
}

// evaluateWithContext 带 context 超时控制的求值
// 通过 goroutine + select 实现超时检测
func evaluateWithContext(ctx context.Context, expr string) ExpressionResult {
	calc := NewCalculator()

	// 用 channel 接收计算结果
	type evalResult struct {
		val float64
		err error
	}
	done := make(chan evalResult, 1)

	go func() {
		val, err := calc.Evaluate(expr)
		done <- evalResult{val, err}
	}()

	select {
	case <-ctx.Done():
		return ExpressionResult{Expr: expr, Err: fmt.Errorf("计算超时或已取消")}
	case r := <-done:
		return ExpressionResult{Expr: expr, Result: r.val, Err: r.err}
	}
}

// ========== 并发演示模式 ==========
func runConcurrentDemo() {
	expressions := []string{
		"2+3*4",
		"(10-3)*2",
		"100/(4+1)",
		"15*3-20/2",
		"1+2+3+4+5",
	}

	fmt.Println("=== 并发求值演示 ===")
	fmt.Printf("对 %d 个表达式同时求值:\n", len(expressions))
	fmt.Println(strings.Repeat("-", 40))

	calc := NewCalculator()

	// 使用 WaitGroup 等待所有 goroutine 完成
	var wg sync.WaitGroup
	// 使用 channel 收集结果
	results := make(chan ExpressionResult, len(expressions))

	start := time.Now()

	for _, expr := range expressions {
		wg.Add(1)
		go func(e string) {
			defer wg.Done()
			val, err := calc.Evaluate(e)
			results <- ExpressionResult{Expr: e, Result: val, Err: err}
		}(expr)
	}

	wg.Wait()
	close(results)

	elapsed := time.Since(start)

	for r := range results {
		if r.Err != nil {
			fmt.Printf("  %s → 错误: %v\n", r.Expr, r.Err)
		} else {
			fmt.Printf("  %s = %g\n", r.Expr, r.Result)
		}
	}

	fmt.Println(strings.Repeat("-", 40))
	fmt.Printf("并发处理 %d 个表达式，总耗时: %v\n", len(expressions), elapsed)
	fmt.Println("（每个表达式在独立 goroutine 中由独立的 Calculator 实例求值，互不干扰）")
}
