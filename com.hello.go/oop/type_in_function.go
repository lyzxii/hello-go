package main

import "fmt"

func main() {
	fmt.Println("=== 在函数内定义type（特殊情况） ===\n")

	// ============ 我的错误更正 ============
	fmt.Println("--- 我之前说错了！ ---")
	fmt.Println()
	fmt.Println("我之前说：type不能在函数里定义")
	fmt.Println("这是错误的！")
	fmt.Println()
	fmt.Println("✅ 实际上：Go可以在函数内定义type")
	fmt.Println("但有重要的限制！")
	fmt.Println()

	// ============ 1. 可以在函数内定义type ============
	fmt.Println("--- 1. 可以在函数内定义type ---")
	
	// ✅ 这是合法的！
	type Person struct {
		Name string
		Age  int
	}
	
	p := Person{Name: "张三", Age: 25}
	fmt.Printf("函数内定义的Person: %+v\n", p)
	fmt.Println()

	// ============ 2. 但有重要限制 ============
	fmt.Println("--- 2. 函数内定义type的限制 ---")
	fmt.Println()
	fmt.Println("限制1: 只能在当前函数内使用")
	fmt.Println("  - 不能在其他函数中使用")
	fmt.Println("  - 作用域仅限于该函数")
	fmt.Println()
	fmt.Println("限制2: 不能给它添加方法")
	fmt.Println("  - 方法必须在包级别定义")
	fmt.Println("  - 函数内的type无法绑定方法")
	fmt.Println()
	fmt.Println("限制3: 不能导出")
	fmt.Println("  - 即使首字母大写也不能导出")
	fmt.Println("  - 其他包无法访问")
	fmt.Println()

	// ============ 3. 演示限制 ============
	fmt.Println("--- 3. 演示限制 ---")
	
	type Student struct {
		Name string
		ID   string
	}
	
	s := Student{Name: "李四", ID: "S001"}
	fmt.Printf("Student: %+v\n", s)
	
	// ❌ 不能给函数内的type添加方法
	// func (s Student) SayHello() { }  // 编译错误！
	fmt.Println("❌ 不能给Student添加方法（因为它在函数内）")
	fmt.Println()

	// ============ 4. 包级别 vs 函数级别对比 ============
	fmt.Println("--- 4. 包级别 vs 函数级别 ---")
	
	// 使用包级别的Account（可以有方法）
	acc := NewAccount("张三", 1000)
	acc.Deposit(500)  // ✅ 可以调用方法
	fmt.Printf("Account余额: %.2f\n", acc.GetBalance())
	
	// 函数内的type没有方法
	type LocalAccount struct {
		Owner   string
		Balance float64
	}
	
	local := LocalAccount{Owner: "李四", Balance: 2000}
	fmt.Printf("LocalAccount: %+v\n", local)
	fmt.Println("❌ LocalAccount不能有方法")
	fmt.Println()

	// ============ 5. 实际建议 ============
	fmt.Println("--- 5. 实际建议 ---")
	fmt.Println()
	fmt.Println("虽然可以在函数内定义type，但:")
	fmt.Println()
	fmt.Println("❌ 不推荐：在函数内定义type")
	fmt.Println("原因:")
	fmt.Println("  1. 不能添加方法")
	fmt.Println("  2. 作用域太小")
	fmt.Println("  3. 不符合Go的惯用法")
	fmt.Println("  4. 代码难以维护")
	fmt.Println()
	fmt.Println("✅ 推荐：在包级别定义type")
	fmt.Println("好处:")
	fmt.Println("  1. 可以添加方法")
	fmt.Println("  2. 可以在多个函数中使用")
	fmt.Println("  3. 可以导出给其他包")
	fmt.Println("  4. 符合Go的最佳实践")
	fmt.Println()

	// ============ 6. 正确的代码组织 ============
	fmt.Println("--- 6. 正确的代码组织 ---")
	fmt.Println()
	printCorrectWay()
	fmt.Println()

	// ============ 7. 什么时候可以在函数内定义type？ ============
	fmt.Println("--- 7. 什么时候可以在函数内定义type？ ---")
	fmt.Println()
	fmt.Println("极少数情况:")
	fmt.Println("1. 临时的、一次性使用的数据结构")
	fmt.Println("2. 不需要方法的简单结构")
	fmt.Println("3. 演示代码或测试代码")
	fmt.Println()
	fmt.Println("99%的情况:")
	fmt.Println("应该在包级别定义type！")
	fmt.Println()

	// ============ 8. object_oriented.go的问题 ============
	fmt.Println("--- 8. object_oriented.go的问题 ---")
	fmt.Println()
	fmt.Println("那个文件中，Person在main里定义")
	fmt.Println("但后面又在包级别重新定义了Person")
	fmt.Println("这实际上是两个不同的Person类型！")
	fmt.Println()
	fmt.Println("main里的Person:")
	fmt.Println("  - 只能在main函数内使用")
	fmt.Println("  - 没有方法")
	fmt.Println()
	fmt.Println("包级别的Person:")
	fmt.Println("  - 可以在任何地方使用")
	fmt.Println("  - 有SayHello、SetAge等方法")
	fmt.Println()
	fmt.Println("这种写法容易混淆，不推荐！")
}

// ============================================
// 包级别的类型定义（推荐方式）
// ============================================

type Account struct {
	Owner   string
	Balance float64
}

func NewAccount(owner string, balance float64) *Account {
	return &Account{Owner: owner, Balance: balance}
}

// ✅ 可以给包级别的type添加方法
func (a *Account) Deposit(amount float64) {
	a.Balance += amount
}

func (a *Account) GetBalance() float64 {
	return a.Balance
}

// ============================================
// 辅助函数
// ============================================

func printCorrectWay() {
	fmt.Println("标准的Go文件结构:")
	fmt.Println()
	fmt.Println("┌────────────────────────────────────┐")
	fmt.Println("│ package main                       │")
	fmt.Println("│                                    │")
	fmt.Println("│ import \"fmt\"                       │")
	fmt.Println("│                                    │")
	fmt.Println("│ // ✅ 在包级别定义type             │")
	fmt.Println("│ type Person struct {               │")
	fmt.Println("│     Name string                    │")
	fmt.Println("│     Age  int                       │")
	fmt.Println("│ }                                  │")
	fmt.Println("│                                    │")
	fmt.Println("│ // ✅ 在包级别定义方法             │")
	fmt.Println("│ func (p *Person) SayHello() {      │")
	fmt.Println("│     fmt.Println(p.Name)            │")
	fmt.Println("│ }                                  │")
	fmt.Println("│                                    │")
	fmt.Println("│ func main() {                      │")
	fmt.Println("│     // ✅ 在函数内使用type         │")
	fmt.Println("│     p := Person{Name: \"张三\"}      │")
	fmt.Println("│     p.SayHello()                   │")
	fmt.Println("│ }                                  │")
	fmt.Println("└────────────────────────────────────┘")
	fmt.Println()
	fmt.Println("❌ 不好的方式:")
	fmt.Println()
	fmt.Println("┌────────────────────────────────────┐")
	fmt.Println("│ func main() {                      │")
	fmt.Println("│     // ❌ 在函数内定义type         │")
	fmt.Println("│     type Person struct {           │")
	fmt.Println("│         Name string                │")
	fmt.Println("│     }                              │")
	fmt.Println("│                                    │")
	fmt.Println("│     p := Person{Name: \"张三\"}      │")
	fmt.Println("│     // ❌ 不能调用方法             │")
	fmt.Println("│ }                                  │")
	fmt.Println("└────────────────────────────────────┘")
}

// ============================================
// 演示：在另一个函数中无法使用main里的type
// ============================================

func otherFunction() {
	// ❌ 这里访问不到main函数里定义的Person
	// p := Person{Name: "王五"}  // 编译错误！
	
	// ✅ 只能访问包级别的Account
	acc := Account{Owner: "王五", Balance: 1000}
	fmt.Printf("Other function: %+v\n", acc)
}
