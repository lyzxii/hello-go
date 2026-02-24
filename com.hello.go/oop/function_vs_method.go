package main

import "fmt"

func main() {
	fmt.Println("=== 函数 vs 方法 ===\n")

	// ============ 1. 普通函数 ============
	fmt.Println("--- 1. 普通函数 ---")
	fmt.Println("语法: func 函数名(参数) 返回值 {}")
	fmt.Println()
	
	// 调用普通函数
	result1 := add(10, 20)
	fmt.Printf("add(10, 20) = %d\n", result1)
	
	result2 := multiply(5, 6)
	fmt.Printf("multiply(5, 6) = %d\n", result2)
	
	greeting := greet("张三")
	fmt.Printf("greet(\"张三\") = %s\n", greeting)
	fmt.Println()

	// ============ 2. 方法（绑定到类型） ============
	fmt.Println("--- 2. 方法（绑定到类型） ---")
	fmt.Println("语法: func (接收者) 方法名(参数) 返回值 {}")
	fmt.Println("         ↑")
	fmt.Println("      这是接收者（receiver）")
	fmt.Println()
	
	// 创建实例
	calc := Calculator{Value: 10}
	
	// 调用方法（通过实例）
	calc.Add(5)
	fmt.Printf("calc.Add(5) => Value = %d\n", calc.Value)
	
	calc.Multiply(3)
	fmt.Printf("calc.Multiply(3) => Value = %d\n", calc.Value)
	
	result3 := calc.GetValue()
	fmt.Printf("calc.GetValue() = %d\n", result3)
	fmt.Println()

	// ============ 3. 详细对比 ============
	fmt.Println("--- 3. 语法详细对比 ---")
	fmt.Println()
	
	fmt.Println("普通函数语法:")
	fmt.Println("┌────────────────────────────────────────┐")
	fmt.Println("│ func NewLibrary(name string) *Library │")
	fmt.Println("│      ↑          ↑            ↑         │")
	fmt.Println("│    函数名     参数列表     返回值      │")
	fmt.Println("└────────────────────────────────────────┘")
	fmt.Println()
	
	fmt.Println("方法语法:")
	fmt.Println("┌────────────────────────────────────────────────┐")
	fmt.Println("│ func (l *Library) AddBook(book *Book)         │")
	fmt.Println("│      ↑            ↑       ↑                    │")
	fmt.Println("│   接收者        方法名   参数                  │")
	fmt.Println("│ (receiver)                                     │")
	fmt.Println("└────────────────────────────────────────────────┘")
	fmt.Println()

	// ============ 4. 完整示例对比 ============
	fmt.Println("--- 4. 完整示例对比 ---")
	fmt.Println()
	
	// 普通函数
	fmt.Println("普通函数示例:")
	fmt.Println("func NewLibrary(name string) *Library {")
	fmt.Println("    return &Library{Name: name}")
	fmt.Println("}")
	fmt.Println("调用方式: lib := NewLibrary(\"图书馆\")")
	fmt.Println()
	
	// 方法
	fmt.Println("方法示例:")
	fmt.Println("func (l *Library) AddBook(book *Book) {")
	fmt.Println("    l.Books = append(l.Books, book)")
	fmt.Println("}")
	fmt.Println("调用方式: lib.AddBook(book)")
	fmt.Println("         ↑")
	fmt.Println("      必须通过实例调用")
	fmt.Println()

	// ============ 5. 实际演示 ============
	fmt.Println("--- 5. 实际演示 ---")
	
	// 使用普通函数创建Library
	library := NewLibrary("市图书馆")
	fmt.Printf("创建图书馆: %s\n", library.Name)
	
	// 使用方法添加图书
	book1 := &Book{Title: "Go语言编程", Author: "张三"}
	library.AddBook(book1)
	fmt.Printf("添加图书: %s\n", book1.Title)
	
	book2 := &Book{Title: "Java核心技术", Author: "李四"}
	library.AddBook(book2)
	fmt.Printf("添加图书: %s\n", book2.Title)
	
	// 调用方法
	count := library.GetBookCount()
	fmt.Printf("图书数量: %d\n", count)
	fmt.Println()

	// ============ 6. 为什么要区分？ ============
	fmt.Println("--- 6. 为什么要区分函数和方法？ ---")
	fmt.Println()
	fmt.Println("普通函数:")
	fmt.Println("  - 独立的，不属于任何类型")
	fmt.Println("  - 类似Java的静态方法")
	fmt.Println("  - 用于创建对象、工具函数等")
	fmt.Println("  - 调用: FunctionName(args)")
	fmt.Println()
	fmt.Println("方法:")
	fmt.Println("  - 绑定到特定类型")
	fmt.Println("  - 类似Java的实例方法")
	fmt.Println("  - 可以访问和修改接收者")
	fmt.Println("  - 调用: instance.MethodName(args)")
	fmt.Println()

	// ============ 7. 接收者详解 ============
	fmt.Println("--- 7. 接收者（Receiver）详解 ---")
	fmt.Println()
	
	person := Person{Name: "张三", Age: 25}
	
	// 值接收者
	person.PrintInfo()
	fmt.Printf("调用值接收者方法后: Age = %d\n", person.Age)
	
	// 指针接收者
	person.GrowOlder()
	fmt.Printf("调用指针接收者方法后: Age = %d\n", person.Age)
	fmt.Println()

	// ============ 8. Java对比 ============
	fmt.Println("--- 8. 与Java对比 ---")
	fmt.Println()
	fmt.Println("Go:")
	fmt.Println("// 普通函数（类似静态方法）")
	fmt.Println("func NewPerson(name string) *Person {")
	fmt.Println("    return &Person{Name: name}")
	fmt.Println("}")
	fmt.Println()
	fmt.Println("// 方法（类似实例方法）")
	fmt.Println("func (p *Person) SayHello() {")
	fmt.Println("    fmt.Println(\"Hello\", p.Name)")
	fmt.Println("}")
	fmt.Println()
	fmt.Println("Java:")
	fmt.Println("class Person {")
	fmt.Println("    // 静态方法")
	fmt.Println("    public static Person newPerson(String name) {")
	fmt.Println("        return new Person(name);")
	fmt.Println("    }")
	fmt.Println("    ")
	fmt.Println("    // 实例方法")
	fmt.Println("    public void sayHello() {")
	fmt.Println("        System.out.println(\"Hello \" + this.name);")
	fmt.Println("    }")
	fmt.Println("}")
	fmt.Println()

	// ============ 9. 常见模式 ============
	fmt.Println("--- 9. 常见模式 ---")
	fmt.Println()
	fmt.Println("模式1: 构造函数（普通函数）")
	fmt.Println("  func NewXxx() *Xxx")
	fmt.Println("  用于创建和初始化对象")
	fmt.Println()
	fmt.Println("模式2: 实例方法（方法）")
	fmt.Println("  func (x *Xxx) DoSomething()")
	fmt.Println("  用于操作对象")
	fmt.Println()
	fmt.Println("模式3: 工具函数（普通函数）")
	fmt.Println("  func HelperFunction()")
	fmt.Println("  与类型无关的通用功能")
	fmt.Println()

	// ============ 10. 完整图解 ============
	fmt.Println("=== 完整图解 ===")
	fmt.Println()
	fmt.Println("普通函数调用:")
	fmt.Println("  NewLibrary(\"名字\")")
	fmt.Println("  ↓")
	fmt.Println("  直接调用")
	fmt.Println()
	fmt.Println("方法调用:")
	fmt.Println("  library.AddBook(book)")
	fmt.Println("     ↑        ↑")
	fmt.Println("   实例    方法名")
	fmt.Println("  ↓")
	fmt.Println("  通过实例调用")
	fmt.Println("  (l *Library) 是接收者")
	fmt.Println()

	// ============ 总结 ============
	fmt.Println("=== 总结 ===")
	fmt.Println()
	fmt.Println("关键区别:")
	fmt.Println("1. 函数: func 函数名(参数) 返回值")
	fmt.Println("2. 方法: func (接收者) 方法名(参数) 返回值")
	fmt.Println()
	fmt.Println("接收者就像Java的this，但是显式写出来:")
	fmt.Println("  Java: this.method()")
	fmt.Println("  Go:   (this Type) method()")
	fmt.Println()
}

// ============ 普通函数示例 ============

// 普通函数：加法
func add(a, b int) int {
	return a + b
}

// 普通函数：乘法
func multiply(a, b int) int {
	return a * b
}

// 普通函数：问候
func greet(name string) string {
	return "Hello, " + name
}

// 普通函数：创建Library（构造函数）
func NewLibrary(name string) *Library {
	return &Library{
		Name:  name,
		Books: make([]*Book, 0),
	}
}

// ============ 方法示例 ============

// Calculator 计算器类型
type Calculator struct {
	Value int
}

// 方法：加法（绑定到Calculator类型）
//      ↓ 接收者
func (c *Calculator) Add(n int) {
	c.Value += n
}

// 方法：乘法
func (c *Calculator) Multiply(n int) {
	c.Value *= n
}

// 方法：获取值
func (c *Calculator) GetValue() int {
	return c.Value
}

// Library 图书馆类型
type Library struct {
	Name  string
	Books []*Book
}

// 方法：添加图书（绑定到Library类型）
//      ↓ 接收者（l代表Library实例）
func (l *Library) AddBook(book *Book) {
	l.Books = append(l.Books, book)
}

// 方法：获取图书数量
func (l *Library) GetBookCount() int {
	return len(l.Books)
}

// 方法：查找图书
func (l *Library) FindBook(title string) *Book {
	for _, book := range l.Books {
		if book.Title == title {
			return book
		}
	}
	return nil
}

// Book 图书类型
type Book struct {
	Title  string
	Author string
}

// Person 人类型
type Person struct {
	Name string
	Age  int
}

// 值接收者方法（不修改原对象）
func (p Person) PrintInfo() {
	fmt.Printf("姓名: %s, 年龄: %d\n", p.Name, p.Age)
}

// 指针接收者方法（可以修改原对象）
func (p *Person) GrowOlder() {
	p.Age++
}
