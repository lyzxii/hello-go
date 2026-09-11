package main

import "fmt"

// 本文件用于演示 Go 的常用运算符，并重点说明它们与 Java 的区别。

//1. 算术运算符
//   - 四则运算、整数除法、取余
//   - 一元正负号
//   - ++ 和 --
//2. 比较运算符
//   - 数值比较
//   - 字符串、数组、slice 等类型的比较规则
//3. 逻辑运算符与短路求值
//4. 位运算符
//   - &^ 位清除
//   - ^ 按位取反
//   - 移位运算
//5. 赋值
//   - 普通和复合赋值
//   - 多变量赋值
//   - “赋值不是表达式”
//6. 指针和点选择器
//7. Go 与 Java 的重要差异
//8. 运算符优先级
//重点补充了 Java 开发者容易混淆的地方：
//- Go 的 % 只能用于整数，Java 还支持浮点数取余。
//- Go 的 ++、-- 是语句，不能参与表达式。
//- Go 字符串用 == 比较内容，Java 的 String == 比较引用。
//- 数组在满足条件时可以使用 ==，slice、map、function 不能互相比较。
//- Go 使用一元 ^ 按位取反，Java 使用 ~。
//- Go 有 &^ 位清除运算符。
//- Go 没有 Java 的 >>>。
//- Go 的赋值没有返回值，不能链式赋值或在条件中赋值。
//- Go 没有三元运算符。
//- 字符串与数字拼接不会自动转换。
//- 不同数值类型参与运算前必须显式转换。

func main() {
	// ============ 1. 算术运算符 ============
	// ============ 1.1 加、减、乘、除和取余 ============
	// +、-、*、/ 的基本写法与 Java 相同。
	a, b := 10, 3
	fmt.Printf("a=%d, b=%d\n", a, b)
	fmt.Printf("a + b = %d（加法）\n", a+b)
	fmt.Printf("a - b = %d（减法）\n", a-b)
	fmt.Printf("a * b = %d（乘法）\n", a*b)
	fmt.Printf("a / b = %d（整数除法，小数部分被截断）\n", a/b)
	fmt.Printf("a %% b = %d（整数取余）\n", a%b)

	// 只要两个操作数都是整数，结果就是整数。
	// 要得到小数结果，至少要把操作数显式转换为浮点数。
	fmt.Printf("float64(a) / float64(b) = %.2f\n", float64(a)/float64(b))

	// Java 的 % 可以用于整数和浮点数；Go 的 % 只能用于整数。
	// Java: 10.5 % 3.0
	// Go:   10.5 % 3.0 // 编译错误
	fmt.Println()

	// ============ 1.2 一元运算符 ============
	positive := +a
	negative := -a
	fmt.Printf("+a=%d, -a=%d\n\n", positive, negative)

	// ============ 1.3 自增和自减 ============
	// Go 的 ++、-- 只能后置，而且是语句，不是表达式。
	count := 5
	count++
	count--
	fmt.Printf("count++ 再 count-- 后：%d\n", count)
	// ++count         // 编译错误：Go 不支持前置写法
	// next := count++ // 编译错误：不能把 ++ 的结果赋给变量
	// Java 支持 ++count、count++，也允许它们参与表达式。
	fmt.Println()

	// ============ 2. 比较运算符 ============
	// ============ 2.1 数值比较 ============
	x, y := 10, 20
	fmt.Printf("x=%d, y=%d\n", x, y)
	fmt.Printf("x == y：%t\n", x == y)
	fmt.Printf("x != y：%t\n", x != y)
	fmt.Printf("x < y：%t\n", x < y)
	fmt.Printf("x > y：%t\n", x > y)
	fmt.Printf("x <= y：%t\n", x <= y)
	fmt.Printf("x >= y：%t\n\n", x >= y)

	// ============ 2.2 字符串和复合类型比较 ============
	// Go 字符串使用 == 比较内容；这不同于 Java String 的 == 引用比较。
	word1, word2 := "Go", "Go"
	fmt.Printf("word1 == word2：%t（比较字符串内容）\n", word1 == word2)
	fmt.Printf("\"Go\" < \"Java\"：%t（按字节进行字典序比较）\n", "Go" < "Java")

	// 数组的元素类型可比较时，数组可以直接使用 ==。
	array1 := [3]int{1, 2, 3}
	array2 := [3]int{1, 2, 3}
	fmt.Printf("array1 == array2：%t\n", array1 == array2)

	// slice、map 和 function 不能互相使用 == 比较，只能与 nil 比较。
	// []int{1} == []int{1} // 编译错误
	var numbers []int
	fmt.Printf("numbers == nil：%t\n\n", numbers == nil)

	// ============ 3. 逻辑运算符 ============
	// &&、||、! 的写法和 Java 相同，操作数必须是 bool。
	left, right := true, false
	fmt.Printf("left && right：%t（逻辑与）\n", left && right)
	fmt.Printf("left || right：%t（逻辑或）\n", left || right)
	fmt.Printf("!left：%t（逻辑非）\n", !left)

	// Go 和 Java 都使用短路求值：
	// false && 右侧表达式：右侧不会执行。
	// true  || 右侧表达式：右侧不会执行。
	if right && a/b > 0 {
		fmt.Println("这里不会执行，但右侧表达式本身必须能够通过编译")
	}
	fmt.Println()

	// ============ 4. 位运算符 ============
	// 位运算只能用于整数。
	m, n := 0b1100, 0b0101
	fmt.Printf("m=%04b, n=%04b\n", m, n)
	fmt.Printf("m & n  = %04b（按位与）\n", m&n)
	fmt.Printf("m | n  = %04b（按位或）\n", m|n)
	fmt.Printf("m ^ n  = %04b（按位异或）\n", m^n)
	fmt.Printf("m &^ n = %04b（位清除）\n", m&^n)

	// ============ 4.1 Go 特有的位清除 &^ ============
	// x &^ y：把 x 中对应 y 为 1 的位清零，等价于 x & (^y)。
	// Java 没有 &^，通常写成 x & (~y)。
	cleared := m &^ n
	fmt.Printf("%04b &^ %04b = %04b\n", m, n, cleared)

	// ============ 4.2 按位取反 ============
	// Go 的 ^ 同时承担两个角色：二元 ^ 是异或，一元 ^ 是按位取反。
	var bits uint8 = 0b00001111
	fmt.Printf("^%08b = %08b\n", bits, ^bits)
	// Java 的按位取反使用 ~，Go 没有 ~ 运算符。

	// ============ 4.3 左移和右移 ============
	shiftValue := uint8(0b00001100)
	fmt.Printf("%08b << 2 = %08b\n", shiftValue, shiftValue<<2)
	fmt.Printf("%08b >> 2 = %08b\n", shiftValue, shiftValue>>2)
	// Java 有 >> 和 >>>；Go 没有 >>>。
	// Go 对无符号整数右移时自然补 0，对有符号整数右移时保留符号。
	fmt.Println()

	// ============ 5. 赋值 ============
	// ============ 5.1 普通赋值和复合赋值 ============
	num := 10
	num += 5 // num = num + 5
	num -= 3 // num = num - 3
	num *= 2 // num = num * 2
	num /= 4 // num = num / 4
	num %= 3 // num = num % 3
	fmt.Printf("算术复合赋值后的 num：%d\n", num)

	num = 0b1100
	num &= 0b1010
	num |= 0b0001
	num ^= 0b0011
	num &^= 0b0100
	num <<= 1
	num >>= 1
	fmt.Printf("位运算复合赋值后的 num：%04b\n", num)

	// ============ 5.2 多变量赋值 ============
	first, second := 1, 2
	first, second = second, first
	fmt.Printf("交换后 first=%d, second=%d\n", first, second)

	// ============ 5.3 Go 的赋值不是表达式 ============
	// Go 不能像 Java 那样链式赋值，也不能在条件里赋值。
	// a = b = 10       // 编译错误
	// if value = 10 {} // 编译错误
	// 赋值、++ 和 -- 在 Go 中都属于语句，没有返回值。
	fmt.Println()

	// ============ 6. 指针和选择器 ============
	// ============ 6.1 取地址与解引用 ============
	value := 100
	ptr := &value
	fmt.Printf("value=%d, 地址=%p, *ptr=%d\n", value, ptr, *ptr)
	*ptr = 200 // 通过指针修改原变量
	fmt.Printf("通过指针修改后 value=%d\n", value)
	// Go 支持指针，但不支持 ptr++、ptr+1 等指针算术。
	// Java 没有直接暴露给开发者使用的指针运算符。

	// ============ 6.2 点选择器 ============
	// Go 使用 . 访问结构体字段和方法，没有 Java/C++ 风格的 ->。
	// 即使变量是结构体指针，Go 也会自动解引用，仍然使用 ptr.Field。
	fmt.Println()

	// ============ 7. Go 与 Java 的重要差异 ============
	// ============ 7.1 Go 没有三元运算符 ============
	age := 18
	var status string
	if age >= 18 {
		status = "成年"
	} else {
		status = "未成年"
	}
	fmt.Printf("Go 使用 if-else 代替三元运算符，结果：%s\n", status)
	// Java: String status = age >= 18 ? "成年" : "未成年";

	// ============ 7.2 字符串拼接不会自动转换类型 ============
	greeting := "Hello" + " " + "Go"
	fmt.Println("字符串可以使用 + 拼接：", greeting)
	// "Age: " + 18 // 编译错误：string 和 int 类型不同
	ageText := fmt.Sprintf("Age: %d", age)
	fmt.Println("字符串和数字拼接前需要转换：", ageText)
	// Java 的 "Age: " + 18 会自动把 18 转成字符串。

	// ============ 7.3 不同数值类型不能直接运算 ============
	var int32Value int32 = 10
	var int64Value int64 = 20
	// int32Value + int64Value // 编译错误：类型不同
	total := int64(int32Value) + int64Value
	fmt.Printf("显式转换后相加：%d\n", total)
	// Java 会对 int + long 进行数值提升，Go 要求显式转换。
	fmt.Println()

	// ============ 8. 运算符优先级 ============
	// 从高到低，可以记为五个二元运算符等级：
	precedenceRows := []string{
		"1. *  /  %  <<  >>  &  &^",
		"2. +  -  |  ^",
		"3. ==  !=  <  <=  >  >=",
		"4. &&",
		"5. ||",
	}
	for _, row := range precedenceRows {
		fmt.Println(row)
	}

	expression1 := 2 + 3*4
	expression2 := 10 > 5 && 3 < 8
	expression3 := 5 | 3&6
	fmt.Printf("2 + 3*4 = %d（先乘后加）\n", expression1)
	fmt.Printf("10 > 5 && 3 < 8 = %t（先比较后逻辑与）\n", expression2)
	fmt.Printf("5 | 3&6 = %d（& 的优先级高于 |）\n", expression3)
	fmt.Println("复杂表达式建议使用括号明确意图，不要只依赖记忆优先级。")
}
