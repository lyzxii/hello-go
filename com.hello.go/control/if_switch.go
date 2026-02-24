package main

import (
	"fmt"
	"time"
)

func main() {

	//第一部分：if语句
	//特性	        Go	                Java	          说明
	//条件括号	    不需要 if x > 0	    必需 if (x > 0)	  Go更简洁
	//大括号	        必需 { }	            单语句可省略	      Go强制要求
	//初始化语句	    if x := 10; x > 0	❌ 不支持	      Go特有
	//变量作用域	    仅在if块内	        需提前声明	      Go更安全
	//三元运算符	    ❌ 无	            ✅ x ? y : z	  Go用if-else

	age := 20
	// Go的if不需要括号！
	if age >= 18 {
		fmt.Println("已成年")
	}

	// if-else
	score := 75
	if score >= 60 {
		fmt.Println("及格")
	} else {
		fmt.Println("不及格")
	}

	// if-else if-else
	grade := 85
	if grade >= 90 {
		fmt.Println("优秀")
	} else if grade >= 80 {
		fmt.Println("良好")
	} else if grade >= 60 {
		fmt.Println("及格")
	} else {
		fmt.Println("不及格")
	}
	fmt.Println()

	// ============ 2. if 的初始化语句 (Go特色) ============
	fmt.Println("--- 2. if 的初始化语句 (Go特有) ---")

	// 在if中声明变量，作用域仅限于if块
	if num := 10; num > 0 {
		fmt.Printf("num = %d 是正数\n", num)
		// num在这里可用
	}
	// fmt.Println(num)  // 错误：num在这里不可用

	// 实际应用：处理函数返回值
	if length := len("Hello"); length > 3 {
		fmt.Printf("字符串长度 %d 大于3\n", length)
	}

	// 常见模式：错误处理
	if err := doSomething(); err != nil {
		fmt.Printf("发生错误: %v\n", err)
	} else {
		fmt.Println("操作成功")
	}
	fmt.Println()

	//第二部分：switch语句

	//特性	          Go	          Java	          说明
	//自动break	      自动	          需显式写	      Go防止忘记
	//fallthrough	  用关键字	      默认行为	      Go需显式声明
	//无条件switch	  switch { }      不支持	          替代if-else链
	//case表达式	      任意表达式	      仅常量	          Go更灵活
	//多值匹配	      case 1, 2, 3:	  需多个case	      Go更简洁
	//类型判断	      switch x.(type) 用instanceof	  Go特有
	//初始化语句	      支持	          不支持	          Go特有

	day := 3
	switch day {
	case 1:
		fmt.Println("星期一")
	case 2:
		fmt.Println("星期二")
	case 3:
		fmt.Println("星期三") // 自动break，不会继续执行
	case 4:
		fmt.Println("星期四")
	case 5:
		fmt.Println("星期五")
	default:
		fmt.Println("周末")
	}
	fmt.Println()

	// ============ 4. switch 多值匹配 ============
	fmt.Println("--- 4. switch 多值匹配 ---")

	month := 2
	switch month {
	case 1, 3, 5, 7, 8, 10, 12:
		fmt.Println("这个月有31天")
	case 4, 6, 9, 11:
		fmt.Println("这个月有30天")
	case 2:
		fmt.Println("这个月有28或29天")
	default:
		fmt.Println("无效的月份")
	}
	fmt.Println()

	// ============ 5. switch 无条件 (替代if-else链) ============
	fmt.Println("--- 5. switch 无条件 (Go特色) ---")

	score2 := 85
	// switch后面可以不跟变量
	switch {
	case score2 >= 90:
		fmt.Println("A级")
	case score2 >= 80:
		fmt.Println("B级")
	case score2 >= 70:
		fmt.Println("C级")
	case score2 >= 60:
		fmt.Println("D级")
	default:
		fmt.Println("E级")
	}
	fmt.Println()

	// ============ 6. switch 的初始化语句 ============
	fmt.Println("--- 6. switch 的初始化语句 ---")

	// 在switch中声明变量
	switch hour := time.Now().Hour(); {
	case hour < 12:
		fmt.Printf("现在是 %d 点，上午好！\n", hour)
	case hour < 18:
		fmt.Printf("现在是 %d 点，下午好！\n", hour)
	default:
		fmt.Printf("现在是 %d 点，晚上好！\n", hour)
	}
	fmt.Println()

	// ============ 7. fallthrough 关键字 ============
	fmt.Println("--- 7. fallthrough 关键字 ---")

	num := 1
	switch num {
	case 1:
		fmt.Println("执行case 1")
		fallthrough // 强制执行下一个case
	case 2:
		fmt.Println("执行case 2 (被fallthrough)")
		// 注意：fallthrough后不会判断条件，直接执行下一个case
	case 3:
		fmt.Println("执行case 3")
	}
	fmt.Println()

	// ============ 8. switch 类型判断 (type switch) ============
	fmt.Println("--- 8. 类型判断 switch (Go特有) ---")

	var i interface{} = "Hello" // 空接口，可以存储任何类型

	switch v := i.(type) { // type是关键字
	case int:
		fmt.Printf("i 是 int 类型，值为 %d\n", v)
	case string:
		fmt.Printf("i 是 string 类型，值为 %s\n", v)
	case bool:
		fmt.Printf("i 是 bool 类型，值为 %t\n", v)
	default:
		fmt.Printf("未知类型: %T\n", v)
	}
	fmt.Println()

	// ============ Go vs Java 主要区别 ============
	fmt.Println("=== Go vs Java 主要区别 ===\n")

	fmt.Println("--- 区别1: if 条件不需要括号 ---")
	fmt.Println("Go写法:   if x > 0 { ... }")
	fmt.Println("Java写法: if (x > 0) { ... }")
	fmt.Println("注意: Go的大括号 { } 是必需的，不能省略")
	fmt.Println()

	fmt.Println("--- 区别2: if 支持初始化语句 ---")
	fmt.Println("Go写法:   if num := 10; num > 0 { ... }")
	fmt.Println("Java写法: 不支持，需要先声明变量")
	fmt.Println("好处: 变量作用域更小，代码更清晰")
	fmt.Println()

	fmt.Println("--- 区别3: switch 自动 break ---")
	x := 2
	fmt.Printf("Go中 switch case %d:\n", x)
	switch x {
	case 1:
		fmt.Println("  case 1")
	case 2:
		fmt.Println("  case 2 (自动break)")
	case 3:
		fmt.Println("  case 3")
	}
	fmt.Println("Java需要显式写 break，否则会继续执行")
	fmt.Println()

	fmt.Println("--- 区别4: switch 可以无条件 ---")
	y := 15
	fmt.Printf("Go中处理 y=%d:\n", y)
	switch {
	case y < 10:
		fmt.Println("  小于10")
	case y < 20:
		fmt.Println("  10到20之间")
	default:
		fmt.Println("  大于等于20")
	}
	fmt.Println("Java的switch必须有条件表达式")
	fmt.Println()

	fmt.Println("--- 区别5: case 可以是表达式 ---")
	z := 25
	fmt.Printf("Go中判断 z=%d:\n", z)
	switch {
	case z%2 == 0:
		fmt.Println("  偶数")
	case z%2 == 1:
		fmt.Println("  奇数")
	}
	fmt.Println("Java的case只能是常量")
	fmt.Println()

	fmt.Println("--- 区别6: 支持多值匹配 ---")
	char := 'a'
	fmt.Printf("Go中判断字符 '%c':\n", char)
	switch char {
	case 'a', 'e', 'i', 'o', 'u':
		fmt.Println("  是元音字母")
	default:
		fmt.Println("  是辅音字母")
	}
	fmt.Println("Java需要多个case (或Java 14+的新语法)")
	fmt.Println()

	fmt.Println("--- 区别7: 类型判断 switch ---")
	fmt.Println("Go支持: switch v := x.(type) { ... }")
	fmt.Println("Java使用: instanceof 运算符")
	fmt.Println()

	// ============ 实际应用示例 ============
	fmt.Println("=== 实际应用示例 ===\n")

	fmt.Println("--- 示例1: 错误处理模式 ---")
	result, err := divide(10, 2)
	if err != nil {
		fmt.Printf("错误: %v\n", err)
	} else {
		fmt.Printf("结果: %.2f\n", result)
	}

	result2, err2 := divide(10, 0)
	if err2 != nil {
		fmt.Printf("错误: %v\n, %v\n", err2, result2)
	}
	fmt.Println()

	fmt.Println("--- 示例2: HTTP状态码处理 ---")
	statusCode := 404
	switch statusCode {
	case 200:
		fmt.Println("成功")
	case 201:
		fmt.Println("已创建")
	case 400:
		fmt.Println("请求错误")
	case 401, 403:
		fmt.Println("未授权")
	case 404:
		fmt.Println("未找到")
	case 500, 502, 503:
		fmt.Println("服务器错误")
	default:
		fmt.Printf("其他状态码: %d\n", statusCode)
	}
	fmt.Println()

	fmt.Println("--- 示例3: 简化的状态机 ---")
	state := "running"
	switch state {
	case "idle":
		fmt.Println("系统空闲")
	case "running":
		fmt.Println("系统运行中")
	case "stopped":
		fmt.Println("系统已停止")
	case "error":
		fmt.Println("系统错误")
	default:
		fmt.Println("未知状态")
	}
	fmt.Println()

	// ============ 最佳实践 ============
	fmt.Println("=== 最佳实践 ===")
	fmt.Println("1. 优先使用 switch 而不是长的 if-else 链")
	fmt.Println("2. 利用 if 的初始化语句减少变量作用域")
	fmt.Println("3. 避免过度使用 fallthrough (会降低可读性)")
	fmt.Println("4. 复杂条件使用无条件 switch 代替多个 if")
	fmt.Println("5. 用类型 switch 处理接口类型判断")
}

// 辅助函数：除法示例
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("除数不能为0")
	}
	return a / b, nil
}

// 辅助函数：模拟可能出错的操作
func doSomething() error {
	// 返回nil表示成功
	return nil
}
