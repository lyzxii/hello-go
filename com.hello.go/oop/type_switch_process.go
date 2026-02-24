package main

import "fmt"

func main() {
	fmt.Println("=== type switch 完整流程解析 ===\n")

	// ============ 1. 完整流程 ============
	fmt.Println("--- 1. switch v := i.(type) 做了什么 ---")
	fmt.Println()
	fmt.Println("这条语句做了两件事:")
	fmt.Println("  1. 判断 i 的实际类型")
	fmt.Println("  2. 把 i 的值赋给 v（并转换类型）")
	fmt.Println()

	// ============ 2. 详细示例 ============
	fmt.Println("--- 2. 详细执行过程 ---")
	fmt.Println()

	var i interface{} = "hello"
	fmt.Println("步骤1: var i interface{} = \"hello\"")
	fmt.Println("       i存储的值: \"hello\"")
	fmt.Println("       i的实际类型: string")
	fmt.Println()

	fmt.Println("步骤2: switch v := i.(type)")
	fmt.Println("       判断i的实际类型是什么")
	fmt.Println("       是string? int? float64? ...")
	fmt.Println()

	fmt.Println("步骤3: 找到匹配的case")
	switch v := i.(type) {
	case string:
		fmt.Println("       匹配到 case string:")
		fmt.Println("       - i的类型是string，匹配成功")
		fmt.Println("       - v = i的值（\"hello\"）")
		fmt.Println("       - v的类型变成string")
		fmt.Printf("       实际执行: v = %s (类型: %T)\n", v, v)
	case int:
		fmt.Println("       case int:")
		fmt.Println("       - i的类型不是int，跳过")
	}
	fmt.Println()

	// ============ 3. 你的理解纠正 ============
	fmt.Println("--- 3. 你的理解纠正 ---")
	fmt.Println()
	fmt.Println("你说: \"switch v 就是获取v的类型\"")
	fmt.Println("纠正: switch v := i.(type) 是获取 i 的类型，不是v的")
	fmt.Println()
	fmt.Println("准确的说法:")
	fmt.Println("  1. 判断 i 的类型")
	fmt.Println("  2. 根据类型进入对应的 case")
	fmt.Println("  3. 把 i 的值赋给 v")
	fmt.Println("  4. v 在每个 case 中类型不同")
	fmt.Println()

	// ============ 4. 流程图 ============
	fmt.Println("--- 4. 完整流程图 ---")
	fmt.Println()
	fmt.Println("var i interface{} = \"hello\"")
	fmt.Println("        ↓")
	fmt.Println("switch v := i.(type)  ← 判断i的类型")
	fmt.Println("        ↓")
	fmt.Println("i的类型是什么？")
	fmt.Println("        ↓")
	fmt.Println("┌───────┴────────┐")
	fmt.Println("↓                ↓")
	fmt.Println("string?          int?")
	fmt.Println("是               否")
	fmt.Println("↓                ↓")
	fmt.Println("case string:     case int:")
	fmt.Println("v = \"hello\"      跳过")
	fmt.Println("v的类型=string")
	fmt.Println("↓")
	fmt.Println("使用v（v就是\"hello\"）")
	fmt.Println()

	// ============ 5. 多个例子 ============
	fmt.Println("--- 5. 多个例子演示 ---")
	fmt.Println()

	testTypeSwitch("hello")
	testTypeSwitch(123)
	testTypeSwitch(3.14)
	testTypeSwitch(true)
	fmt.Println()

	// ============ 6. v在不同case中的类型 ============
	fmt.Println("--- 6. v在不同case中的类型自动变化 ---")
	fmt.Println()

	var data interface{} = 42

	switch v := data.(type) {
	case string:
		// 在这个分支，v是string类型
		fmt.Println("进入string分支:")
		fmt.Printf("  v的类型: %T\n", v)
		// 可以用string的方法
		// len(v), v + "abc" 等
	case int:
		// 在这个分支，v是int类型
		fmt.Println("进入int分支:")
		fmt.Printf("  v的类型: %T\n", v)
		fmt.Printf("  v的值: %d\n", v)
		// 可以用int的运算
		fmt.Printf("  v可以做运算: v*2=%d\n", v*2)
	case float64:
		// 在这个分支，v是float64类型
		fmt.Println("进入float64分支:")
		fmt.Printf("  v的类型: %T\n", v)
	}
	fmt.Println()

	// ============ 7. 对比普通switch ============
	fmt.Println("--- 7. type switch vs 普通switch ---")
	fmt.Println()

	// 普通switch（判断值）
	num := 2
	fmt.Println("普通switch（判断值）:")
	switch num {
	case 1:
		fmt.Println("  num的值是1")
	case 2:
		fmt.Println("  num的值是2")
	}
	fmt.Println()

	// type switch（判断类型）
	var x interface{} = 42
	fmt.Println("type switch（判断类型）:")
	switch v := x.(type) {
	case string:
		fmt.Printf("  x的类型是string, v=%s\n", v)
	case int:
		fmt.Printf("  x的类型是int, v=%d\n", v)
	}
	fmt.Println()

	// ============ 8. 关键术语 ============
	fmt.Println("--- 8. 关键术语解释 ---")
	fmt.Println()
	fmt.Println("var i interface{} = \"hello\"")
	fmt.Println("switch v := i.(type) {")
	fmt.Println("case string:")
	fmt.Println("    fmt.Println(v)")
	fmt.Println("}")
	fmt.Println()
	fmt.Println("术语解释:")
	fmt.Println("  i.(type)   - 获取i的实际类型")
	fmt.Println("  v          - 接收i的值")
	fmt.Println("  case string - 判断i的类型是否是string")
	fmt.Println("  v in case  - v的值是i的值，v的类型是string")
	fmt.Println()

	// ============ 总结 ============
	fmt.Println("=== 总结 ===")
	fmt.Println()
	fmt.Println("完整过程:")
	fmt.Println("1. switch v := i.(type)")
	fmt.Println("   - 判断 i 的类型（不是v的类型）")
	fmt.Println()
	fmt.Println("2. case string:")
	fmt.Println("   - 如果 i 的类型是 string，进入这个分支")
	fmt.Println()
	fmt.Println("3. 在case中:")
	fmt.Println("   - v 是 i 的值（\"hello\"）")
	fmt.Println("   - v 的类型变成 string")
	fmt.Println()
	fmt.Println("简单记忆:")
	fmt.Println("  判断的是 i 的类型")
	fmt.Println("  v 接收的是 i 的值")
	fmt.Println("  v 在不同 case 中类型不同，但都是值")
}

func testTypeSwitch(i interface{}) {
	fmt.Printf("测试值: %v\n", i)

	switch v := i.(type) {
	case string:
		fmt.Printf("  匹配string分支: v=%s, 类型=%T\n", v, v)
		fmt.Printf("  v是值，可以操作: 长度=%d\n", len(v))
	case int:
		fmt.Printf("  匹配int分支: v=%d, 类型=%T\n", v, v)
		fmt.Printf("  v是值，可以运算: v*2=%d\n", v*2)
	case float64:
		fmt.Printf("  匹配float64分支: v=%.2f, 类型=%T\n", v, v)
		fmt.Printf("  v是值，可以运算: v*v=%.2f\n", v*v)
	case bool:
		fmt.Printf("  匹配bool分支: v=%t, 类型=%T\n", v, v)
		fmt.Printf("  v是值，可以操作: !v=%t\n", !v)
	default:
		fmt.Printf("  default分支: v=%v, 类型=%T\n", v, v)
	}
	fmt.Println()
}
