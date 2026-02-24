package main

import "fmt"

func main() {
	fmt.Println("=== 类型断言返回值详解 ===\n")

	// ============ 1. 类型断言的两种形式 ============
	fmt.Println("--- 1. 类型断言的两种形式 ---")
	fmt.Println()

	var i interface{} = "hello world"

	// 形式1: 单返回值（只返回值）
	fmt.Println("形式1: 单返回值")
	str := i.(string)
	fmt.Printf("  str的值: %s\n", str)
	fmt.Printf("  str的类型: %T\n", str)
	fmt.Printf("  str是string类型，不是bool！\n")
	fmt.Println()

	// 形式2: 双返回值（返回值 + bool）
	fmt.Println("形式2: 双返回值")
	str2, ok := i.(string)
	fmt.Printf("  str2的值: %s\n", str2)
	fmt.Printf("  str2的类型: %T\n", str2)
	fmt.Printf("  ok的值: %t\n", ok)
	fmt.Printf("  ok的类型: %T\n", ok)
	fmt.Println()
	fmt.Println("  第一个返回值是断言的类型（string）")
	fmt.Println("  第二个返回值是bool（表示是否成功）")
	fmt.Println()

	// ============ 2. 详细对比 ============
	fmt.Println("--- 2. 两种形式详细对比 ---")
	fmt.Println()

	var value interface{} = 123

	// 形式1: 单返回值
	fmt.Println("形式1: num := value.(int)")
	num := value.(int)
	fmt.Printf("  num = %d (类型: %T)\n", num, num)
	fmt.Println("  num是int类型，不是bool")
	fmt.Println()

	// 形式2: 双返回值
	fmt.Println("形式2: num2, ok := value.(int)")
	num2, ok := value.(int)
	fmt.Printf("  num2 = %d (类型: %T)\n", num2, num2)
	fmt.Printf("  ok = %t (类型: %T)\n", ok, ok)
	fmt.Println("  num2是int类型，ok是bool类型")
	fmt.Println()

	// ============ 3. 断言失败的区别 ============
	fmt.Println("--- 3. 断言失败的区别 ---")
	fmt.Println()

	var data interface{} = "hello"

	// 形式1: 断言失败会panic
	fmt.Println("形式1断言失败（会panic）:")
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("  捕获panic: %v\n", r)
		}
	}()
	
	// wrongNum := data.(int)  // panic!
	fmt.Println("  wrongNum := data.(int)  // 会panic!")
	fmt.Println()

	// 形式2: 断言失败不会panic
	fmt.Println("形式2断言失败（不会panic）:")
	wrongNum, ok := data.(int)
	if ok {
		fmt.Printf("  断言成功: %d\n", wrongNum)
	} else {
		fmt.Printf("  断言失败: wrongNum=%d, ok=%t\n", wrongNum, ok)
		fmt.Println("  wrongNum是零值（0），ok是false")
	}
	fmt.Println()

	// ============ 4. 对比表格 ============
	fmt.Println("--- 4. 对比表格 ---")
	fmt.Println()
	fmt.Println("┌──────────────┬────────────┬──────────────┬──────────┐")
	fmt.Println("│ 形式         │ 语法       │ 返回值类型   │ 失败后果 │")
	fmt.Println("├──────────────┼────────────┼──────────────┼──────────┤")
	fmt.Println("│ 单返回值     │ v := i.(T) │ T            │ panic    │")
	fmt.Println("│ 双返回值     │ v,ok:=i.(T)│ T 和 bool    │ ok=false │")
	fmt.Println("└──────────────┴────────────┴──────────────┴──────────┘")
	fmt.Println()

	// ============ 5. 各种类型的断言示例 ============
	fmt.Println("--- 5. 各种类型的断言示例 ---")
	fmt.Println()

	// 断言为string
	var s interface{} = "hello"
	strVal := s.(string)
	fmt.Printf("string断言: %s (类型: %T)\n", strVal, strVal)

	// 断言为int
	var n interface{} = 42
	intVal := n.(int)
	fmt.Printf("int断言: %d (类型: %T)\n", intVal, intVal)

	// 断言为float64
	var f interface{} = 3.14
	floatVal := f.(float64)
	fmt.Printf("float64断言: %.2f (类型: %T)\n", floatVal, floatVal)

	// 断言为bool
	var b interface{} = true
	boolVal := b.(bool)
	fmt.Printf("bool断言: %t (类型: %T)\n", boolVal, boolVal)

	// 断言为结构体
	type Person struct {
		Name string
	}
	var p interface{} = Person{Name: "张三"}
	personVal := p.(Person)
	fmt.Printf("struct断言: %+v (类型: %T)\n", personVal, personVal)
	fmt.Println()

	// ============ 6. 安全断言演示 ============
	fmt.Println("--- 6. 安全断言（推荐方式） ---")
	fmt.Println()

	var unknown interface{} = "I am a string"

	// 尝试断言为int（会失败）
	if num, ok := unknown.(int); ok {
		fmt.Printf("  是int: %d\n", num)
	} else {
		fmt.Printf("  不是int: num=%d (零值), ok=%t\n", num, ok)
	}

	// 尝试断言为string（会成功）
	if str, ok := unknown.(string); ok {
		fmt.Printf("  是string: %s, ok=%t\n", str, ok)
	} else {
		fmt.Printf("  不是string\n")
	}
	fmt.Println()

	// ============ 7. 类型switch ============
	fmt.Println("--- 7. 类型switch（最常用） ---")
	fmt.Println()

	testTypeSwitch("hello")
	testTypeSwitch(123)
	testTypeSwitch(3.14)
	testTypeSwitch(true)
	testTypeSwitch([]int{1, 2, 3})
	fmt.Println()

	// ============ 8. 实际应用 ============
	fmt.Println("--- 8. 实际应用：处理不同类型 ---")
	fmt.Println()

	processValue("字符串")
	processValue(42)
	processValue(3.14)
	processValue(true)
	fmt.Println()

	// ============ 总结 ============
	fmt.Println("=== 总结 ===")
	fmt.Println()
	fmt.Println("关键点:")
	fmt.Println("1. str := i.(string)")
	fmt.Println("   - str是string类型，不是bool")
	fmt.Println("   - 返回值类型是你断言的类型")
	fmt.Println()
	fmt.Println("2. str, ok := i.(string)")
	fmt.Println("   - str是string类型")
	fmt.Println("   - ok是bool类型（表示是否成功）")
	fmt.Println()
	fmt.Println("3. 推荐使用双返回值（更安全）")
	fmt.Println("   - 避免panic")
	fmt.Println("   - 可以优雅处理失败")
}

// 类型switch演示
func testTypeSwitch(v interface{}) {
	switch val := v.(type) {
	case string:
		fmt.Printf("  string类型: %s (长度: %d)\n", val, len(val))
	case int:
		fmt.Printf("  int类型: %d (双倍: %d)\n", val, val*2)
	case float64:
		fmt.Printf("  float64类型: %.2f (平方: %.2f)\n", val, val*val)
	case bool:
		fmt.Printf("  bool类型: %t (取反: %t)\n", val, !val)
	default:
		fmt.Printf("  其他类型: %T\n", val)
	}
}

// 实际应用
func processValue(v interface{}) {
	// 根据类型做不同处理
	switch val := v.(type) {
	case string:
		fmt.Printf("  处理字符串: 转大写 -> %s\n", val)
	case int:
		fmt.Printf("  处理整数: 转字符串 -> \"%d\"\n", val)
	case float64:
		fmt.Printf("  处理浮点数: 格式化 -> \"%.2f\"\n", val)
	case bool:
		if val {
			fmt.Println("  处理布尔: 真值处理")
		} else {
			fmt.Println("  处理布尔: 假值处理")
		}
	}
}
