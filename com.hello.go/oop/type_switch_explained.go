package main

import "fmt"

func main() {
	fmt.Println("=== 类型switch中的v是什么 ===\n")

	// ============ 1. 核心误区 ============
	fmt.Println("--- 1. 核心误区 ---")
	fmt.Println()
	fmt.Println("误解: v是类型")
	fmt.Println("真相: v是值，不是类型！")
	fmt.Println()

	// ============ 2. 详细演示 ============
	fmt.Println("--- 2. 详细演示 ---")
	fmt.Println()

	var i interface{} = "hello"

	switch v := i.(type) {
	case string:
		fmt.Println("进入string分支:")
		fmt.Printf("  v的值: %s\n", v)           // v是"hello"（值）
		fmt.Printf("  v的类型: %T\n", v)         // v的类型是string
		fmt.Printf("  v是值还是类型？是值！\n")
	case int:
		fmt.Println("进入int分支:")
		fmt.Printf("  v的值: %d\n", v)
		fmt.Printf("  v的类型: %T\n", v)
	}
	fmt.Println()

	// ============ 3. 对比不同的值 ============
	fmt.Println("--- 3. 对比不同的值 ---")
	fmt.Println()

	// 测试1: 字符串
	var test1 interface{} = "world"
	fmt.Println("test1 = \"world\"")
	switch v := test1.(type) {
	case string:
		fmt.Printf("  v = %s (这是值，不是类型)\n", v)
		fmt.Printf("  v的长度: %d\n", len(v))
		fmt.Printf("  v可以当字符串用: %s\n", v)
	}
	fmt.Println()

	// 测试2: 整数
	var test2 interface{} = 123
	fmt.Println("test2 = 123")
	switch v := test2.(type) {
	case int:
		fmt.Printf("  v = %d (这是值，不是类型)\n", v)
		fmt.Printf("  v的双倍: %d\n", v*2)
		fmt.Printf("  v可以当int用: %d\n", v+10)
	}
	fmt.Println()

	// 测试3: 浮点数
	var test3 interface{} = 3.14
	fmt.Println("test3 = 3.14")
	switch v := test3.(type) {
	case float64:
		fmt.Printf("  v = %.2f (这是值，不是类型)\n", v)
		fmt.Printf("  v的平方: %.2f\n", v*v)
	}
	fmt.Println()

	// ============ 4. v在不同case中的类型不同 ============
	fmt.Println("--- 4. v在不同case中的类型自动转换 ---")
	fmt.Println()

	demonstrateTypeConversion()
	fmt.Println()

	// ============ 5. 如果想获取类型名怎么办？ ============
	fmt.Println("--- 5. 如果想获取类型名怎么办？ ---")
	fmt.Println()

	var data interface{} = "hello"

	switch v := data.(type) {
	case string:
		fmt.Printf("  v是值: %s\n", v)
		fmt.Printf("  类型是: %T\n", v)      // 用%T格式化获取类型
		fmt.Printf("  类型名: string\n")
	case int:
		fmt.Printf("  v是值: %d\n", v)
		fmt.Printf("  类型是: %T\n", v)
	}
	fmt.Println()

	// ============ 6. 完整对比 ============
	fmt.Println("--- 6. 完整对比表 ---")
	fmt.Println()
	fmt.Println("┌────────────────┬──────────┬──────────────┬────────────┐")
	fmt.Println("│ 变量           │ 存储的是 │ 示例值       │ 类型       │")
	fmt.Println("├────────────────┼──────────┼──────────────┼────────────┤")
	fmt.Println("│ i interface{}  │ 值       │ \"hello\"      │ interface{}│")
	fmt.Println("│ v in case str  │ 值       │ \"hello\"      │ string     │")
	fmt.Println("│ v in case int  │ 值       │ 42           │ int        │")
	fmt.Println("└────────────────┴──────────┴──────────────┴────────────┘")
	fmt.Println()

	// ============ 7. 图解说明 ============
	fmt.Println("--- 7. 图解说明 ---")
	fmt.Println()
	printVisualization()
	fmt.Println()

	// ============ 8. 实际例子 ============
	fmt.Println("--- 8. 实际例子：JSON数据处理 ---")
	fmt.Println()

	// 模拟JSON解析返回的数据
	jsonData := []interface{}{
		"name",
		25,
		true,
		3.14,
	}

	for i, item := range jsonData {
		fmt.Printf("第%d个元素: ", i+1)
		switch v := item.(type) {
		case string:
			fmt.Printf("字符串 \"%s\"\n", v)  // v是"name"
		case int:
			fmt.Printf("整数 %d\n", v)        // v是25
		case bool:
			fmt.Printf("布尔 %t\n", v)        // v是true
		case float64:
			fmt.Printf("浮点 %.2f\n", v)      // v是3.14
		}
	}
	fmt.Println()

	// ============ 总结 ============
	fmt.Println("=== 总结 ===")
	fmt.Println()
	fmt.Println("✅ 正确理解:")
	fmt.Println("  var i interface{} = \"hello\"")
	fmt.Println("  switch v := i.(type) {")
	fmt.Println("  case string:")
	fmt.Println("      // v是\"hello\"（值），不是string（类型）")
	fmt.Println("      // v的类型是string")
	fmt.Println("      fmt.Println(v)  // 输出: hello")
	fmt.Println("  }")
	fmt.Println()
	fmt.Println("❌ 错误理解:")
	fmt.Println("  switch v := i.(type) {")
	fmt.Println("  case string:")
	fmt.Println("      // v是\"string\"（类型名）❌ 错！")
	fmt.Println("  }")
}

func demonstrateTypeConversion() {
	var i interface{} = 100

	switch v := i.(type) {
	case string:
		// 如果进入这里，v就是string类型
		fmt.Printf("  string分支: v=%s, 类型=%T\n", v, v)
	case int:
		// 如果进入这里，v就是int类型
		fmt.Printf("  int分支: v=%d, 类型=%T\n", v, v)
		fmt.Printf("  v可以做数学运算: v*2=%d\n", v*2)
	case float64:
		// 如果进入这里，v就是float64类型
		fmt.Printf("  float64分支: v=%.2f, 类型=%T\n", v, v)
	}
	fmt.Println("关键: v在不同分支中类型不同，但都是值！")
}

func printVisualization() {
	fmt.Println("流程图:")
	fmt.Println()
	fmt.Println("var i interface{} = \"hello\"")
	fmt.Println("        ↓")
	fmt.Println("i存储的值: \"hello\"")
	fmt.Println("        ↓")
	fmt.Println("switch v := i.(type)")
	fmt.Println("        ↓")
	fmt.Println("┌───────┴───────┐")
	fmt.Println("↓               ↓")
	fmt.Println("case string:    case int:")
	fmt.Println("v = \"hello\"     (不会进入)")
	fmt.Println("↓")
	fmt.Println("v是string类型的值")
	fmt.Println("v = \"hello\"（不是\"string\"）")
	fmt.Println()
	fmt.Println("关键点:")
	fmt.Println("v始终是值，只是类型在不同case中不同")
}
