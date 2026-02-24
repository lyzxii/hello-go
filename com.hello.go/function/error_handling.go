package main

import (
	"errors"
	"fmt"
)

func main() {
	fmt.Println("=== Go语言错误处理详解 ===\n")

	//Go 语言错误处理
	//Go 语言中没有异常，Go语言没有try-catch-throw机制，而是通过返回error类型来表示错误
	//error是一个内置的接口类型

	// Java 写法：
	//	double safeDivide(double a, double b) throws Exception {
	//	    if (b == 0) {")
	//	        throw new Exception(\"除数不能为0\");  // 抛出异常
	//	    }
	//	    return a / b;
	//	}
	// Go写法 (返回error)，基本用法：基本用法：(结果, 错误)
	//	func safeDivide(a, b float64) (float64, error) {
	//	    if b == 0 {
	//	        return 0, errors.New(\"除数不能为0\")  // 返回error
	//	    }
	//	    return a / b, nil  // nil表示无错误
	//	}

	//  调用时检查error
	//	result, err := safeDivide(10, 0)
	//	if err != nil {  // 检查是否有错误
	//	    fmt.Println(\"错误:\", err)
	//	} else {
	//	    fmt.Println(\"结果:\", result)
	//	}

	// 创建error的三种方式

	// 方式1: errors.New()
	err1 := errors.New("这是一个简单的错误")
	fmt.Printf("方式1 - errors.New(): %v\n", err1)
	// 方式2: fmt.Errorf() - 可以格式化
	username := "admin"
	err2 := fmt.Errorf("用户 %s 不存在", username)
	fmt.Printf("方式2 - fmt.Errorf(): %v\n", err2)
	// 方式3: 自定义error类型（后面会讲）
	fmt.Println("方式3 - 自定义error类型（实现Error()方法）")
	fmt.Println()

	// 场景1：成功的情况
	result1, err1 := safeDivide(10, 2)
	// 检查错误是否为nil
	if err1 != nil {
		// err1不是nil，说明有错误
		fmt.Printf("发生错误: %v\n", err1)
	} else {
		// err1是nil，说明没有错误，操作成功
		fmt.Printf("10 / 2 = %.2f (成功)\n", result1)
	}

	// 场景2：失败的情况
	result2, err2 := safeDivide(10, 0)
	if err2 != nil {
		// 这次会进入这里，因为除数为0
		fmt.Printf("发生错误: %v\n", err2)
	} else {
		fmt.Printf("10 / 0 = %.2f (成功)\n", result2)
	}
	fmt.Println()

	// 实际应用示例
	// 示例1: 用户登录
	fmt.Println("示例1: 用户登录")
	err := login("admin", "123456")
	if err != nil {
		fmt.Printf("登录失败: %v\n", err)
	} else {
		fmt.Println("登录成功")
	}

	err = login("admin", "wrong_password")
	if err != nil {
		fmt.Printf("登录失败: %v\n", err)
	}
	fmt.Println()

	// 示例2: 读取配置
	fmt.Println("示例2: 读取配置")
	config, err := getConfig("database")
	if err != nil {
		fmt.Printf("获取配置失败: %v\n", err)
	} else {
		fmt.Printf("配置内容: %s\n", config)
	}

	config2, err2 := getConfig("unknown")
	if err2 != nil {
		fmt.Printf("获取配置失败: %v\n", err2)
	}
	fmt.Printf("配置内容: %s\n", config2)

	// 示例3: 多步骤操作（链式错误检查）
	fmt.Println("示例3: 多步骤操作")
	processOrder(12345)
	fmt.Println()

	// ============ 7. 错误处理的常见模式 ============
	fmt.Println("--- 7. 错误处理的常见模式 ---")

	// 模式1: 立即处理并返回
	fmt.Println("模式1: 立即处理并返回")
	result, err := doSomething1()
	if err != nil {
		fmt.Printf("  错误: %v\n", err)
		// return err  // 在实际函数中会返回
	} else {
		fmt.Printf("  结果: %s\n", result)
	}
	fmt.Println()

	// 模式2: 忽略错误（不推荐，但有时确实不需要）
	fmt.Println("模式2: 忽略错误（用_）")
	result2, _ := doSomething1() // _ 忽略error
	fmt.Printf("  结果: %s (未检查错误)\n", result2)
	fmt.Println()

	// 模式3: 包装错误（添加上下文）
	fmt.Println("模式3: 包装错误（添加上下文）")
	err3 := doSomethingComplex()
	if err3 != nil {
		fmt.Printf("  错误: %v\n", err3)
	}
	fmt.Println()

	// ============ 8. nil的含义 ============
	fmt.Println("--- 8. nil的重要性 ---")
	fmt.Println("在Go中，nil表示\"零值\"或\"空\"")
	fmt.Println()
	fmt.Println("error类型的nil表示: 没有错误，操作成功")
	fmt.Println("error类型非nil表示: 有错误发生")
	fmt.Println()
	fmt.Println("这是Go的惯用法:")
	fmt.Println("  if err != nil {")
	fmt.Println("      // 处理错误")
	fmt.Println("  }")
	fmt.Println()

	// ============ 9. 为什么Go这样设计 ============
	fmt.Println("--- 9. 为什么Go不用try-catch ---")
	fmt.Println()
	fmt.Println("优点:")
	fmt.Println("1. 错误处理是显式的，强制你思考错误情况")
	fmt.Println("2. 代码逻辑更清晰，一眼就能看出哪里可能出错")
	fmt.Println("3. 没有隐藏的控制流（异常会跳转）")
	fmt.Println("4. 性能更好（不需要栈展开）")
	fmt.Println()
	fmt.Println("缺点:")
	fmt.Println("1. 需要写很多 if err != nil 的代码")
	fmt.Println("2. 多步操作需要多次检查")
	fmt.Println("3. 初学者可能觉得繁琐")
	fmt.Println()

	// ============ 10. 快速理解 ============
	fmt.Println("=== 快速理解要点 ===")
	fmt.Println()
	fmt.Println("1. Go函数如果可能失败，返回 (结果, error)")
	fmt.Println("2. 成功时: 返回 (真实结果, nil)")
	fmt.Println("3. 失败时: 返回 (零值/占位值, 错误对象)")
	fmt.Println("4. 调用者必须检查: if err != nil")
	fmt.Println("5. nil就是\"无错误\"的意思")
	fmt.Println()
}

// ============ 函数示例 ============

// 核心示例：除法函数
func safeDivide(a, b float64) (float64, error) {
	if b == 0 {
		// 返回两个值：
		// 第一个值: 0（占位，因为除法失败了）
		// 第二个值: error对象，包含错误描述
		return 0, errors.New("除数不能为0")
	}
	// 返回两个值：
	// 第一个值: a/b（真实的计算结果）
	// 第二个值: nil（表示没有错误）
	return a / b, nil
}

// 示例1: 用户登录
func login(username, password string) error {
	// 假设正确的密码是123456
	if password != "123456" {
		// 只返回error，不需要其他返回值
		return errors.New("密码错误")
	}
	// 返回nil表示登录成功，没有错误
	return nil
}

// 示例2: 获取配置
func getConfig(key string) (string, error) {
	configs := map[string]string{
		"database": "mysql://localhost:3306",
		"redis":    "redis://localhost:6379",
	}

	value, exists := configs[key]
	if !exists {
		// 配置不存在，返回错误
		return "", fmt.Errorf("配置 '%s' 不存在", key)
	}
	// 配置存在，返回配置值和nil
	return value, nil
}

// 示例3: 多步骤操作
func processOrder(orderID int) error {
	fmt.Printf("  处理订单 %d\n", orderID)

	// 步骤1: 验证订单
	err := validateOrder(orderID)
	if err != nil {
		fmt.Printf("  验证失败: %v\n", err)
		return err // 立即返回错误
	}
	fmt.Println("  订单验证通过")

	// 步骤2: 检查库存
	err = checkStock(orderID)
	if err != nil {
		fmt.Printf("  库存检查失败: %v\n", err)
		return err
	}
	fmt.Println("  库存充足")

	// 步骤3: 创建支付
	err = createPayment(orderID)
	if err != nil {
		fmt.Printf("  支付创建失败: %v\n", err)
		return err
	}
	fmt.Println("  支付创建成功")

	// 所有步骤都成功
	return nil
}

func validateOrder(orderID int) error {
	// 模拟验证逻辑
	return nil
}

func checkStock(orderID int) error {
	// 模拟库存检查
	return nil
}

func createPayment(orderID int) error {
	// 模拟支付创建
	return nil
}

// 错误处理模式示例
func doSomething1() (string, error) {
	// 模拟操作
	success := true
	if success {
		return "操作成功", nil
	}
	return "", errors.New("操作失败")
}

func doSomethingComplex() error {
	// 模拟底层错误
	err := errors.New("数据库连接失败")
	if err != nil {
		// 包装错误，添加上下文信息
		return fmt.Errorf("执行复杂操作时出错: %w", err)
	}
	return nil
}
