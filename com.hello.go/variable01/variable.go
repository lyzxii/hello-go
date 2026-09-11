package main //包名可以不是variable01，但是建议一样，因为我要测试，所以使用了main包+ main函数才是正确的入口

import (
	"fmt"
	"strconv"
)

// 本文件用于演示 Go 的变量、基本类型、指针和类型转换。

//现在章节结构是：
//1. 变量声明
//   - 1.1 完整声明
//   - 1.2 var 类型推导
//   - 1.3 := 短变量声明
//   - 1.4 批量声明和零值
//   - 1.5 多变量赋值、交换和 _
//2. 命名、作用域和可见性
//   - 2.1 命名和包可见性
//   - 2.2 局部作用域和变量遮蔽
//3. 基本数据类型
//   - 3.1～3.6 各种基础类型和指针
//4. 类型转换
//5. 字符串与基础类型互相转换
//   - 5.1～5.6 分场景讲解
//6. 常量和 iota
//7. Go 与 Java 写法对比

// 与 Java 不同：package 是目录级别的概念；main 包中的 main 函数是程序入口。
// 包级变量：在整个包内可见，不能使用 := 声明。
var packageName = "variable01" //packageName 在函数外声明，是包级变量。 同一个包里的其他 Go 文件也可以直接使用 packageName，
var PackageName = "hello-go"   // 已导出，首字母大写其他包可以访问
var version = "1.0"            // 未导出，首字母小写本包内可以访问

func main() {
	// ============ 1. 变量声明 ==========
	// 1.1 var 变量名 类型 = 值
	// 1.2 var 变量名 = 值，由编译器推导类型
	// 1.3 变量名 := 值，短变量声明，只能在函数内部使用
	// 1.4 使用 var (...) 批量声明

	// ============ 1.1 完整声明：明确指定类型 ============
	// Java: String name = "张三";
	// Go:   var name string = "张三"
	var name string = "张三"
	var age int = 25

	// ============ 1.2 var 类型推导：省略类型 ============
	var city = "北京"

	// ============ 1.3 短变量声明：函数内最常用 ============
	country := "中国"
	isStudent := true
	// := 左侧必须至少有一个新变量，否则编译失败。
	language, version := "Go", 1
	version, stable := 2, true // stable 是新变量，因此允许同时给 version 重新赋值

	// ============ 1.4 批量声明和零值 ============
	var (
		username = "admin"
		password = "123456"
		port     = 8080
	)
	// Go 变量声明后就已经完成初始化；如果没有显式提供初始值，Go 会自动赋予该类型的零值。
	// int 的零值是 0；bool 是 false；string 是 ""；指针、slice、map 等是 nil。
	var size, num int
	fmt.Println("int 零值:", size, num)

	// ============ 1.5 多变量赋值、交换和空白标识符 ============
	left, right := 10, 20
	left, right = right, left                   // 不需要 Java 中常见的临时变量
	ignoredErrorValue, _ := strconv.Atoi("100") // _ 表示明确忽略第二个返回值
	fmt.Printf("交换后 left=%d, right=%d；忽略错误后 value=%d\n", left, right, ignoredErrorValue)

	// fmt.Println 比内置 println 更适合实际开发，输出行为也更明确。
	fmt.Println("姓名:", name)
	fmt.Println("年龄:", age)
	fmt.Println("城市:", city)
	fmt.Println("国家:", country)
	fmt.Println("是否学生:", isStudent)
	fmt.Println("用户名:", username)
	fmt.Println("密码:", password)
	fmt.Println("端口:", port)
	fmt.Printf("语言: %s, 版本: %d, 是否稳定: %t\n", language, version, stable)
	fmt.Println("包级变量:", packageName)

	// ============ 2. 命名、作用域和可见性 ==========
	// ============ 2.1 命名和包可见性 ============
	// Go 通常使用简短、含义明确的驼峰命名，如 userName、orderCount。
	// 包级名称首字母大写表示可被其他包访问，小写表示只在当前包内可见。
	// 这类似 Java 的 public / package-private，但 Go 没有 public、private 关键字。
	// 局部变量只在所在函数或代码块内可见，首字母大小写不影响其可见范围。

	// ============ 2.2 局部作用域和变量遮蔽 ============
	// Go 使用词法作用域。内部代码块可以声明同名变量，这称为 shadowing（变量遮蔽）。
	// Java 不能在嵌套局部代码块中重新声明同名局部变量，Go 可以，但应谨慎使用。
	message := "外层变量"
	{
		message := "内层变量" // 创建新变量，不是修改外层 message
		fmt.Println(message)
	}
	fmt.Println(message)

	// ============ 3. 基本数据类型 ==========
	//主要包括：布尔类型、整数类型、浮点类型、字符串类型

	// ============ 3.1 布尔类型 ============
	// 使用bool，占用1个字节，默认值是false

	var isValid bool // 默认值: false
	var isReady bool = true
	fmt.Printf("isValid 默认值: %v (类型: %T)\n", isValid, isValid)
	fmt.Printf("isReady 值: %v\n\n", isReady)

	// ============ 3.2 整数类型 ============

	// 有符号整数
	var i8 int8   // 占用1个字节，-128 到 127，默认值: 0，相当于Java中的byte
	var i16 int16 // 占用2个字节，-32768 到 32767，相当于Java中的 short
	var i32 int32 // 占用4个字节，-2^31 到 2^31-1 ，相当于Java中的int
	var i64 int64 // 占用8个字节，-2^63 到 2^63-1，相当于Java中的long
	var i int     // 占用4或8个字节，根据系统位数，32位系统是int32（4个字节），64位系统是int64（8个字节）

	// 无符号整数
	var ui8 uint8   // 占用1个字节，0 到 255
	var ui16 uint16 // 占用2个字节，0 到 65535；数值范围类似 Java char，但语义不同
	var ui32 uint32 // 占用4个字节，0 到 2^32-1
	var ui64 uint64 // 占用8个字节，0 到 2^64-1
	var ui uint     // 占用4或8个字节，根据系统位数，32位系统是int32（4个字节），64位系统是int64（8个字节）

	// 特殊整数类型
	var b byte // uint8的别名
	var r rune // int32的别名，表示Unicode码点，存的是 Unicode 码点（整数），中文有对应的 Unicode 码点，所以可以放进 rune

	//拓展：Go 源码默认是 UTF‑8 编码，ch := '中' ，Go 编译器看到的是三个字节：0xE4、0xB8、0xAD（这是“中”的 UTF‑8 编码）。
	//在 Go 里，单引号括起来的是一个 Unicode 码点，而不是字节。编译器会把 '中' 这三个 UTF‑8 字节解码成一个 Unicode 码点
	//输出 20013（十进制）
	//Go 定义 rune 就是为了明确告诉你：这个 int32 存的是一个 Unicode 码点，不是普通整数。而不是用int32

	fmt.Printf("int8 默认值: %d\n", i8)
	fmt.Printf("int16 默认值: %d\n", i16)
	fmt.Printf("int32 默认值: %d\n", i32)
	fmt.Printf("int64 默认值: %d\n", i64)
	fmt.Printf("int 默认值: %d\n", i)
	fmt.Printf("uint8 默认值: %d\n", ui8)
	fmt.Printf("uint16 默认值: %d\n", ui16)
	fmt.Printf("uint32 默认值: %d\n", ui32)
	fmt.Printf("uint64 默认值: %d\n", ui64)
	fmt.Printf("uint 默认值: %d\n", ui)
	fmt.Printf("byte 默认值: %d\n", b)
	fmt.Printf("rune 默认值: %d\n\n", r)

	// 赋值示例
	s1 := 25
	var score int32 = 100
	var char rune = '中' // rune用于存储Unicode字符
	fmt.Printf("s1: %d, score: %d, char: %c (Unicode: %d)\n\n", s1, score, char, char)

	// ============ 3.3 浮点类型 ============

	var f32 float32 // 单精度，默认值: 0.0 ，相当于Java中的float
	var f64 float64 // 双精度，默认值: 0.0 ，相当于Java的double

	fmt.Printf("float32 默认值: %f\n", f32)
	fmt.Printf("float64 默认值: %f\n", f64)

	// 赋值示例
	pi := 3.14159 // 自动推导为float64
	var price float32 = 99.99
	fmt.Printf("pi: %.5f, price: %.2f\n\n", pi, price)

	// ============ 3.4 复数类型（实际开发较少使用）============

	var c64 complex64   // 默认值: (0+0i)
	var c128 complex128 // 默认值: (0+0i)

	fmt.Printf("complex64 默认值: %v\n", c64)
	fmt.Printf("complex128 默认值: %v\n", c128)

	// 赋值示例
	c1 := 3 + 4i
	c2 := complex(5, 6) // 5+6i
	fmt.Printf("c1: %v, c2: %v\n\n", c1, c2)

	// ============ 3.5 字符串类型 ============

	var str string // 默认值: "" (空字符串), UTF-8编码，不可变
	fmt.Printf("string 默认值: '%s' (长度: %d)\n", str, len(str))

	// 赋值示例
	lName := "Go语言"
	multiLine := `这是一个
		多行字符串
		可以包含换行`

	fmt.Printf("lName: %s\n", lName)
	fmt.Printf("multiLine: %s\n\n", multiLine)

	// ============ 3.6 指针类型 ============
	// &+变量 可以获取这个变量内存地址
	// *type 表示指向type类型的指针，指针类型是*type，默认值是nil
	// * 指针就是解应用，
	var ptr *int // 默认值: nil
	fmt.Printf("指针默认值: %v\n", ptr)

	number := 30
	var ptr2 *int = &number
	fmt.Printf("ptr2: %d\n", *ptr2)

	mNum := 42
	ptr = &mNum // 取地址：ptr 指向 mNum
	address := "上海"
	var add *string = &address // 也可以写成 add := &address
	fmt.Printf("mNum的值: %d, 地址: %p\n", mNum, ptr)
	fmt.Printf("通过指针访问值: %d\n\n", *ptr)
	fmt.Printf("address的值: %s, 指针地址: %p\n\n", *add, add)

	// ============ 4. 类型转换 ==========
	// 类型转换必须显式写出 Type(value)。Go 不进行数值类型的隐式转换。

	var x int = 100
	var y float64 = float64(x) // 必须显式转换，不能自动转换
	var z int32 = int32(x)

	fmt.Printf("int to float64: %d -> %.2f\n", x, y)
	fmt.Printf("int to int32: %d -> %d\n", x, z)

	// 字符串转换
	str1 := string(rune(65))    // Unicode 码点转字符串 "A"
	str2 := string(rune(20013)) // Unicode转字符串 "中"
	fmt.Printf("65转字符串: %s\n", str1)
	fmt.Printf("20013转字符串: %s\n\n", str2)

	// ============ 5. 基本类型转字符串 ==========
	//方法1: fmt.Sprintf() - [最通用，但性能较低]，类似Java的String.format()
	//方法2: strconv包 - 最高效，推荐使用
	//方法3: string() - 仅用于rune/byte

	// ============ 5.1 使用 fmt.Sprintf 格式化为字符串 ============
	// 整数转字符串
	shu := 25
	value := fmt.Sprintf("%d", shu)
	fmt.Printf("int -> string: %d -> \"%s\" (类型: %T)\n", shu, value, value)

	// 浮点数转字符串
	amount := 99.99
	amountStr1 := fmt.Sprintf("%.2f", amount) // 保留2位小数
	amountStr2 := fmt.Sprintf("%f", amount)   // 默认6位小数
	fmt.Printf("float64 -> string: %.2f -> \"%s\" 或 \"%s\"\n", amount, amountStr1, amountStr2)

	// ============ 5.2 整数转字符串 ============
	// strconv.Itoa() 和 strconv.FormatInt()
	phone := 123
	str6 := strconv.Itoa(phone) // int to ascii，最常用
	fmt.Printf("strconv.Itoa: %d -> \"%s\"\n", phone, str6)

	var num64 int64 = 456789
	str7 := strconv.FormatInt(num64, 10) // 10表示十进制，也支持2/8/16进制
	str8 := strconv.FormatInt(num64, 16) // 16进制
	fmt.Printf("strconv.FormatInt (10进制): %d -> \"%s\"\n", num64, str7)
	fmt.Printf("strconv.FormatInt (16进制): %d -> \"%s\"\n", num64, str8)

	// ============ 5.3 无符号整数转字符串 ============
	var unum uint64 = 999
	str9 := strconv.FormatUint(unum, 10)
	fmt.Printf("strconv.FormatUint: %d -> \"%s\"\n", unum, str9)

	// ============ 5.4 浮点数和布尔值转字符串 ============
	// strconv.FormatFloat()
	f := 3.1415926
	// FormatFloat(数值, 格式, 精度, 位数)
	// 格式: 'f'=小数, 'e'=科学计数, 'g'=自动
	str10 := strconv.FormatFloat(f, 'f', 2, 64)  // 保留2位小数
	str11 := strconv.FormatFloat(f, 'f', -1, 64) // -1表示最短形式
	str12 := strconv.FormatFloat(f, 'e', 2, 64)  // 科学计数法
	fmt.Printf("strconv.FormatFloat (2位小数): %.7f -> \"%s\"\n", f, str10)
	fmt.Printf("strconv.FormatFloat (最短形式): %.7f -> \"%s\"\n", f, str11)
	fmt.Printf("strconv.FormatFloat (科学计数): %.7f -> \"%s\"\n", f, str12)

	// strconv.FormatBool()
	bv := false
	str13 := strconv.FormatBool(bv)
	fmt.Printf("strconv.FormatBool: %t -> \"%s\"\n\n", bv, str13)

	// ============ 5.5 rune、byte 切片转字符串 ============
	// string() 在这里表示编码转换，不是数字格式化。

	// rune转字符串（单个Unicode字符）
	var r1 rune = '中'
	str14 := string(r1)
	fmt.Printf("rune -> string: %c -> \"%s\"\n", r1, str14)

	// byte切片转字符串
	bytes := []byte{'H', 'e', 'l', 'l', 'o'}
	str15 := string(bytes)
	fmt.Printf("[]byte -> string: %v -> \"%s\"\n", bytes, str15)

	// 注意：直接string(整数)不会得到你想要的结果！
	wrongStr := string(rune(65)) // 这会得到字符 "A"，而不是数字字符串 "65"
	fmt.Printf("错误示例: string(65) = \"%s\" (不是\"65\")\n\n", wrongStr)

	// ============ 5.6 字符串解析为基本类型 ============
	// 与 Java 的 parseInt 等方法类似，但 Go 通常同时返回“结果 + error”。
	parsedAge, ageErr := strconv.Atoi("25")
	parsedPrice, priceErr := strconv.ParseFloat("99.99", 64)
	parsedBool, boolErr := strconv.ParseBool("true")
	fmt.Printf("string -> int: %d, error: %v\n", parsedAge, ageErr)
	fmt.Printf("string -> float64: %.2f, error: %v\n", parsedPrice, priceErr)
	fmt.Printf("string -> bool: %t, error: %v\n\n", parsedBool, boolErr)

	// ============ 6. 常量和 iota ============
	// Java 使用 final 表示只能赋值一次；Go 使用 const 声明编译期常量。
	// const 不能使用 :=，也不能用于运行时才能确定的值。
	const courseName = "Go 基础"
	const maxRetry = 3
	const (
		statusPending = iota // 0
		statusRunning        // 1
		statusDone           // 2
	)
	fmt.Printf("课程: %s, 最大重试次数: %d\n", courseName, maxRetry)
	fmt.Printf("状态值: pending=%d, running=%d, done=%d\n\n", statusPending, statusRunning, statusDone)

	// ============ 7. Go 与 Java 写法对比 ============
	fmt.Println("--- 与Java对比 ---")
	comparisonRows := []string{
		"Java写法                        | Go等价写法",
		"--------------------------------|--------------------------------",
		"String.valueOf(123)             | strconv.Itoa(123)",
		"Integer.toString(123)           | strconv.Itoa(123)",
		"String.format(\"%d\", 123)        | fmt.Sprintf(\"%d\", 123)",
		"Float.toString(3.14)            | strconv.FormatFloat(3.14, 'f', -1, 64)",
		"Boolean.toString(true)          | strconv.FormatBool(true)",
		"\"\" + 123 (字符串拼接)            | fmt.Sprintf(\"%d\", 123)",
	}
	for _, row := range comparisonRows {
		fmt.Println(row)
	}
	fmt.Println()

}
