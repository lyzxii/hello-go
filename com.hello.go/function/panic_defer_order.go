package main

import "fmt"

func main() {
	fmt.Println("=== panic 和 defer 执行顺序详解 ===\n")

	// ============ 1. 基本执行顺序 ============
	fmt.Println("--- 1. 基本执行顺序 ---")
	fmt.Println("调用 basicOrder():")
	basicOrder()
	fmt.Println()

	// ============ 2. defer的LIFO（后进先出）顺序 ============
	fmt.Println("--- 2. defer是LIFO（后进先出）顺序 ---")
	fmt.Println("调用 deferLIFO():")
	deferLIFO()
	fmt.Println()

	// ============ 3. panic触发defer执行 ============
	fmt.Println("--- 3. panic触发defer执行 ---")
	fmt.Println("调用 panicWithDefer():")
	panicWithDefer()
	fmt.Println()

	// ============ 4. 详细的执行步骤 ============
	fmt.Println("--- 4. 详细的执行步骤（带序号） ---")
	fmt.Println("调用 detailedOrder():")
	detailedOrder()
	fmt.Println()

	// ============ 5. 多个defer的执行 ============
	fmt.Println("--- 5. 多个defer遇到panic ---")
	fmt.Println("调用 multipleDeferWithPanic():")
	multipleDeferWithPanic()
	fmt.Println()

	// ============ 6. defer在panic前后的区别 ============
	fmt.Println("--- 6. panic前后注册的defer ---")
	fmt.Println("调用 deferBeforeAfterPanic():")
	deferBeforeAfterPanic()
	fmt.Println()

	// ============ 7. defer中再panic ============
	fmt.Println("--- 7. defer中再次panic ---")
	fmt.Println("调用 panicInDefer():")
	panicInDefer()
	fmt.Println()

	// ============ 8. 嵌套函数的defer ============
	fmt.Println("--- 8. 嵌套函数的defer执行 ---")
	fmt.Println("调用 nestedFunctionDefer():")
	nestedFunctionDefer()
	fmt.Println()

	// ============ 9. defer参数计算时机 ============
	fmt.Println("--- 9. defer参数的计算时机 ---")
	fmt.Println("调用 deferArgumentEvaluation():")
	deferArgumentEvaluation()
	fmt.Println()

	// ============ 10. 完整流程图 ============
	fmt.Println("=== 完整执行流程说明 ===")
	fmt.Println()
	fmt.Println("流程图:")
	fmt.Println("┌──────────────────────────┐")
	fmt.Println("│  1. 函数开始执行         │")
	fmt.Println("└──────────────────────────┘")
	fmt.Println("          ↓")
	fmt.Println("┌──────────────────────────┐")
	fmt.Println("│  2. 遇到defer语句        │")
	fmt.Println("│     - 注册到defer栈       │")
	fmt.Println("│     - 计算参数（立即）    │")
	fmt.Println("│     - 但不执行函数体      │")
	fmt.Println("└──────────────────────────┘")
	fmt.Println("          ↓")
	fmt.Println("┌──────────────────────────┐")
	fmt.Println("│  3. 继续执行函数代码     │")
	fmt.Println("└──────────────────────────┘")
	fmt.Println("          ↓")
	fmt.Println("┌──────────────────────────┐")
	fmt.Println("│  4. 遇到panic或return    │")
	fmt.Println("└──────────────────────────┘")
	fmt.Println("          ↓")
	fmt.Println("┌──────────────────────────┐")
	fmt.Println("│  5. 按LIFO顺序执行defer  │")
	fmt.Println("│     最后注册的最先执行    │")
	fmt.Println("└──────────────────────────┘")
	fmt.Println("          ↓")
	fmt.Println("┌──────────────────────────┐")
	fmt.Println("│  6. 如果有recover        │")
	fmt.Println("│     捕获panic，恢复执行   │")
	fmt.Println("│     否则程序崩溃          │")
	fmt.Println("└──────────────────────────┘")
	fmt.Println()

	// ============ 11. 关键要点总结 ============
	fmt.Println("=== 关键要点 ===")
	fmt.Println()
	fmt.Println("1. defer注册时机：遇到defer语句立即注册（但不执行）")
	fmt.Println("2. defer执行时机：函数return前或panic时")
	fmt.Println("3. defer执行顺序：LIFO（后进先出）像栈一样")
	fmt.Println("4. defer参数计算：注册时就计算（不是执行时）")
	fmt.Println("5. panic会触发：当前函数的所有defer按LIFO执行")
	fmt.Println("6. panic后的代码：不会执行（包括panic后的defer注册）")
	fmt.Println("7. recover捕获：只在defer函数中有效")
	fmt.Println()

	// ============ 12. 实战示例 ============
	fmt.Println("=== 实战示例 ===")
	fmt.Println()
	fmt.Println("示例：资源清理顺序")
	resourceCleanupExample()
	fmt.Println()

	// ============ 13. 类比理解 ============
	fmt.Println("=== 类比理解 ===")
	fmt.Println()
	fmt.Println("defer就像\"待办清单\"：")
	fmt.Println("1. 遇到defer：把任务写在清单上（注册）")
	fmt.Println("2. 继续工作：执行其他代码")
	fmt.Println("3. 下班前：从清单底部往上做任务（LIFO）")
	fmt.Println("4. 遇到panic：紧急情况，立即开始做清单")
	fmt.Println()
	fmt.Println("defer栈示意图：")
	fmt.Println("   注册顺序 →          ← 执行顺序")
	fmt.Println("┌──────────────┐")
	fmt.Println("│  defer 1     │  ← 第一个注册")
	fmt.Println("├──────────────┤")
	fmt.Println("│  defer 2     │")
	fmt.Println("├──────────────┤")
	fmt.Println("│  defer 3     │  ← 最后注册，最先执行")
	fmt.Println("└──────────────┘")
	fmt.Println("     栈顶")
}

// ============ 示例函数 ============

// 1. 基本执行顺序
func basicOrder() {
	fmt.Println("  步骤1: 函数开始")
	
	defer fmt.Println("  步骤4: defer执行（最后）")
	
	fmt.Println("  步骤2: defer注册完成")
	fmt.Println("  步骤3: 函数主体代码")
}

// 2. defer的LIFO顺序
func deferLIFO() {
	fmt.Println("  开始")
	
	defer fmt.Println("  defer 1 (第1个注册，最后执行)")
	defer fmt.Println("  defer 2 (第2个注册，倒数第二)")
	defer fmt.Println("  defer 3 (第3个注册，倒数第三)")
	defer fmt.Println("  defer 4 (第4个注册，最先执行)")
	
	fmt.Println("  结束")
	// 函数返回时，按LIFO执行：4 -> 3 -> 2 -> 1
}

// 3. panic触发defer执行
func panicWithDefer() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("  defer: 捕获到panic: %v\n", r)
		}
	}()
	
	defer fmt.Println("  defer 2: 在recover之前注册")
	
	fmt.Println("  步骤1: panic前的代码")
	panic("发生错误")
	fmt.Println("  步骤2: 这行不会执行")
}

// 4. 详细的执行步骤
func detailedOrder() {
	defer func() {
		fmt.Println("  [执行] defer 1 - 最后注册")
		if r := recover(); r != nil {
			fmt.Printf("  [执行] recover捕获: %v\n", r)
		}
	}()
	fmt.Println("  [注册] defer 1")

	defer fmt.Println("  [执行] defer 2 - 第二个注册")
	fmt.Println("  [注册] defer 2")

	defer fmt.Println("  [执行] defer 3 - 第一个注册")
	fmt.Println("  [注册] defer 3")

	fmt.Println("  [执行] 主体代码")
	panic("触发panic")
	fmt.Println("  [不执行] panic后的代码")
}

// 5. 多个defer遇到panic
func multipleDeferWithPanic() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("  defer 5: 捕获panic: %v\n", r)
		}
	}()
	
	defer fmt.Println("  defer 4: 会执行")
	defer fmt.Println("  defer 3: 会执行")
	defer fmt.Println("  defer 2: 会执行")
	defer fmt.Println("  defer 1: 会执行")
	
	fmt.Println("  触发panic前")
	panic("出错了")
	
	// 下面的defer不会注册
	defer fmt.Println("  defer X: 不会注册，不会执行")
}

// 6. panic前后注册的defer
func deferBeforeAfterPanic() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("  捕获: %v\n", r)
		}
	}()
	
	defer fmt.Println("  defer A: panic前注册，会执行")
	defer fmt.Println("  defer B: panic前注册，会执行")
	
	fmt.Println("  触发panic")
	panic("错误")
	
	// panic后的代码都不会执行
	defer fmt.Println("  defer C: panic后注册，不会执行")
	fmt.Println("  这行也不会执行")
}

// 7. defer中再次panic
func panicInDefer() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("  最外层recover: %v\n", r)
		}
	}()
	
	defer func() {
		fmt.Println("  defer 2: 执行")
		panic("defer中的panic")  // 会覆盖前面的panic
	}()
	
	defer func() {
		fmt.Println("  defer 1: 执行")
	}()
	
	panic("第一个panic")
}

// 8. 嵌套函数的defer
func nestedFunctionDefer() {
	defer fmt.Println("  外层函数 defer")
	
	fmt.Println("  外层函数开始")
	innerFunction()
	fmt.Println("  外层函数结束")
}

func innerFunction() {
	defer fmt.Println("    内层函数 defer")
	fmt.Println("    内层函数执行")
}

// 9. defer参数的计算时机
func deferArgumentEvaluation() {
	x := 10
	
	// defer注册时就计算参数（x=10）
	defer fmt.Printf("  defer中x的值: %d (注册时是10)\n", x)
	
	x = 20
	fmt.Printf("  修改后x的值: %d\n", x)
	
	// 闭包方式，执行时才获取x的值
	defer func() {
		fmt.Printf("  闭包中x的值: %d (执行时是20)\n", x)
	}()
}

// 实战示例：资源清理
func resourceCleanupExample() {
	fmt.Println("示例：打开多个资源")
	
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("  错误恢复: %v\n", r)
		}
	}()
	
	// 打开资源1
	fmt.Println("  1. 打开数据库连接")
	defer fmt.Println("  4. 关闭数据库连接 (最先打开，最后关闭)")
	
	// 打开资源2
	fmt.Println("  2. 打开文件")
	defer fmt.Println("  3. 关闭文件 (后打开，先关闭)")
	
	// 模拟处理
	fmt.Println("  处理数据...")
	
	// 正常结束，defer按LIFO顺序清理资源
}

// ============ 补充：时间线演示 ============
func init() {
	// 这个函数演示完整的时间线
	if false {  // 不实际执行，仅作文档
		timelineDemo()
	}
}

func timelineDemo() {
	fmt.Println("=== 时间线演示 ===")
	fmt.Println()
	fmt.Println("时刻 | 事件")
	fmt.Println("-----|----------------------------------------")
	fmt.Println("T1   | 函数开始执行")
	fmt.Println("T2   | 遇到 defer A，注册到栈（不执行）")
	fmt.Println("T3   | 遇到 defer B，注册到栈（不执行）")
	fmt.Println("T4   | 遇到 defer C，注册到栈（不执行）")
	fmt.Println("T5   | 执行普通代码")
	fmt.Println("T6   | 遇到 panic（或 return）")
	fmt.Println("T7   | 停止执行后续代码")
	fmt.Println("T8   | 执行 defer C（最后注册）")
	fmt.Println("T9   | 执行 defer B")
	fmt.Println("T10  | 执行 defer A（最先注册）")
	fmt.Println("T11  | 如果有recover，恢复；否则崩溃")
	fmt.Println()
	
	fmt.Println("defer栈的变化:")
	fmt.Println()
	fmt.Println("T2: [A]")
	fmt.Println("T3: [A, B]")
	fmt.Println("T4: [A, B, C]")
	fmt.Println("T8: [A, B]     ← 弹出C并执行")
	fmt.Println("T9: [A]        ← 弹出B并执行")
	fmt.Println("T10: []        ← 弹出A并执行")
}
