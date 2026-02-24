package main

import "fmt"

func main() {
	fmt.Println("=== Go语言匿名函数详解 ===\n")

	// ============ 1. 什么是匿名函数 ============
	fmt.Println("--- 1. 什么是匿名函数 ---")
	fmt.Println("匿名函数 = 没有名字的函数")
	fmt.Println("也叫：Lambda表达式、函数字面量")
	fmt.Println()

	// ============ 2. 基本语法 ============
	fmt.Println("--- 2. 基本语法 ---")
	fmt.Println("func(参数列表) 返回类型 {")
	fmt.Println("    // 函数体")
	fmt.Println("}")
	fmt.Println()

	// ============ 3. 定义并立即调用 ============
	fmt.Println("--- 3. 定义并立即调用 ---")
	
	// 示例1: 最简单的匿名函数
	func() {
		fmt.Println("这是一个匿名函数")
	}()  // () 表示立即调用
	
	// 示例2: 带参数的匿名函数
	func(name string) {
		fmt.Printf("你好, %s!\n", name)
	}("张三")  // 传参并立即调用
	
	// 示例3: 带返回值的匿名函数
	result := func(a, b int) int {
		return a + b
	}(5, 3)  // 立即调用并获取返回值
	fmt.Printf("5 + 3 = %d\n", result)
	fmt.Println()

	// ============ 4. 赋值给变量 ============
	fmt.Println("--- 4. 赋值给变量（最常用） ---")
	
	// 定义匿名函数并赋值给变量
	add := func(a, b int) int {
		return a + b
	}
	
	// 像普通函数一样使用
	fmt.Printf("add(10, 20) = %d\n", add(10, 20))
	fmt.Printf("add(5, 8) = %d\n", add(5, 8))
	
	// 可以重新赋值
	multiply := func(a, b int) int {
		return a * b
	}
	fmt.Printf("multiply(3, 4) = %d\n", multiply(3, 4))
	fmt.Println()

	// ============ 5. 各种类型的匿名函数 ============
	fmt.Println("--- 5. 各种类型的匿名函数 ---")
	
	// 无参数无返回值
	sayHello := func() {
		fmt.Println("Hello!")
	}
	sayHello()
	
	// 多个参数
	concat := func(a, b, c string) string {
		return a + b + c
	}
	fmt.Printf("concat结果: %s\n", concat("Go", "语", "言"))
	
	// 多个返回值
	divMod := func(a, b int) (int, int) {
		return a / b, a % b
	}
	q, r := divMod(17, 5)
	fmt.Printf("17 / 5 = %d 余 %d\n", q, r)
	
	// 可变参数
	sum := func(nums ...int) int {
		total := 0
		for _, n := range nums {
			total += n
		}
		return total
	}
	fmt.Printf("sum(1,2,3,4,5) = %d\n", sum(1, 2, 3, 4, 5))
	fmt.Println()

	// ============ 6. 作为函数参数 ============
	fmt.Println("--- 6. 匿名函数作为参数 ---")
	
	// 定义一个接受函数参数的函数
	calculate := func(a, b int, operation func(int, int) int) int {
		return operation(a, b)
	}
	
	// 传入匿名函数
	result1 := calculate(10, 5, func(x, y int) int {
		return x + y
	})
	fmt.Printf("10 + 5 = %d\n", result1)
	
	result2 := calculate(10, 5, func(x, y int) int {
		return x - y
	})
	fmt.Printf("10 - 5 = %d\n", result2)
	
	result3 := calculate(10, 5, func(x, y int) int {
		return x * y
	})
	fmt.Printf("10 * 5 = %d\n", result3)
	fmt.Println()

	// ============ 7. 作为函数返回值 ============
	fmt.Println("--- 7. 匿名函数作为返回值 ---")
	
	// 函数工厂：返回匿名函数
	makeAdder := func(x int) func(int) int {
		return func(y int) int {
			return x + y
		}
	}
	
	add10 := makeAdder(10)  // 创建一个加10的函数
	fmt.Printf("add10(5) = %d\n", add10(5))
	fmt.Printf("add10(20) = %d\n", add10(20))
	
	add100 := makeAdder(100)  // 创建一个加100的函数
	fmt.Printf("add100(5) = %d\n", add100(5))
	fmt.Println()

	// ============ 8. 闭包（Closure） ============
	fmt.Println("--- 8. 闭包：匿名函数捕获外部变量 ---")
	
	// 计数器闭包
	counter := func() func() int {
		count := 0  // 被闭包捕获的变量
		return func() int {
			count++
			return count
		}
	}()
	
	fmt.Printf("counter() = %d\n", counter())  // 1
	fmt.Printf("counter() = %d\n", counter())  // 2
	fmt.Printf("counter() = %d\n", counter())  // 3
	fmt.Println()
	
	// 每个闭包有自己的状态
	counter2 := func() func() int {
		count := 0
		return func() int {
			count++
			return count
		}
	}()
	fmt.Printf("counter2() = %d\n", counter2())  // 1（独立的计数）
	fmt.Println()

	// ============ 9. 实际应用示例 ============
	fmt.Println("--- 9. 实际应用示例 ---")
	
	// 示例1: 切片排序自定义比较函数
	fmt.Println("示例1: 过滤切片")
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	
	// 使用匿名函数过滤
	filter := func(nums []int, condition func(int) bool) []int {
		result := []int{}
		for _, num := range nums {
			if condition(num) {
				result = append(result, num)
			}
		}
		return result
	}
	
	// 过滤出偶数
	evens := filter(numbers, func(n int) bool {
		return n%2 == 0
	})
	fmt.Printf("偶数: %v\n", evens)
	
	// 过滤出大于5的数
	greaterThan5 := filter(numbers, func(n int) bool {
		return n > 5
	})
	fmt.Printf("大于5: %v\n", greaterThan5)
	fmt.Println()
	
	// 示例2: map映射
	fmt.Println("示例2: map映射")
	mapFunc := func(nums []int, transform func(int) int) []int {
		result := []int{}
		for _, num := range nums {
			result = append(result, transform(num))
		}
		return result
	}
	
	// 每个数平方
	squares := mapFunc(numbers, func(n int) int {
		return n * n
	})
	fmt.Printf("平方: %v\n", squares)
	
	// 每个数乘以10
	times10 := mapFunc(numbers, func(n int) int {
		return n * 10
	})
	fmt.Printf("乘以10: %v\n", times10)
	fmt.Println()
	
	// 示例3: defer中使用匿名函数
	fmt.Println("示例3: defer中使用匿名函数")
	processWithDefer := func() {
		fmt.Println("  开始处理")
		
		defer func() {
			fmt.Println("  清理资源（defer匿名函数）")
		}()
		
		fmt.Println("  执行主要逻辑")
	}
	processWithDefer()
	fmt.Println()
	
	// 示例4: goroutine中使用匿名函数
	fmt.Println("示例4: goroutine中使用匿名函数")
	go func() {
		fmt.Println("  这是一个匿名goroutine")
	}()
	// 注意：需要等待goroutine执行（这里简化了）
	fmt.Println()

	// ============ 10. 匿名函数的类型声明 ============
	fmt.Println("--- 10. 匿名函数的类型声明 ---")
	
	// 声明函数类型
	var myFunc func(int, int) int
	
	// 赋值匿名函数
	myFunc = func(a, b int) int {
		return a + b
	}
	fmt.Printf("myFunc(3, 4) = %d\n", myFunc(3, 4))
	
	// 重新赋值
	myFunc = func(a, b int) int {
		return a * b
	}
	fmt.Printf("myFunc(3, 4) = %d\n", myFunc(3, 4))
	fmt.Println()

	// ============ Go vs Java 对比 ============
	fmt.Println("=== Go vs Java 匿名函数对比 ===\n")

	fmt.Println("--- Go的匿名函数 ---")
	fmt.Println("// 语法简洁")
	fmt.Println("add := func(a, b int) int {")
	fmt.Println("    return a + b")
	fmt.Println("}")
	fmt.Println("result := add(5, 3)")
	fmt.Println()

	fmt.Println("--- Java的Lambda表达式 ---")
	fmt.Println("// Java 8+")
	fmt.Println("BiFunction<Integer, Integer, Integer> add = (a, b) -> a + b;")
	fmt.Println("int result = add.apply(5, 3);")
	fmt.Println()
	fmt.Println("// Java 7及以前（匿名内部类）")
	fmt.Println("Function<Integer, Integer> square = new Function<Integer, Integer>() {")
	fmt.Println("    public Integer apply(Integer n) {")
	fmt.Println("        return n * n;")
	fmt.Println("    }")
	fmt.Println("};")
	fmt.Println()

	// ============ 注意事项 ============
	fmt.Println("=== 注意事项 ===")
	fmt.Println()
	fmt.Println("1. 闭包变量陷阱")
	demonstrateClosureTrap()
	fmt.Println()

	fmt.Println("2. 匿名函数可以递归（但需要先声明变量）")
	demonstrateRecursiveAnonymous()
	fmt.Println()

	// ============ 最佳实践 ============
	fmt.Println("=== 最佳实践 ===")
	fmt.Println("1. 短小的函数适合用匿名函数")
	fmt.Println("2. 只用一次的函数可以用匿名函数")
	fmt.Println("3. 回调函数常用匿名函数")
	fmt.Println("4. 闭包要注意变量捕获问题")
	fmt.Println("5. 复杂逻辑建议定义命名函数")
}

// 演示闭包陷阱
func demonstrateClosureTrap() {
	fmt.Println("  闭包陷阱示例:")
	
	// 错误示例
	funcs := []func(){}
	for i := 0; i < 3; i++ {
		funcs = append(funcs, func() {
			fmt.Printf("    错误方式 i = %d\n", i)  // 所有闭包共享同一个i
		})
	}
	for _, f := range funcs {
		f()  // 都输出3
	}
	
	// 正确示例
	funcs2 := []func(){}
	for i := 0; i < 3; i++ {
		i := i  // 创建新变量
		funcs2 = append(funcs2, func() {
			fmt.Printf("    正确方式 i = %d\n", i)
		})
	}
	for _, f := range funcs2 {
		f()  // 输出0, 1, 2
	}
}

// 演示递归匿名函数
func demonstrateRecursiveAnonymous() {
	// 必须先声明变量
	var factorial func(int) int
	
	// 然后赋值
	factorial = func(n int) int {
		if n <= 1 {
			return 1
		}
		return n * factorial(n-1)  // 可以调用自己
	}
	
	fmt.Printf("  递归匿名函数: factorial(5) = %d\n", factorial(5))
}
