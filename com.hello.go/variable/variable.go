package main

import (
	"fmt"
	"strconv"
)

//在Go语言中，如果要运行一个包含main函数的程序，package必须声明为main，而不是其他名字。
//你的代码写的是package variable，这会让Go认为这是一个库包，而不是可执行程序。

func main() {
	//第一部分： 变量定义示例：
	//1. var 名字 类型
	//2. var 名字，不写类型，自动推导
	//3. name:=value，最常用
	//4.批量申明

	// 方式1: 完整声明（指定类型）
	var name string = "张三"
	var age int = 25

	// 方式2: 类型推导（省略类型）
	var city = "北京"

	// 方式3: 短变量声明（最常用，只能在函数内使用）
	country := "中国"
	isStudent := true

	// 方式4: 批量声明
	var (
		username = "admin"
		password = "123456"
		port     = 8080
	)
	//声明多个，但是不初始化值。默认是使用0值
	var size, num int
	fmt.Println(size, num)

	// 输出变量
	println("姓名:", name)
	println("年龄:", age)
	println("城市:", city)
	println("国家:", country)
	println("是否学生:", isStudent)
	println("用户名:", username)
	println("密码:", password)
	println("端口:", port)

	//第一部分： 包名+变量名
	//包名的相关知识：字母数字和下划线，不以数字开头，严格区分大小写
	//包名是从$GOPATH/src/后开始计算的，使用/进行路径分割
	//包名package尽量保持和目录一致，简单，有意义，不与标准库冲突
	//在Go语言中，如果要运行一个包含main函数的程序，package必须声明为main，而不是其他名字。
	//main包是一个程序的入口包，所以main函数所在的包一般定义为main包，如果不定义为main包，则不能执行
	//在同一个包下，不可以定义重名的函数
	//包可以定义别名，取完包的别名后，原来的包名不再使用，在调用函数时候的前面需要使用包名.方法进行调用
	//在函数调用时需要定位到所在的包
	//如果有多个包，可以一次性导入，使用()

	//变量名，函数名、常量名：采用驼峰命名，如果首字母大写，表示可以被其他包访问，如果首字母小写只能在本包使用（大小写来控制权限）

	//第三部分：基本数据类型
	//主要包括：布尔类型、整数类型、浮点类型、字符串类型

	// ============ 1. 布尔类型 ============
	// 使用bool，占用1个字节，默认值是false

	var isValid bool // 默认值: false
	var isReady bool = true
	fmt.Printf("isValid 默认值: %v (类型: %T)\n", isValid, isValid)
	fmt.Printf("isReady 值: %v\n\n", isReady)

	// ============ 2. 整数类型 ============

	// 有符号整数
	var i8 int8   // 占用1个字节，-128 到 127，默认值: 0，相当于Java中的byte
	var i16 int16 // 占用2个字节，-32768 到 32767，相当于Java中的 short
	var i32 int32 // 占用4个字节，-2^31 到 2^31-1 ，相当于Java中的int
	var i64 int64 // 占用8个字节，-2^63 到 2^63-1，相当于Java中的long
	var i int     // 占用4或8个字节，根据系统位数，32位系统是int32（4个字节），64位系统是int64（8个字节）

	// 无符号整数
	var ui8 uint8   // 占用1个字节，0 到 255
	var ui16 uint16 // 占用2个字节，0 到 65535，相当于Java中的char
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

	// ============ 3. 浮点类型 ============

	var f32 float32 // 单精度，默认值: 0.0 ，相当于Java中的float
	var f64 float64 // 双精度，默认值: 0.0 ，相当于Java的double

	fmt.Printf("float32 默认值: %f\n", f32)
	fmt.Printf("float64 默认值: %f\n", f64)

	// 赋值示例
	pi := 3.14159 // 自动推导为float64
	var price float32 = 99.99
	fmt.Printf("pi: %.5f, price: %.2f\n\n", pi, price)

	// ============ 4. 复数类型, 很少使用，咱不学习============

	var c64 complex64   // 默认值: (0+0i)
	var c128 complex128 // 默认值: (0+0i)

	fmt.Printf("complex64 默认值: %v\n", c64)
	fmt.Printf("complex128 默认值: %v\n", c128)

	// 赋值示例
	c1 := 3 + 4i
	c2 := complex(5, 6) // 5+6i
	fmt.Printf("c1: %v, c2: %v\n\n", c1, c2)

	// ============ 5. 字符串类型 ============

	var str string // 默认值: "" (空字符串), UTF-8编码，不可变
	fmt.Printf("string 默认值: '%s' (长度: %d)\n", str, len(str))

	// 赋值示例
	lName := "Go语言"
	multiLine := `这是一个
		多行字符串
		可以包含换行`

	fmt.Printf("lName: %s\n", lName)
	fmt.Printf("multiLine: %s\n\n", multiLine)

	// ============ 6. 指针类型 ============
	// &+变量 可以获取这个变量内存地址
	// *type 表示指向type类型的指针，指针类型是*type，默认值是nil
	// * 指针就是解应用，
	var ptr *int // 默认值: nil
	fmt.Printf("指针默认值: %v\n", ptr)

	number := 30
	var ptr2 *int = &number
	fmt.Printf("ptr2: %d\n", *ptr2)

	mNum := 42
	ptr = &num // 取地址
	address := "上海"
	var add *string = &address
	fmt.Printf("mNum的值: %d, 地址: %p\n", mNum, ptr)
	fmt.Printf("通过指针访问值: %d\n\n", *ptr)
	fmt.Printf("address的指针: %d\n\n", add)

	// 第四部分：类型转换
	//类型转换必须显示转换，无法隐式转换，直接使用type(value)进行转换

	var x int = 100
	var y float64 = float64(x) // 必须显式转换，不能自动转换
	var z int32 = int32(x)

	fmt.Printf("int to float64: %d -> %.2f\n", x, y)
	fmt.Printf("int to int32: %d -> %d\n", x, z)

	// 字符串转换
	str1 := string(65)          // ASCII码转字符串 "A"
	str2 := string(rune(20013)) // Unicode转字符串 "中"
	fmt.Printf("65转字符串: %s\n", str1)
	fmt.Printf("20013转字符串: %s\n\n", str2)

	//基本类型转字符串
	//方法1: fmt.Sprintf() - [最通用，但性能较低]，类似Java的String.format()
	//方法2: strconv包 - 最高效，推荐使用
	//方法3: string() - 仅用于rune/byte

	// 整数转字符串
	shu := 25
	value := fmt.Sprintf("%d", shu)
	fmt.Printf("int -> string: %d -> \"%s\" (类型: %T)\n", shu, value, value)

	// 浮点数转字符串
	amount := 99.99
	amountStr1 := fmt.Sprintf("%.2f", amount) // 保留2位小数
	amountStr2 := fmt.Sprintf("%f", amount)   // 默认6位小数
	fmt.Printf("float64 -> string: %.2f -> \"%s\" 或 \"%s\"\n", amount, amountStr1, amountStr2)

	//strconv包 - 最高效，推荐使用
	// 2.1 整数转字符串 - strconv.Itoa() 和 strconv.FormatInt()
	phone := 123
	str6 := strconv.Itoa(phone) // int to ascii，最常用
	fmt.Printf("strconv.Itoa: %d -> \"%s\"\n", phone, str6)

	var num64 int64 = 456789
	str7 := strconv.FormatInt(num64, 10) // 10表示十进制，也支持2/8/16进制
	str8 := strconv.FormatInt(num64, 16) // 16进制
	fmt.Printf("strconv.FormatInt (10进制): %d -> \"%s\"\n", num64, str7)
	fmt.Printf("strconv.FormatInt (16进制): %d -> \"%s\"\n", num64, str8)

	// 2.2 无符号整数转字符串
	var unum uint64 = 999
	str9 := strconv.FormatUint(unum, 10)
	fmt.Printf("strconv.FormatUint: %d -> \"%s\"\n", unum, str9)

	// 2.3 浮点数转字符串 - strconv.FormatFloat()
	f := 3.1415926
	// FormatFloat(数值, 格式, 精度, 位数)
	// 格式: 'f'=小数, 'e'=科学计数, 'g'=自动
	str10 := strconv.FormatFloat(f, 'f', 2, 64)  // 保留2位小数
	str11 := strconv.FormatFloat(f, 'f', -1, 64) // -1表示最短形式
	str12 := strconv.FormatFloat(f, 'e', 2, 64)  // 科学计数法
	fmt.Printf("strconv.FormatFloat (2位小数): %.7f -> \"%s\"\n", f, str10)
	fmt.Printf("strconv.FormatFloat (最短形式): %.7f -> \"%s\"\n", f, str11)
	fmt.Printf("strconv.FormatFloat (科学计数): %.7f -> \"%s\"\n", f, str12)

	// 2.4 布尔值转字符串 - strconv.FormatBool()
	bv := false
	str13 := strconv.FormatBool(bv)
	fmt.Printf("strconv.FormatBool: %t -> \"%s\"\n\n", bv, str13)

	// 方法3: string() - 仅用于rune/byte

	// rune转字符串（单个Unicode字符）
	var r1 rune = '中'
	str14 := string(r1)
	fmt.Printf("rune -> string: %c -> \"%s\"\n", r1, str14)

	// byte切片转字符串
	bytes := []byte{'H', 'e', 'l', 'l', 'o'}
	str15 := string(bytes)
	fmt.Printf("[]byte -> string: %v -> \"%s\"\n", bytes, str15)

	// 注意：直接string(整数)不会得到你想要的结果！
	wrongStr := string(65) // 这会得到ASCII字符'A'，而不是"65"
	fmt.Printf("错误示例: string(65) = \"%s\" (不是\"65\")\n\n", wrongStr)

	// ============ 对比Java的方式 ============
	fmt.Println("--- 与Java对比 ---")
	fmt.Println("Java写法                        | Go等价写法")
	fmt.Println("--------------------------------|--------------------------------")
	fmt.Println("String.valueOf(123)             | strconv.Itoa(123)")
	fmt.Println("Integer.toString(123)           | strconv.Itoa(123)")
	fmt.Println("String.format(\"%d\", 123)        | fmt.Sprintf(\"%d\", 123)")
	fmt.Println("Float.toString(3.14)            | strconv.FormatFloat(3.14, 'f', -1, 64)")
	fmt.Println("Boolean.toString(true)          | strconv.FormatBool(true)")
	fmt.Println("\"\" + 123 (字符串拼接)            | fmt.Sprintf(\"%d\", 123)")
	fmt.Println()

}
