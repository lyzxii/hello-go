package main

import "fmt"

/*
fmt.Printf 格式化占位符详解

占位符（Format Verbs）是用于格式化输出的特殊标记

对比Java:
Java: System.out.printf("%d", num);
Go:   fmt.Printf("%d", num)

语法类似，但Go的占位符更丰富
*/

func main() {
	fmt.Println("===================================")
	fmt.Println("    fmt.Printf 格式化占位符详解")
	fmt.Println("===================================\n")
	
	demonstrateGeneralVerbs()
	demonstrateBooleanVerbs()
	demonstrateIntegerVerbs()
	demonstrateFloatVerbs()
	demonstrateStringVerbs()
	demonstratePointerVerbs()
	demonstrateSpecialVerbs()
	demonstrateWidth()
	demonstrateComparison()
}

// 示例1: 通用占位符
func demonstrateGeneralVerbs() {
	fmt.Println("=== 1. 通用占位符（最常用） ===\n")
	
	// %v - 值的默认格式（Value）
	name := "Go语言"
	age := 25
	isValid := true
	score := 98.5
	
	fmt.Println("【%v - 默认格式】")
	fmt.Printf("字符串: %v\n", name)
	fmt.Printf("整数: %v\n", age)
	fmt.Printf("布尔: %v\n", isValid)
	fmt.Printf("浮点: %v\n", score)
	
	// %+v - 打印结构体时，会添加字段名
	type Person struct {
		Name string
		Age  int
	}
	person := Person{Name: "张三", Age: 30}
	
	fmt.Println("\n【%v vs %+v - 结构体】")
	fmt.Printf("%%v:  %v\n", person)     // {张三 30}
	fmt.Printf("%%+v: %+v\n", person)    // {Name:张三 Age:30}
	
	// %#v - Go语法表示（带类型信息）
	fmt.Println("\n【%#v - Go语法表示】")
	fmt.Printf("%%#v: %#v\n", person)    // main.Person{Name:"张三", Age:30}
	fmt.Printf("%%#v: %#v\n", []int{1, 2, 3})  // []int{1, 2, 3}
	
	// %T - 类型（Type）
	fmt.Println("\n【%T - 打印类型】")
	fmt.Printf("name的类型: %T\n", name)      // string
	fmt.Printf("age的类型: %T\n", age)        // int
	fmt.Printf("person的类型: %T\n", person)  // main.Person
	
	fmt.Println()
}

// 示例2: 布尔类型
func demonstrateBooleanVerbs() {
	fmt.Println("=== 2. 布尔类型 ===\n")
	
	isValid := true
	isReady := false
	
	fmt.Println("【%t - 布尔值（true/false）】")
	fmt.Printf("isValid: %t\n", isValid)   // true
	fmt.Printf("isReady: %t\n", isReady)   // false
	
	// 也可以用%v
	fmt.Printf("isValid (用%%v): %v\n", isValid)  // true
	
	fmt.Println()
}

// 示例3: 整数类型
func demonstrateIntegerVerbs() {
	fmt.Println("=== 3. 整数类型 ===\n")
	
	num := 42
	
	fmt.Println("【不同进制表示】")
	fmt.Printf("%%d: %d (十进制)\n", num)         // 42
	fmt.Printf("%%b: %b (二进制)\n", num)         // 101010
	fmt.Printf("%%o: %o (八进制)\n", num)         // 52
	fmt.Printf("%%x: %x (十六进制小写)\n", num)   // 2a
	fmt.Printf("%%X: %X (十六进制大写)\n", num)   // 2A
	fmt.Printf("%%#x: %#x (带0x前缀)\n", num)     // 0x2a
	
	// 字符
	char := 65
	fmt.Println("\n【%c - 字符】")
	fmt.Printf("%%c: %c (对应的Unicode字符)\n", char)  // A
	fmt.Printf("%%d: %d (数值)\n", char)               // 65
	
	// Unicode
	fmt.Println("\n【%U - Unicode】")
	fmt.Printf("%%U: %U\n", '中')          // U+4E2D
	fmt.Printf("%%#U: %#U\n", '中')        // U+4E2D '中'
	
	fmt.Println()
}

// 示例4: 浮点数类型
func demonstrateFloatVerbs() {
	fmt.Println("=== 4. 浮点数类型 ===\n")
	
	pi := 3.141592653589793
	
	fmt.Println("【不同浮点数格式】")
	fmt.Printf("%%f: %f (默认精度)\n", pi)            // 3.141593
	fmt.Printf("%%.2f: %.2f (保留2位小数)\n", pi)    // 3.14
	fmt.Printf("%%.4f: %.4f (保留4位小数)\n", pi)    // 3.1416
	
	fmt.Printf("%%e: %e (科学计数法小写)\n", pi)      // 3.141593e+00
	fmt.Printf("%%E: %E (科学计数法大写)\n", pi)      // 3.141593E+00
	
	fmt.Printf("%%g: %g (自动选择)\n", pi)            // 3.141592653589793
	fmt.Printf("%%G: %G (自动选择大写)\n", pi)        // 3.141592653589793
	
	// 大数和小数的%g
	big := 123456789.0
	small := 0.0000123
	fmt.Println("\n【%g的智能选择】")
	fmt.Printf("大数: %%g: %g\n", big)      // 1.23456789e+08
	fmt.Printf("小数: %%g: %g\n", small)    // 1.23e-05
	fmt.Printf("大数: %%f: %f\n", big)      // 123456789.000000
	
	fmt.Println()
}

// 示例5: 字符串类型
func demonstrateStringVerbs() {
	fmt.Println("=== 5. 字符串类型 ===\n")
	
	str := "Hello Go"
	
	fmt.Println("【字符串格式】")
	fmt.Printf("%%s: %s (字符串)\n", str)           // Hello Go
	fmt.Printf("%%q: %q (带引号的字符串)\n", str)   // "Hello Go"
	fmt.Printf("%%#q: %#q (反引号字符串)\n", str)   // `Hello Go`
	fmt.Printf("%%x: %x (十六进制)\n", str)         // 48656c6c6f20476f
	
	// 字节切片
	bytes := []byte("Go")
	fmt.Println("\n【字节切片】")
	fmt.Printf("%%s: %s\n", bytes)    // Go
	fmt.Printf("%%v: %v\n", bytes)    // [71 111]
	fmt.Printf("%%x: %x\n", bytes)    // 476f
	
	fmt.Println()
}

// 示例6: 指针类型
func demonstratePointerVerbs() {
	fmt.Println("=== 6. 指针类型 ===\n")
	
	num := 42
	ptr := &num
	
	fmt.Println("【指针格式】")
	fmt.Printf("%%p: %p (指针地址)\n", ptr)        // 0xc000012088
	fmt.Printf("%%v: %v (默认格式)\n", ptr)        // 0xc000012088
	fmt.Printf("%%#v: %#v (Go语法)\n", ptr)        // (*int)(0xc000012088)
	fmt.Printf("值: %d\n", *ptr)                    // 42
	
	fmt.Println()
}

// 示例7: 特殊占位符
func demonstrateSpecialVerbs() {
	fmt.Println("=== 7. 特殊占位符 ===\n")
	
	// %% - 百分号本身
	fmt.Println("【打印百分号】")
	fmt.Printf("进度: 85%%%%\n")              // 进度: 85%
	fmt.Printf("完成度: %.2f%%%%\n", 85.5)   // 完成度: 85.50%
	
	fmt.Println()
}

// 示例8: 宽度和对齐
func demonstrateWidth() {
	fmt.Println("=== 8. 宽度和对齐 ===\n")
	
	name1 := "Go"
	name2 := "Python"
	name3 := "JavaScript"
	
	fmt.Println("【宽度控制】")
	fmt.Printf("|%s|\n", name1)        // |Go|
	fmt.Printf("|%10s|\n", name1)      // |        Go| (右对齐，总宽度10)
	fmt.Printf("|%-10s|\n", name1)     // |Go        | (左对齐，总宽度10)
	
	fmt.Println("\n【表格对齐示例】")
	fmt.Printf("%-15s %5s\n", "Language", "Year")
	fmt.Println("----------------------------")
	fmt.Printf("%-15s %5d\n", name1, 2009)
	fmt.Printf("%-15s %5d\n", name2, 1991)
	fmt.Printf("%-15s %5d\n", name3, 1995)
	
	// 数字的宽度和精度
	fmt.Println("\n【数字格式化】")
	num := 42
	pi := 3.141592653589793
	
	fmt.Printf("|%5d|\n", num)         // |   42| (宽度5，右对齐)
	fmt.Printf("|%-5d|\n", num)        // |42   | (宽度5，左对齐)
	fmt.Printf("|%05d|\n", num)        // |00042| (宽度5，前导0)
	
	fmt.Printf("|%8.2f|\n", pi)        // |    3.14| (总宽度8，小数2位)
	fmt.Printf("|%-8.2f|\n", pi)       // |3.14    | (左对齐)
	
	fmt.Println()
}

// 示例9: 与Java对比
func demonstrateComparison() {
	fmt.Println("=== 9. Go vs Java 对比 ===\n")
	
	name := "张三"
	age := 25
	score := 98.5
	
	fmt.Println("【Java写法】")
	fmt.Println("System.out.printf(\"姓名: %s, 年龄: %d, 分数: %.2f\", name, age, score);")
	
	fmt.Println("\n【Go写法】")
	fmt.Printf("fmt.Printf(\"姓名: %%s, 年龄: %%d, 分数: %%.2f\", name, age, score)\n")
	fmt.Println("\n【输出结果】")
	fmt.Printf("姓名: %s, 年龄: %d, 分数: %.2f\n", name, age, score)
	
	fmt.Println("\n【Go特有的%v和%T】")
	fmt.Printf("使用%%v: 姓名=%v, 年龄=%v, 分数=%v\n", name, age, score)
	fmt.Printf("使用%%T: name类型=%T, age类型=%T, score类型=%T\n", name, age, score)
	
	fmt.Println()
}

/*
===========================================
完整的格式化占位符速查表
===========================================

【通用】
%v      值的默认格式（最常用）
%+v     添加字段名（结构体）
%#v     Go语法表示
%T      类型
%%      百分号本身

【布尔】
%t      true 或 false

【整数】
%d      十进制
%b      二进制
%o      八进制
%x      十六进制（小写）
%X      十六进制（大写）
%c      对应的Unicode字符
%U      Unicode格式（U+1234）

【浮点数】
%f      浮点数（默认精度6位）
%.2f    保留2位小数
%e      科学计数法（小写）
%E      科学计数法（大写）
%g      自动选择%f或%e
%G      自动选择%f或%E

【字符串】
%s      字符串
%q      带双引号的字符串
%x      十六进制（每字节两个字符）

【指针】
%p      指针地址（十六进制，带0x前缀）

【宽度和精度】
%5d     宽度为5（右对齐）
%-5d    宽度为5（左对齐）
%05d    宽度为5（前导0）
%.2f    保留2位小数
%8.2f   总宽度8，小数2位

【特殊】
%v      任意类型（自动识别）
%T      打印类型
%%      输出%本身

===========================================
常用组合
===========================================

打印变量的值和类型:
fmt.Printf("值: %v, 类型: %T\n", variable, variable)

打印结构体详细信息:
fmt.Printf("%+v\n", structVar)
fmt.Printf("%#v\n", structVar)

格式化数字:
fmt.Printf("%.2f\n", 3.14159)        // 3.14
fmt.Printf("%05d\n", 42)             // 00042

对齐表格:
fmt.Printf("%-10s %5d\n", name, age)

打印指针:
fmt.Printf("%p\n", &variable)

===========================================
*/
