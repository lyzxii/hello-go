package main

import (
	"errors"
	"fmt"
)

var num int = test() //第一步被执行

func main() {

	//   func 函数名(参数列表) 返回类型 {
	//       // 函数体
	//       return 返回值
	//   }

	//1. _ 这个表示忽略，如果有返回值不想接受，那么可以使用_进行忽略
	//2. 基本数据类型和数组默认使用值传递，在函数内修改不会影响原值，如果希望在函数哪的变量能修改函数外的变量，可以传入变量的地址&
	//3. 函数内以指针的方式操作变量
	//4. 在Go中 函数也是一种数据类型，可以赋值给一个变量，通过该变量对函数进行调用，也可以作为参数传递
	//5. 为了简化数据类型定义，Go支持自定义的数据类型，基本语法：type 自定义数据类型名 数据类型，相当于起个别名
	// type myInt int ：给int类型起个别名叫myInt类型
	// 虽然是别名，但是go编译中认为myInt和int不是一个数据类型
	//6. 在同一个包下，不可以定义重名的函数
	//7. init 函数：初始化函数，可以用来进行初始化操作，每一个源文件可以包含一个init函数，该函数在main函数执行前，被Go运行调用
	//8. 第一步是变量初始化，然后执行init函数，最后执行main函数
	//9. 匿名函数，如果一个函数只使用一次，可以使用匿名函数，在定义匿名函数时候直接调用，这种方式的匿名函数只能调用一次，
	// 匿名函数定义如下：
	//    func(参数列表) 返回类型 {
	//         // 函数体
	//     }

	// 无参数
	func() {
		fmt.Println("立即执行")
	}() // () 表示立即调用

	// 带参数
	func(name string) {
		fmt.Printf("你好, %s\n", name)
	}("张三") // 传参并调用

	// 带返回值
	result2 := func(a, b int) int {
		return a + b
	}(5, 3) // 返回8

	// 定义
	add1 := func(a, b int) int {
		return a + b
	}

	// 使用（像普通函数一样）
	result3 := add1(10, 20)

	// 传入匿名函数
	res := calculate23(10, 5, func(x, y int) int {
		return x + y
	})
	fmt.Printf("结果 %d\n", res)

	result := add(10, 20)
	fmt.Printf("add(10, 20) = %d\n", result)

	addMethod := add //变量就是函数类型的变量，可以通过该变量对函数调用
	fmt.Printf("addMethod(10, 20) = %d\n", addMethod(10, 20))

	greet("张三")
	fmt.Println()

	// ============ 2. 多返回值 (Go特色) ============
	fmt.Println("--- 2. 多返回值 (Go特色) ---")

	sum, product := calculate(5, 3)
	fmt.Printf("5 和 3 的和: %d, 积: %d\n", sum, product)

	// 只接收部分返回值（用_忽略）
	onlySum, _ := calculate(8, 4)
	fmt.Printf("只要和: %d\n", onlySum)
	fmt.Println()

	// ============ 3. 命名返回值 ============
	fmt.Println("--- 3. 命名返回值 ---")

	q, r := divide(17, 5)
	fmt.Printf("17 / 5 = %d 余 %d\n", q, r)
	fmt.Println()

	// ============ 4. 错误处理模式 (多返回值的常见用法) ============
	fmt.Println("--- 4. 错误处理模式 ---")

	// 成功的情况
	result1, err1 := safeDivide(10, 2)
	if err1 != nil {
		fmt.Printf("错误: %v\n", err1)
	} else {
		fmt.Printf("10 / 2 = %.2f\n", result1)
	}

	// 失败的情况
	result2, err2 := safeDivide(10, 0)
	if err2 != nil {
		fmt.Printf("错误: %v\n", err2)
	} else {
		fmt.Printf("结果: %.2f\n", result2)
	}
	fmt.Println()

	// ============ 5. 可变参数函数 ============
	fmt.Println("--- 5. 可变参数函数 ---")

	sum1 := sum(1, 2, 3)
	fmt.Printf("sum(1,2,3) = %d\n", sum1)

	sum2 := sum(1, 2, 3, 4, 5)
	fmt.Printf("sum(1,2,3,4,5) = %d\n", sum2)

	// 传递切片
	numbers := []int{10, 20, 30}
	sum3 := sum(numbers...) // ... 展开切片
	fmt.Printf("sum(10,20,30) = %d\n", sum3)

	// 混合参数
	printInfo("张三", 25, 95, 87, 92)
	fmt.Println()

	// ============ 6. 函数作为值 ============
	fmt.Println("--- 6. 函数作为值 ---")

	// 将函数赋值给变量
	var fn func(int, int) int // 声明函数类型变量
	fn = add
	fmt.Printf("fn(5, 3) = %d\n", fn(5, 3))

	fn = multiply
	fmt.Printf("fn(5, 3) = %d\n", fn(5, 3))
	fmt.Println()

	// ============ 7. 函数作为参数 (高阶函数) ============
	fmt.Println("--- 7. 函数作为参数 (高阶函数) ---")

	result3 := calculate2(10, 5, add)
	fmt.Printf("calculate2(10, 5, add) = %d\n", result3)

	result4 := calculate2(10, 5, multiply)
	fmt.Printf("calculate2(10, 5, multiply) = %d\n", result4)

	// 使用自定义操作
	arr := []int{1, 2, 3, 4, 5}
	applyToAll(arr, func(n int) {
		fmt.Printf("%d的平方是%d\n", n, n*n)
	})
	fmt.Println()

	// ============ 8. 函数作为返回值 ============
	fmt.Println("--- 8. 函数作为返回值 ---")

	adder := makeAdder(10)                    // 返回一个函数
	fmt.Printf("adder(5) = %d\n", adder(5))   // 10 + 5
	fmt.Printf("adder(20) = %d\n", adder(20)) // 10 + 20

	multiplier := makeMultiplier(3)
	fmt.Printf("multiplier(5) = %d\n", multiplier(5))   // 3 * 5
	fmt.Printf("multiplier(10) = %d\n", multiplier(10)) // 3 * 10
	fmt.Println()

	// ============ 9. 匿名函数 ============
	fmt.Println("--- 9. 匿名函数 ---")

	// 定义并立即调用
	result5 := func(a, b int) int {
		return a + b
	}(5, 3)
	fmt.Printf("匿名函数结果: %d\n", result5)

	// 赋值给变量
	square := func(n int) int {
		return n * n
	}
	fmt.Printf("square(7) = %d\n", square(7))
	fmt.Println()

	// 10.闭包：闭包就是一个函数和与其相关的引用环境组合的一个整体
	// 闭包的本质依旧是一个匿名函数，只有这个函数引入外界的变量/参数
	//匿名函数 + 引用的变量/参数 = 闭包，闭包返回的是匿名函数+匿名函数以外的变量num
	// 返回有的是一个匿名函数，这个匿名函数引用到函数外的变量/参数，因此这个匿名函数就和变量/参数形成一个整体，构成闭包
	// 闭包中使用的变量/参数会一直保存在内存中，所以回一直使用，这意味着闭包不可滥用（对内存消耗大）

	// 闭包示例1：计数器
	counter := makeCounter()
	fmt.Printf("counter() = %d\n", counter()) // 1
	fmt.Printf("counter() = %d\n", counter()) // 2
	fmt.Printf("counter() = %d\n", counter()) // 3

	// 每个闭包有独立的状态
	counter2 := makeCounter()
	fmt.Printf("counter2() = %d\n", counter2()) // 1
	fmt.Println()

	// 闭包示例2：斐波那契数列
	fmt.Println("斐波那契数列:")
	fib := fibonacci()
	for i := 0; i < 10; i++ {
		fmt.Printf("%d ", fib())
	}
	fmt.Println("\n")

	// defer 是在函数执行完毕后，及时的释放资源
	//遇到defer 语句后，会将后面的代码语句压入栈中，也会将相关的值同时拷贝到栈中，不会随着函数后面的变化而变化
	
	deferDemo()
	fmt.Println()

	// defer的实际应用
	fmt.Println("defer的常见用法:")
	processFile()
	fmt.Println()

	// ============ 12. 递归函数 ============
	fmt.Println("--- 12. 递归函数 ---")

	fmt.Printf("阶乘 factorial(5) = %d\n", factorial(5))
	fmt.Printf("斐波那契 fib(8) = %d\n", fibRecursive(8))
	fmt.Println()

	// ============ 13. 函数类型别名 ============
	fmt.Println("--- 13. 函数类型别名 ---")

	var op Operation = add
	fmt.Printf("使用类型别名: op(10, 5) = %d\n", op(10, 5))
	fmt.Println()

	// ============ Go vs Java 主要区别 ============
	fmt.Println("=== Go vs Java 函数对比 ===\n")

	fmt.Println("--- 区别1: 多返回值 ---")
	fmt.Println("Go:   func divide(a, b int) (int, int) { return a/b, a%b }")
	fmt.Println("Java: 不支持，需要返回数组或对象")
	fmt.Println()

	fmt.Println("--- 区别2: 命名返回值 ---")
	fmt.Println("Go:   func divide(a, b int) (quotient, remainder int) { ... }")
	fmt.Println("Java: 不支持")
	fmt.Println()

	fmt.Println("--- 区别3: 错误处理 ---")
	fmt.Println("Go:   result, err := doSomething(); if err != nil { ... }")
	fmt.Println("Java: try { result = doSomething(); } catch (Exception e) { ... }")
	fmt.Println()

	fmt.Println("--- 区别4: 可变参数 ---")
	fmt.Println("Go:   func sum(nums ...int) { ... }")
	fmt.Println("Java: void sum(int... nums) { ... }")
	fmt.Println("语法相似，但Go的...在类型后")
	fmt.Println()

	fmt.Println("--- 区别5: 函数是一等公民 ---")
	fmt.Println("Go:   var fn func(int) int = someFunc")
	fmt.Println("Java: 需要函数式接口或Lambda表达式")
	fmt.Println()

	fmt.Println("--- 区别6: defer语句 ---")
	fmt.Println("Go:   defer cleanup() // 函数结束时执行")
	fmt.Println("Java: try-with-resources 或 finally")
	fmt.Println()

	fmt.Println("--- 区别7: 没有方法重载 ---")
	fmt.Println("Go:   不支持同名不同参数的函数")
	fmt.Println("Java: 支持方法重载")
	fmt.Println()

	fmt.Println("--- 区别8: 没有默认参数 ---")
	fmt.Println("Go:   不支持默认参数，可用可变参数或选项模式")
	fmt.Println("Java: 通过方法重载实现")
	fmt.Println()

	// ============ 最佳实践 ============
	fmt.Println("=== 最佳实践 ===")
	fmt.Println("1. 错误作为最后一个返回值返回")
	fmt.Println("2. 使用命名返回值提高可读性（复杂函数）")
	fmt.Println("3. defer用于资源清理（关闭文件、解锁等）")
	fmt.Println("4. 避免过深的闭包嵌套")
	fmt.Println("5. 函数名用驼峰命名，首字母大写表示导出（public）")
	fmt.Println("6. 单一职责原则，函数功能要单一")
	fmt.Println("7. 复杂参数用结构体封装，避免过多参数")
}

// ============ 函数定义示例 ============

// 1. 基本函数：两个参数，一个返回值
func add(a int, b int) int {
	return a + b
}

// 参数类型相同时可以简写
func multiply(a, b int) int {
	return a * b
}

func test() int {
	fmt.Printf("test 函数，变量定义第一步执行")
	return 10
}

func init() {
	fmt.Printf("init 方法第二步执行")
}

// 无返回值的函数
func greet(name string) {
	fmt.Printf("你好, %s!\n", name)
}

// 2. 多返回值，多个返回值需要用()括起来，如果是一个返回值，则()可以省略
func calculate(a, b int) (int, int) {
	sum := a + b
	product := a * b
	return sum, product
}

// 3. 命名返回值（可以直接使用return）
func divide(a, b int) (quotient, remainder int) {
	quotient = a / b
	remainder = a % b
	return // 自动返回命名的返回值
}

// 4. 错误处理模式
// 如果error不为空，说明出错了，如果error为空，则说明正常处理
func safeDivide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("除数不能为0")
	}
	return a / b, nil
}

// 5. 可变参数
func sum(numbers ...int) int {
	total := 0
	for _, num := range numbers {
		total += num
	}
	return total
}

// 混合固定参数和可变参数
func printInfo(name string, age int, scores ...int) {
	fmt.Printf("姓名: %s, 年龄: %d\n", name, age)
	fmt.Printf("成绩: %v\n", scores)
}

// 7. 高阶函数：接受函数作为参数
func calculate2(a, b int, operation func(int, int) int) int {
	return operation(a, b)
}

func applyToAll(arr []int, fn func(int)) {
	for _, num := range arr {
		fn(num)
	}
}

// 8. 返回函数
func makeAdder(x int) func(int) int {
	return func(y int) int {
		return x + y
	}
}

func makeMultiplier(factor int) func(int) int {
	return func(n int) int {
		return n * factor
	}
}

// 10. 闭包
func makeCounter() func() int {
	count := 0 // 被闭包捕获的变量
	return func() int {
		count++
		return count
	}
}

// 斐波那契闭包
func fibonacci() func() int {
	a, b := 0, 1
	return func() int {
		result := a
		a, b = b, a+b
		return result
	}
}

// 接受函数参数的函数
func calculate23(a, b int, op func(int, int) int) int {
	return op(a, b)
}

// 11. defer演示
func deferDemo() {
	fmt.Println("函数开始")
	defer fmt.Println("defer 1 (最后执行)")
	defer fmt.Println("defer 2 (倒数第二)")
	defer fmt.Println("defer 3 (倒数第三)")
	fmt.Println("函数结束")
	// defer按LIFO顺序执行（后进先出）
}

// defer的实际应用：资源清理
func processFile() {
	fmt.Println("打开文件...")
	defer fmt.Println("关闭文件...") // 函数结束时自动执行

	fmt.Println("读取文件...")
	fmt.Println("处理数据...")
	// 无论函数如何返回，defer都会执行
}

// 12. 递归函数
func factorial(n int) int {
	if n <= 1 {
		return 1
	}
	return n * factorial(n-1)
}

func fibRecursive(n int) int {
	if n <= 1 {
		return n
	}
	return fibRecursive(n-1) + fibRecursive(n-2)
}

// 13. 函数类型别名
type Operation func(int, int) int

// init函数（特殊函数，包初始化时自动执行）
func init() {
	// 在main之前自动执行
	// 可以有多个init函数
	// fmt.Println("init函数执行")
}
