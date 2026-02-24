package main

import "fmt"

func main() {

	//Go的运算符和Java的区别1: Go中的++ 和 -- 只能后置
	//Go特有位清除运算符 &^
	//Go没有三元运算符
	//Go有指针但不能做算术运算
	//Go 不能用+连接字符串和数字来生成新的字符串
	//Go不同数值类型不能直接运算

	// ============ 1. 算术运算符 ============
	fmt.Println("--- 1. 算术运算符 (与Java相同) ---")
	a, b := 10, 3
	fmt.Printf("a = %d, b = %d\n", a, b)
	fmt.Printf("a + b = %d  (加法)\n", a+b)
	fmt.Printf("a - b = %d  (减法)\n", a-b)
	fmt.Printf("a * b = %d  (乘法)\n", a*b)
	fmt.Printf("a / b = %d  (整数除法，结果为3)\n", a/b)
	fmt.Printf("a %% b = %d  (取模/取余)\n", a%b)

	// 浮点数除法
	f1, f2 := 10.0, 3.0
	fmt.Printf("%.1f / %.1f = %.2f  (浮点数除法)\n", f1, f2, f1/f2)

	// 自增自减。只能写在后面
	count := 5
	count++ // 只能写在后面，count++
	fmt.Printf("count++ 结果: %d\n", count)
	count-- // 只能写在后面，count--
	fmt.Printf("count-- 结果: %d\n\n", count)

	// ============ 2. 比较运算符 ============
	fmt.Println("--- 2. 比较运算符 (与Java相同) ---")
	x, y := 10, 20
	fmt.Printf("x = %d, y = %d\n", x, y)
	fmt.Printf("x == y : %t  (等于)\n", x == y)
	fmt.Printf("x != y : %t  (不等于)\n", x != y)
	fmt.Printf("x < y  : %t  (小于)\n", x < y)
	fmt.Printf("x > y  : %t  (大于)\n", x > y)
	fmt.Printf("x <= y : %t  (小于等于)\n", x <= y)
	fmt.Printf("x >= y : %t  (大于等于)\n\n", x >= y)

	// ============ 3. 逻辑运算符 ============
	fmt.Println("--- 3. 逻辑运算符 (与Java相同) ---")
	t, f := true, false
	fmt.Printf("t = %t, f = %t\n", t, f)
	fmt.Printf("t && f : %t  (逻辑与 AND)\n", t && f)
	fmt.Printf("t || f : %t  (逻辑或 OR)\n", t || f)
	fmt.Printf("!t     : %t  (逻辑非 NOT)\n\n", !t)

	// ============ 4. 位运算符 ============
	fmt.Println("--- 4. 位运算符 (与Java相同) ---")
	m, n := 12, 5 // 二进制: 1100 和 0101
	fmt.Printf("m = %d (二进制: %b), n = %d (二进制: %b)\n", m, m, n, n)
	fmt.Printf("m & n  = %d (二进制: %b)  按位与\n", m&n, m&n)
	fmt.Printf("m | n  = %d (二进制: %b)  按位或\n", m|n, m|n)
	fmt.Printf("m ^ n  = %d (二进制: %b)  按位异或\n", m^n, m^n)
	fmt.Printf("m &^ n = %d (二进制: %b)  位清除(Go特有)\n", m&^n, m&^n)
	fmt.Printf("m << 2 = %d (二进制: %b)  左移\n", m<<2, m<<2)
	fmt.Printf("m >> 2 = %d (二进制: %b)  右移\n\n", m>>2, m>>2)

	// ============ 5. 赋值运算符 ============
	fmt.Println("--- 5. 赋值运算符 (与Java相同) ---")
	num := 10
	fmt.Printf("初始值: num = %d\n", num)

	num += 5 // num = num + 5
	fmt.Printf("num += 5  => %d\n", num)

	num -= 3 // num = num - 3
	fmt.Printf("num -= 3  => %d\n", num)

	num *= 2 // num = num * 2
	fmt.Printf("num *= 2  => %d\n", num)

	num /= 4 // num = num / 4
	fmt.Printf("num /= 4  => %d\n", num)

	num %= 3 // num = num % 3
	fmt.Printf("num %%= 3  => %d\n", num)

	num = 8
	num <<= 2 // num = num << 2
	fmt.Printf("num <<= 2 => %d\n", num)

	num >>= 1 // num = num >> 1
	fmt.Printf("num >>= 1 => %d\n", num)

	num &= 7 // num = num & 7
	fmt.Printf("num &= 7  => %d\n", num)

	num |= 3 // num = num | 3
	fmt.Printf("num |= 3  => %d\n", num)

	num ^= 2 // num = num ^ 2
	fmt.Printf("num ^= 2  => %d\n\n", num)

	// ============ 6. 其他运算符 ============
	fmt.Println("--- 6. 其他运算符 ---")

	// 取地址和解引用
	value := 100
	ptr := &value // & 取地址运算符
	fmt.Printf("value的值: %d, 地址: %p\n", value, ptr)
	fmt.Printf("通过指针访问: *ptr = %d\n", *ptr) // * 解引用运算符

	// 成员访问（后面结构体会详细讲）
	// . 用于访问结构体字段
	// -> 在Go中不存在，统一使用.
	fmt.Println()

	// ============ Go与Java的主要区别 ============
	fmt.Println("=== Go与Java运算符的主要区别 ===\n")

	fmt.Println("--- 区别1: ++和--只能后置，且是语句不是表达式 ---")
	i := 5
	i++ // 正确：后置自增
	// ++i  // 错误：Go不支持前置
	// j := i++  // 错误：不能作为表达式使用
	fmt.Printf("i++ 结果: %d (Go中只能单独使用，不能赋值)\n", i)
	fmt.Println("Java中可以: int j = i++ 或 ++i")
	fmt.Println()

	fmt.Println("--- 区别2: 位清除运算符 &^ (Go特有) ---")
	p := 0b1010      // 二进制: 1010
	q := 0b0011      // 二进制: 0011
	result := p &^ q // 1010 &^ 0011 = 1000
	fmt.Printf("%b &^ %b = %b (%d)\n", p, q, result, result)
	fmt.Println("含义: 将p中q为1的位清零")
	fmt.Println("Java中没有此运算符，需要用: p & (~q)")
	fmt.Println()

	fmt.Println("--- 区别3: 没有三元运算符 ? : ---")
	// Go中没有三元运算符
	age := 18
	var status string
	if age >= 18 {
		status = "成年"
	} else {
		status = "未成年"
	}
	fmt.Printf("Go写法: if-else 判断, 结果: %s\n", status)
	fmt.Println("Java中可以: String status = (age >= 18) ? \"成年\" : \"未成年\"")
	fmt.Println()

	fmt.Println("--- 区别4: 指针运算符 (Go有限制) ---")
	arr := [3]int{1, 2, 3}
	ptr1 := &arr[0]
	fmt.Printf("数组第一个元素地址: %p, 值: %d\n", ptr1, *ptr1)
	// ptr1++  // 错误：Go不支持指针算术运算
	fmt.Println("Go不支持: ptr++ 或 ptr+1 (指针算术)")
	fmt.Println("Java中基本没有显式指针操作")
	fmt.Println()

	fmt.Println("--- 区别5: 字符串连接 ---")
	str1 := "Hello"
	str2 := "World"
	str3 := str1 + " " + str2 // Go支持+连接字符串
	fmt.Printf("字符串连接: %s\n", str3)
	// Go不能用+直接连接字符串和数字
	// str4 := "Age: " + 25  // 错误：类型不匹配
	fmt.Println("Go不能: \"Age: \" + 25 (必须先转换)")
	fmt.Println("Java可以: \"Age: \" + 25 (自动转换)")
	fmt.Println()

	fmt.Println("--- 区别6: 类型必须严格匹配 ---")
	var int32Num int32 = 10
	var int64Num int64 = 20
	// result = int32Num + int64Num  // 错误：类型不匹配
	result2 := int64(int32Num) + int64Num // 必须显式转换
	fmt.Printf("Go必须显式转换: int64(int32) + int64 = %d\n", result2)
	fmt.Println("Java会自动提升: int + long 自动转为long")
	fmt.Println()

	fmt.Println("--- 区别7: 逻辑运算符短路求值 (两者相同) ---")
	fmt.Println("Go和Java都支持短路求值:")
	fmt.Println("false && (任何表达式)  => 不会执行右边")
	fmt.Println("true  || (任何表达式)  => 不会执行右边")
	fmt.Println()

	// ============ 运算符优先级 ============
	fmt.Println("=== 运算符优先级 (从高到低) ===")
	fmt.Println("1. *  /  %  <<  >>  &  &^     (乘除、位运算)")
	fmt.Println("2. +  -  |  ^                  (加减、位或、异或)")
	fmt.Println("3. ==  !=  <  <=  >  >=        (比较运算符)")
	fmt.Println("4. &&                          (逻辑与)")
	fmt.Println("5. ||                          (逻辑或)")
	fmt.Println()

	// 优先级示例
	fmt.Println("--- 优先级示例 ---")
	expr1 := 2 + 3*4
	fmt.Printf("2 + 3*4 = %d (先乘后加)\n", expr1)

	expr2 := 10 > 5 && 3 < 8
	fmt.Printf("10 > 5 && 3 < 8 = %t (先比较后逻辑)\n", expr2)

	expr3 := 5 | 3&6
	fmt.Printf("5 | 3 & 6 = %d (& 优先级高于 |)\n", expr3)
	fmt.Println("建议：复杂表达式使用括号明确优先级")
}
