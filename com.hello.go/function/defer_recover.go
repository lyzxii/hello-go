package main

import (
	"fmt"
)

func main() {
	fmt.Println("=== Go语言 defer + recover 错误捕获 ===\n")

	// recover() 函数允许程序管理恐慌过程中的Go程，在defer函数中，执行recover调用会取回传至panic调用的错误值

	// ============ 1. 核心概念 ============
	fmt.Println("--- 1. 核心概念 ---")
	fmt.Println("panic:   运行时错误，类似Java的throw Exception")
	fmt.Println("recover: 捕获panic，类似Java的catch")
	fmt.Println("defer:   延迟执行，必须配合defer使用recover")
	fmt.Println()

	// ============ 2. panic是什么 ============
	fmt.Println("--- 2. panic演示（会导致程序崩溃） ---")
	fmt.Println("注释掉的panic示例:")
	fmt.Println("  panic(\"发生严重错误\")  // 这会让程序崩溃")
	fmt.Println()
	// 不能直接演示，否则程序会崩溃
	panic("这会让程序崩溃")

	// ============ 3. 基本用法：defer + recover ============
	fmt.Println("--- 3. 基本用法：defer + recover ---")

	fmt.Println("调用可能panic的函数:")
	safeDivide(10, 2)
	safeDivide(10, 0) // 这个会panic，但被recover捕获
	fmt.Println("程序继续执行，没有崩溃！")
	fmt.Println()

	// ============ 4. defer + recover 详细解析 ============
	fmt.Println("--- 4. defer + recover 详细解析 ---")
	fmt.Println()
	fmt.Println("执行顺序:")
	demonstrateOrder()
	fmt.Println()

	// ============ 5. recover返回值 ============
	fmt.Println("--- 5. recover返回值 ---")
	recoverWithValue()
	fmt.Println()

	// ============ 6. 多层defer ============
	fmt.Println("--- 6. 多层defer（LIFO执行） ---")
	multipleDefer()
	fmt.Println()

	// ============ 7. 只在defer中调用recover有效 ============
	fmt.Println("--- 7. recover只在defer中有效 ---")
	wrongRecoverUsage()
	fmt.Println()

	// ============ 8. 实际应用示例 ============
	fmt.Println("--- 8. 实际应用示例 ---")

	fmt.Println("示例1: 数组越界保护")
	safeArrayAccess()
	fmt.Println()

	fmt.Println("示例2: HTTP服务器中间件")
	httpMiddlewareExample()
	fmt.Println()

	fmt.Println("示例3: Goroutine保护")
	safeGoroutineExample()
	fmt.Println()

	// ============ 9. 自定义panic信息 ============
	fmt.Println("--- 9. 自定义panic信息 ---")
	customPanicExample()
	fmt.Println()

	// ============ 10. panic vs error ============
	fmt.Println("--- 10. panic vs error 的选择 ---")
	fmt.Println()
	fmt.Println("使用error（推荐）：")
	fmt.Println("  - 预期中的错误（文件不存在、网络超时等）")
	fmt.Println("  - 业务逻辑错误")
	fmt.Println("  - 用户输入错误")
	fmt.Println()
	fmt.Println("使用panic（少用）：")
	fmt.Println("  - 程序无法继续运行的严重错误")
	fmt.Println("  - 编程错误（数组越界、空指针等）")
	fmt.Println("  - 初始化失败")
	fmt.Println()

	// ============ Go vs Java 对比 ============
	fmt.Println("=== Go vs Java 异常处理对比 ===\n")

	fmt.Println("--- Go的方式 ---")
	fmt.Println("func riskyFunction() {")
	fmt.Println("    defer func() {")
	fmt.Println("        if r := recover(); r != nil {")
	fmt.Println("            fmt.Println(\"捕获panic:\", r)")
	fmt.Println("        }")
	fmt.Println("    }()")
	fmt.Println("    ")
	fmt.Println("    panic(\"出错了\")  // 类似throw")
	fmt.Println("}")
	fmt.Println()

	fmt.Println("--- Java的方式 ---")
	fmt.Println("void riskyFunction() {")
	fmt.Println("    try {")
	fmt.Println("        throw new Exception(\"出错了\");")
	fmt.Println("    } catch (Exception e) {")
	fmt.Println("        System.out.println(\"捕获异常: \" + e.getMessage());")
	fmt.Println("    }")
	fmt.Println("}")
	fmt.Println()

	// ============ 11. 对比表格 ============
	fmt.Println("--- 对比表格 ---")
	fmt.Println()
	fmt.Println("| 特性          | Go              | Java            |")
	fmt.Println("|--------------|-----------------|-----------------|")
	fmt.Println("| 抛出异常      | panic()         | throw           |")
	fmt.Println("| 捕获异常      | recover()       | catch           |")
	fmt.Println("| 必须配合      | defer           | try块           |")
	fmt.Println("| 推荐使用频率  | 很少            | 常用            |")
	fmt.Println("| 主要错误处理  | 返回error       | 异常            |")
	fmt.Println()

	// ============ 12. 完整模板 ============
	fmt.Println("--- 完整模板（复制使用） ---")
	fmt.Println()
	fmt.Println("func safeFunction() {")
	fmt.Println("    // 步骤1: 设置defer + recover")
	fmt.Println("    defer func() {")
	fmt.Println("        if r := recover(); r != nil {")
	fmt.Println("            // 步骤2: 处理panic")
	fmt.Println("            fmt.Printf(\"捕获panic: %v\\n\", r)")
	fmt.Println("            // 可以记录日志、清理资源等")
	fmt.Println("        }")
	fmt.Println("    }()")
	fmt.Println("    ")
	fmt.Println("    // 步骤3: 可能panic的代码")
	fmt.Println("    // ... 你的代码")
	fmt.Println("}")
	fmt.Println()

	// ============ 13. 注意事项 ============
	fmt.Println("=== 注意事项 ===")
	fmt.Println()
	fmt.Println("1. recover必须在defer函数中直接调用")
	fmt.Println("2. recover只能捕获当前goroutine的panic")
	fmt.Println("3. 不要滥用panic，优先使用error")
	fmt.Println("4. panic会停止当前函数执行，但defer会执行")
	fmt.Println("5. 未被recover的panic会导致程序崩溃")
	fmt.Println()

	// ============ 14. 最佳实践 ============
	fmt.Println("=== 最佳实践 ===")
	bestPracticeExample()
}

// ============ 函数示例 ============

// 基本示例：安全除法
func safeDivide(a, b int) {
	// defer + 匿名函数 + recover
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("  捕获到panic: %v\n", r)
			fmt.Printf("  除法失败，但程序继续运行\n")
		}
	}()

	// 可能panic的代码
	if b == 0 {
		panic("除数不能为0")
	}
	result := a / b
	fmt.Printf("  %d / %d = %d\n", a, b, result)
}

// 演示执行顺序
func demonstrateOrder() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("  4. recover捕获到panic:", r)
		}
		fmt.Println("  5. defer函数执行完毕")
	}()

	fmt.Println("  1. 函数开始执行")
	fmt.Println("  2. 准备panic")
	panic("这是一个panic")
	fmt.Println("  3. 这行不会执行（panic后停止）")
}

// recover返回值
func recoverWithValue() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("  recover返回值: %v (类型: %T)\n", r, r)

			// 可以类型断言
			if msg, ok := r.(string); ok {
				fmt.Printf("  panic消息是字符串: %s\n", msg)
			}
		}
	}()

	panic("这是panic消息")
}

// 多层defer
func multipleDefer() {
	defer fmt.Println("  defer 1: 最后执行")
	defer fmt.Println("  defer 2: 倒数第二")
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("  defer 3: 捕获panic: %v\n", r)
		}
	}()
	defer fmt.Println("  defer 4: 倒数第四")

	fmt.Println("  函数主体")
	panic("多层defer测试")
}

// 错误的recover用法
func wrongRecoverUsage() {
	// 错误：不在defer中调用recover
	if r := recover(); r != nil {
		fmt.Println("  这不会捕获panic")
	}

	// 正确的方式
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("  正确：在defer中调用recover")
		}
	}()

	fmt.Println("  wrongRecoverUsage执行")
}

// 示例1: 数组越界保护
func safeArrayAccess() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("  捕获到数组越界: %v\n", r)
		}
	}()

	arr := [3]int{1, 2, 3}
	fmt.Printf("  arr[0] = %d\n", arr[0])
	fmt.Printf("  arr[10] = %d\n", arr[10]) // 越界，会panic
}

// 示例2: HTTP服务器中间件
func httpMiddlewareExample() {
	// 模拟HTTP处理函数
	handleRequest := func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("  HTTP请求panic，返回500: %v\n", r)
				// 实际代码会返回HTTP 500错误
			}
		}()

		fmt.Println("  处理HTTP请求...")
		panic("数据库连接失败")
	}

	handleRequest()
	fmt.Println("  服务器继续运行")
}

// 示例3: Goroutine保护
func safeGoroutineExample() {
	// 启动一个新的goroutine（类似Java的new Thread().start()）
	// 注意：每个goroutine需要自己的recover
	go func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("  Goroutine panic被捕获: %v\n", r)
			}
		}()

		fmt.Println("  Goroutine开始")
		panic("Goroutine中的panic")
	}()

	// 等待goroutine执行（简化）
	fmt.Println("  主goroutine继续")
}

// 自定义panic信息
func customPanicExample() {
	defer func() {
		if r := recover(); r != nil {
			// 可以传递任何类型
			switch v := r.(type) {
			case string:
				fmt.Printf("  字符串panic: %s\n", v)
			case int:
				fmt.Printf("  整数panic: %d\n", v)
			case error:
				fmt.Printf("  错误panic: %v\n", v)
			default:
				fmt.Printf("  其他类型panic: %v\n", v)
			}
		}
	}()

	// 可以panic任何类型
	panic("字符串panic")
	// panic(404)
	// panic(fmt.Errorf("错误对象"))
}

// 最佳实践示例
func bestPracticeExample() {
	fmt.Println("最佳实践：结合error和panic")
	fmt.Println()

	// 方式1: 优先使用error（推荐）
	result1, err := divide(10, 2)
	if err != nil {
		fmt.Printf("  方式1: 错误 - %v\n", err)
	} else {
		fmt.Printf("  方式1: 结果 = %d\n", result1)
	}

	// 方式2: 使用panic（少用）
	result2 := mustDivide(10, 2)
	fmt.Printf("  方式2: 结果 = %d\n", result2)

	// 方式3: 在最外层捕获panic（推荐）
	protectedFunction()
}

// 返回error（推荐方式）
func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("除数不能为0")
	}
	return a / b, nil
}

// panic方式（命名以must开头表示会panic）
func mustDivide(a, b int) int {
	if b == 0 {
		panic("除数不能为0")
	}
	return a / b
}

// 在外层保护，defer最后执行，recover 可以获取error
func protectedFunction() {
	defer func() {
		// if 初始化 判断 { 代码块 }
		if r := recover(); r != nil {
			fmt.Printf("  最外层捕获: %v\n", r)
		}
	}()

	fmt.Println("  执行受保护的代码")
	riskyOperation()
	fmt.Println("  代码继续执行")
}

// 内置函数panic 会停止当前Go程的正常执行，当一个函数调用panic方法时，这个函数会立刻停止，并且这个函数的defer的所有函数
// 先入后出的执行后，返回给调用者，直到该Go程所有函数按照相反的顺序停止执行，
func riskyOperation() {
	// 内部可能panic，外层会捕获
	panic("内部操作失败")
}

// 输出顺序： 1 → 2 → 3
func demo() {
	fmt.Println("1. 开始")

	defer fmt.Println("3. defer A") // 立即注册，但不执行

	fmt.Println("2. 继续")

	panic("错误")
	// panic后不会执行
	defer fmt.Println("永远不会注册")
}

// 输出顺序： 主体代码 → defer 3 → defer 2 → defer 1 → panic传播或程序崩溃
func example() {
	defer fmt.Println("defer 1") // 第1个注册
	defer fmt.Println("defer 2") // 第2个注册
	defer fmt.Println("defer 3") // 第3个注册

	fmt.Println("主体代码")
	panic("出错了")

	fmt.Println("这行不执行")
}
