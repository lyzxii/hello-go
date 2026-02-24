package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("=== Goroutine 中的 panic 和 recover ===\n")

	// ============ 1. 什么是Goroutine ============
	fmt.Println("--- 1. 什么是Goroutine ---")
	fmt.Println("Goroutine = Go的轻量级线程")
	fmt.Println("类似Java的Thread，但更轻量")
	fmt.Println("使用 'go' 关键字启动")
	fmt.Println()

	// ============ 2. 基本Goroutine示例 ============
	fmt.Println("--- 2. 基本Goroutine ---")
	
	// 主goroutine（main函数）
	fmt.Println("主goroutine: 开始")
	
	// 启动一个新的goroutine
	go func() {
		fmt.Println("  子goroutine: 执行")
	}()
	
	time.Sleep(100 * time.Millisecond)  // 等待子goroutine执行
	fmt.Println("主goroutine: 结束")
	fmt.Println()

	// ============ 3. Goroutine中的panic（危险） ============
	fmt.Println("--- 3. Goroutine中的panic（无保护） ---")
	fmt.Println("如果goroutine panic且没有recover，整个程序会崩溃！")
	fmt.Println("（这里注释掉了，否则程序会崩溃）")
	fmt.Println()
	
	// 危险示例（注释掉）
	/*
	go func() {
		panic("子goroutine panic了")
	}()
	time.Sleep(100 * time.Millisecond)
	fmt.Println("这行永远不会执行，因为程序崩溃了")
	*/

	// ============ 4. 详细解析原始代码 ============
	fmt.Println("--- 4. 详细解析：Goroutine + defer + recover ---")
	fmt.Println()
	
	fmt.Println("代码结构分析:")
	fmt.Println("go func() {              // 启动新的goroutine")
	fmt.Println("    defer func() {       // 在这个goroutine中注册defer")
	fmt.Println("        if r := recover(); r != nil {  // 捕获panic")
	fmt.Println("            fmt.Println(\"捕获:\", r)")
	fmt.Println("        }")
	fmt.Println("    }()")
	fmt.Println("    ")
	fmt.Println("    panic(\"错误\")       // 这个goroutine panic")
	fmt.Println("}()                      // 立即执行匿名函数")
	fmt.Println()

	// ============ 5. 执行原始代码 ============
	fmt.Println("--- 5. 执行原始代码 ---")
	safeGoroutineExample()
	time.Sleep(100 * time.Millisecond)  // 等待goroutine完成
	fmt.Println()

	// ============ 6. 分步执行演示 ============
	fmt.Println("--- 6. 分步执行演示 ---")
	stepByStepDemo()
	time.Sleep(200 * time.Millisecond)
	fmt.Println()

	// ============ 7. 主goroutine无法捕获子goroutine的panic ============
	fmt.Println("--- 7. 主goroutine的recover无法捕获子goroutine的panic ---")
	wrongWayDemo()
	time.Sleep(100 * time.Millisecond)
	fmt.Println()

	// ============ 8. 多个Goroutine的保护 ============
	fmt.Println("--- 8. 多个Goroutine都需要保护 ---")
	multipleGoroutines()
	time.Sleep(300 * time.Millisecond)
	fmt.Println()

	// ============ 9. 实际应用场景 ============
	fmt.Println("--- 9. 实际应用场景 ---")
	fmt.Println("示例1: Web服务器处理请求")
	webServerExample()
	time.Sleep(200 * time.Millisecond)
	fmt.Println()

	fmt.Println("示例2: 并发任务处理")
	taskProcessingExample()
	time.Sleep(300 * time.Millisecond)
	fmt.Println()

	// ============ 10. Go vs Java 对比 ============
	fmt.Println("=== Go vs Java 并发对比 ===\n")
	
	fmt.Println("--- Go的Goroutine ---")
	fmt.Println("// 启动goroutine")
	fmt.Println("go func() {")
	fmt.Println("    defer func() {")
	fmt.Println("        if r := recover(); r != nil {")
	fmt.Println("            // 捕获panic")
	fmt.Println("        }")
	fmt.Println("    }()")
	fmt.Println("    // 执行任务")
	fmt.Println("}()")
	fmt.Println()

	fmt.Println("--- Java的Thread ---")
	fmt.Println("// 启动线程")
	fmt.Println("new Thread(() -> {")
	fmt.Println("    try {")
	fmt.Println("        // 执行任务")
	fmt.Println("    } catch (Exception e) {")
	fmt.Println("        // 捕获异常")
	fmt.Println("    }")
	fmt.Println("}).start();")
	fmt.Println()

	// ============ 11. 关键要点 ============
	fmt.Println("=== 关键要点 ===")
	fmt.Println()
	fmt.Println("1. Goroutine是独立的执行单元")
	fmt.Println("2. 每个goroutine的panic是独立的")
	fmt.Println("3. 主goroutine无法捕获子goroutine的panic")
	fmt.Println("4. 每个goroutine必须有自己的recover")
	fmt.Println("5. 未捕获的panic会导致整个程序崩溃")
	fmt.Println("6. 使用go关键字启动新的goroutine")
	fmt.Println()

	// ============ 12. 最佳实践 ============
	fmt.Println("=== 最佳实践 ===")
	bestPracticeExample()
	time.Sleep(200 * time.Millisecond)
	fmt.Println()

	fmt.Println("程序正常结束（所有goroutine都被保护了）")
}

// ============ 示例函数 ============

// 原始代码
func safeGoroutineExample() {
	fmt.Println("执行 safeGoroutineExample:")
	
	// go关键字：启动一个新的goroutine
	go func() {  // 匿名函数
		// 这个defer只保护当前goroutine
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("  [子goroutine] 捕获panic: %v\n", r)
			}
		}()

		fmt.Println("  [子goroutine] 开始执行")
		panic("Goroutine中的panic")  // 触发panic
		fmt.Println("  [子goroutine] 这行不会执行")
	}()  // () 表示立即执行匿名函数

	// 主goroutine继续执行（不会被子goroutine的panic影响）
	fmt.Println("  [主goroutine] 继续执行")
}

// 分步演示
func stepByStepDemo() {
	fmt.Println("步骤1: 主goroutine开始")
	
	go func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println("  步骤4: 子goroutine的defer捕获panic")
			}
		}()
		
		fmt.Println("  步骤2: 子goroutine开始")
		panic("错误")
		fmt.Println("  步骤X: 这行不会执行")
	}()
	
	fmt.Println("步骤3: 主goroutine继续（不等子goroutine）")
	
	// 实际输出顺序可能是: 1 -> 2 -> 3 -> 4 或 1 -> 3 -> 2 -> 4
	// 因为goroutine是并发执行的
}

// 错误的方式：主goroutine的recover无法捕获子goroutine的panic
func wrongWayDemo() {
	fmt.Println("错误示例：主goroutine的recover无法保护子goroutine")
	
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("  主goroutine的recover（这个不会捕获到）")
		}
	}()
	
	go func() {
		// 没有recover，这个panic会导致程序崩溃
		// 主goroutine的recover无法捕获它
		fmt.Println("  [子goroutine] 如果panic，程序会崩溃")
		// panic("测试")  // 取消注释会导致程序崩溃
	}()
	
	fmt.Println("  [主goroutine] 继续")
}

// 多个goroutine的保护
func multipleGoroutines() {
	fmt.Println("启动3个goroutine，每个都有自己的recover:")
	
	// Goroutine 1
	go func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("  Goroutine-1 捕获: %v\n", r)
			}
		}()
		panic("错误1")
	}()
	
	// Goroutine 2
	go func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("  Goroutine-2 捕获: %v\n", r)
			}
		}()
		panic("错误2")
	}()
	
	// Goroutine 3
	go func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("  Goroutine-3 捕获: %v\n", r)
			}
		}()
		fmt.Println("  Goroutine-3 正常执行")
	}()
	
	fmt.Println("  主goroutine继续执行")
}

// 实际应用：Web服务器
func webServerExample() {
	fmt.Println("模拟Web服务器处理3个请求:")
	
	// 请求1
	go handleRequest(1, false)
	
	// 请求2（会panic）
	go handleRequest(2, true)
	
	// 请求3
	go handleRequest(3, false)
	
	fmt.Println("  [服务器] 继续接受新请求")
}

func handleRequest(id int, shouldPanic bool) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("  [请求%d] 错误被捕获: %v，返回500\n", id, r)
		}
	}()
	
	fmt.Printf("  [请求%d] 开始处理\n", id)
	
	if shouldPanic {
		panic(fmt.Sprintf("请求%d处理失败", id))
	}
	
	fmt.Printf("  [请求%d] 处理成功\n", id)
}

// 实际应用：并发任务处理
func taskProcessingExample() {
	fmt.Println("处理3个任务，每个任务在独立的goroutine中:")
	
	tasks := []string{"任务A", "任务B", "任务C"}
	
	for i, task := range tasks {
		taskID := i + 1
		taskName := task
		
		go func() {
			defer func() {
				if r := recover(); r != nil {
					fmt.Printf("  [%s] 失败: %v\n", taskName, r)
				}
			}()
			
			fmt.Printf("  [%s] 开始执行\n", taskName)
			
			if taskID == 2 {
				panic("数据库连接失败")
			}
			
			fmt.Printf("  [%s] 完成\n", taskName)
		}()
	}
}

// 最佳实践：封装安全的goroutine启动器
func bestPracticeExample() {
	fmt.Println("最佳实践：使用包装函数启动goroutine")
	
	// 方式1: 直接使用（每次都写defer）
	go func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("  方式1: 捕获 %v\n", r)
			}
		}()
		panic("错误1")
	}()
	
	// 方式2: 使用包装函数（推荐）
	SafeGo(func() {
		panic("错误2")
	})
	
	SafeGo(func() {
		fmt.Println("  方式2: 正常执行")
	})
}

// 安全的goroutine启动器
func SafeGo(fn func()) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("  [SafeGo] 捕获panic: %v\n", r)
				// 可以添加日志记录、告警等
			}
		}()
		fn()
	}()
}

// ============ 补充说明 ============

func init() {
	// 图解说明（不实际执行）
	if false {
		visualExplanation()
	}
}

func visualExplanation() {
	fmt.Println("=== 图解说明 ===")
	fmt.Println()
	fmt.Println("Goroutine 结构:")
	fmt.Println()
	fmt.Println("主Goroutine (main):")
	fmt.Println("┌──────────────────────┐")
	fmt.Println("│  主函数代码          │")
	fmt.Println("│  go func() {...}()   │ ← 启动子goroutine")
	fmt.Println("│  继续执行其他代码    │")
	fmt.Println("└──────────────────────┘")
	fmt.Println()
	fmt.Println("子Goroutine:")
	fmt.Println("┌──────────────────────┐")
	fmt.Println("│  defer + recover     │ ← 保护这个goroutine")
	fmt.Println("│  执行任务代码        │")
	fmt.Println("│  可能panic          │")
	fmt.Println("└──────────────────────┘")
	fmt.Println()
	fmt.Println("关键点:")
	fmt.Println("- 每个goroutine是独立的")
	fmt.Println("- panic不会跨goroutine传播")
	fmt.Println("- 每个goroutine需要自己的recover")
}
