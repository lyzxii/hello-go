package main

import (
	"fmt"
	"math"
)

func main() {

	//接口定义了一组方法签名，是行为的抽象。接口是一组方法签名的集合

	// 定义接口
	// type Animal interface {
	//     Speak() string  // 方法签名
	//     Move()          // 方法签名
	// }

	//隐式实现
	// Go vs Java:")
	// ┌────────────────────────────────────────┐
	// │ Java（显式实现）                         │
	// ├────────────────────────────────────────┤
	// │ class Dog implements Animal {          │
	// │     public void speak() { }            │
	// │ }                                      │
	// └────────────────────────────────────────┘
	//
	// ┌────────────────────────────────────────┐
	// │ Go（隐式实现）                           │
	// ├────────────────────────────────────────┤
	// │ type Dog struct { }                    │
	// │ func (d Dog) Speak() string { }        │
	// │ // 只要实现了方法，就自动实现了接口！        │
	// └────────────────────────────────────────┘

	// 创建不同的动物
	dog := Dog{Name: "旺财"}
	cat := Cat{Name: "咪咪"}
	bird := Bird{Name: "小鸟"}

	// 多态：用接口类型引用
	var animal Animal

	animal = dog
	fmt.Printf("%s说: %s\n", dog.Name, animal.Speak())
	animal.Move()

	animal = cat
	fmt.Printf("%s说: %s\n", cat.Name, animal.Speak())
	animal.Move()

	animal = bird
	fmt.Printf("%s说: %s\n", bird.Name, animal.Speak())
	animal.Move()
	fmt.Println()

	// 接口切片（多态）
	fmt.Println("--- 5. 接口切片（多态演示） ---")

	animals := []Animal{
		Dog{Name: "小黑"},
		Cat{Name: "小白"},
		Bird{Name: "小花"},
		Dog{Name: "大黄"},
	}

	fmt.Println("让所有动物叫:")
	for _, a := range animals {
		fmt.Printf("  %s\n", a.Speak())
	}
	fmt.Println()

	// 接口可以作为参数

	makeAnimalSpeak(Dog{Name: "小狗"})
	makeAnimalSpeak(Cat{Name: "小猫"})
	makeAnimalSpeak(Bird{Name: "小鸟"})
	fmt.Println()

	// 空接口，定义：interface{}
	// 空接口可以接受任意类型
	// 空接口定义
	// func printAnything(v interface{}) {
	//  fmt.Println(v)
	// }

	// 可以传任意类型
	printAnything("hello")
	printAnything(123)
	printAnything(true)
	printAnything([]int{1, 2, 3})

	// 类型断言
	var i interface{} = "hello world"

	// 方式1: 直接断言（可能panic）
	str := i.(string)
	fmt.Printf("直接断言: %s\n", str)

	// 方式2: 安全断言（推荐）
	if str, ok := i.(string); ok {
		fmt.Printf("安全断言成功: %s\n", str)
	} else {
		fmt.Println("不是字符串")
	}

	// 方式3: 类型switch
	fmt.Println("\n类型switch演示:")
	checkType("hello")
	checkType(42)
	checkType(3.14)
	checkType(true)
	checkType(Dog{Name: "旺财"})
	fmt.Println()

	// 接口嵌套
	//在 Go 语言中，接口嵌套 是一个非常重要的组合特性。它允许你将多个小的接口组合成一个更大的接口，从而提高代码的复用性、模块化和灵活性。
	//虽然 Go 语言不支持传统的继承，但它通过组合的方式实现了类似的功能。接口嵌套正是这种组合思想在接口层面的体现。

	//接口嵌套就是在一个新的接口中，直接包含（嵌入）其他已有的接口类型。新接口会自动拥有被嵌入接口的所有方法集合。
	var rw ReadWriter = File{Name: "test.txt"}
	rw.Read()
	rw.Write()
	fmt.Println()

	type Reader interface {
		Read(p []byte) (n int, err error)
	}

	type Writer interface {
		Write(p []byte) (n int, err error)
	}

	// Closer 接口嵌套了 Reader 和 Writer
	type ReadWriter interface {
		Reader // 嵌套 Reader 接口
		Writer // 嵌套 Writer 接口
	}

	// ============ 10. 实际应用：图形接口 ============
	fmt.Println("--- 10. 实际应用：图形接口 ---")

	shapes := []Shape{
		Rectangle{Width: 10, Height: 5},
		Circle{Radius: 7},
		Triangle{Base: 6, Height: 8},
	}

	fmt.Println("计算所有图形的面积:")
	totalArea := 0.0
	for _, shape := range shapes {
		area := shape.Area()
		fmt.Printf("  %s: 面积 = %.2f\n", shape.Name(), area)
		totalArea += area
	}
	fmt.Printf("总面积: %.2f\n", totalArea)
	fmt.Println()

	//什么是组合
	// Go没有继承机制，Go的设计哲学: 组合优于继承
	// 更灵活（可以组合多个类型），避免继承层次过深、降低耦合度、更容易理解和维护
	// 在 Go 语言中，组合（Composition） 是代码复用的核心机制。Go 没有继承，而是通过组合来实现代码复用和类型扩展。
	// 这是一种"has-a"（有一个）的关系，而不是"is-a"（是一个）的关系。

	// 创建老师
	teacher := Teacher{
		Person: Person{
			Name: "李老师",
			Age:  35,
		},
		Subject: "数学",
	}

	// 可以直接访问嵌入类型的字段
	fmt.Printf("姓名: %s\n", teacher.Name)    // Person的字段
	fmt.Printf("年龄: %d\n", teacher.Age)     // Person的字段
	fmt.Printf("科目: %s\n", teacher.Subject) // Teacher自己的字段

	// 可以调用嵌入类型的方法
	teacher.Introduce() // Person的方法
	teacher.Teach()     // Teacher自己的方法
	fmt.Println()

	// 多重组合
	robot := Robot{
		Device:  Device{ID: "D001", Name: "机器人"},
		AI:      AI{Model: "GPT-4", Version: "1.0"},
		Battery: Battery{Capacity: 5000, Level: 80},
	}

	fmt.Println("机器人信息:")
	robot.ShowDeviceInfo()
	robot.Think()
	robot.CheckBattery()
	fmt.Println()

	// 方法覆盖
	student := Student{
		Person: Person{Name: "张三", Age: 20},
		Grade:  "大二",
	}

	// Student重写了Introduce方法
	student.Introduce()

	// 也可以调用被嵌入类型的方法
	student.Person.Introduce()
	fmt.Println()

	// ============ 6. 实际应用：员工系统 ============
	fmt.Println("--- 6. 实际应用：员工系统 ---")

	manager := Manager{
		Employee: Employee{
			ID:     "E001",
			Name:   "王经理",
			Salary: 15000,
		},
		Department: "技术部",
		TeamSize:   10,
	}

	developer := Developer{
		Employee: Employee{
			ID:     "E002",
			Name:   "李工程师",
			Salary: 12000,
		},
		Language: "Go",
		Projects: 5,
	}

	fmt.Println("经理信息:")
	manager.ShowInfo()
	manager.Manage()
	fmt.Println()

	fmt.Println("开发者信息:")
	developer.ShowInfo()
	developer.Code()
	fmt.Println()

	// ============ 7. 接口 + 组合 ============
	fmt.Println("--- 7. 接口 + 组合（强大组合） ---")

	// Worker接口
	workers := []Worker{
		Manager{
			Employee:   Employee{ID: "M001", Name: "张经理"},
			Department: "销售部",
		},
		Developer{
			Employee: Employee{ID: "D001", Name: "李开发"},
			Language: "Go",
		},
	}

	fmt.Println("让所有员工工作:")
	for _, w := range workers {
		w.Work()
	}
	fmt.Println()

	// ============ 8. 组合的最佳实践 ============
	fmt.Println("--- 8. 组合的最佳实践 ---")
	fmt.Println()
	fmt.Println("1. 优先使用组合而不是继承")
	fmt.Println("2. 嵌入的类型应该是实现细节，不是接口")
	fmt.Println("3. 如果需要多态，使用接口")
	fmt.Println("4. 避免过深的嵌套")
	fmt.Println("5. 明确是否需要导出嵌入的字段")
	fmt.Println()

	// ============ 总结 ============
	fmt.Println("=== 总结 ===")
	fmt.Println()
	fmt.Println("接口:")
	fmt.Println("  - 定义行为规范")
	fmt.Println("  - 隐式实现（鸭子类型）")
	fmt.Println("  - 实现多态")
	fmt.Println("  - 接口越小越好")
	fmt.Println()
	fmt.Println("组合:")
	fmt.Println("  - 替代继承")
	fmt.Println("  - 通过嵌入实现")
	fmt.Println("  - 更灵活，更解耦")
	fmt.Println("  - 可以组合多个类型")
	fmt.Println()
	fmt.Println("接口 + 组合 = Go的面向对象")
}

// ============================================
// 第一部分：接口示例
// ============================================

// Animal 接口：定义动物的行为
type Animal interface {
	Speak() string
	Move()
}

// Dog 实现Animal接口
type Dog struct {
	Name string
}

func (d Dog) Speak() string {
	return "汪汪汪"
}

func (d Dog) Move() {
	fmt.Printf("  %s在奔跑\n", d.Name)
}

// Cat 实现Animal接口
type Cat struct {
	Name string
}

func (c Cat) Speak() string {
	return "喵喵喵"
}

func (c Cat) Move() {
	fmt.Printf("  %s在跳跃\n", c.Name)
}

// Bird 实现Animal接口
type Bird struct {
	Name string
}

func (b Bird) Speak() string {
	return "叽叽喳喳"
}

func (b Bird) Move() {
	fmt.Printf("  %s在飞翔\n", b.Name)
}

// 接口作为参数
func makeAnimalSpeak(animal Animal) {
	fmt.Printf("  动物叫声: %s\n", animal.Speak())
}

// 空接口
func printAnything(v interface{}) {
	fmt.Printf("  值: %v, 类型: %T\n", v, v)
}

// 类型断言
func checkType(v interface{}) {
	switch val := v.(type) {
	case string:
		fmt.Printf("  字符串: %s\n", val)
	case int:
		fmt.Printf("  整数: %d\n", val)
	case float64:
		fmt.Printf("  浮点数: %.2f\n", val)
	case bool:
		fmt.Printf("  布尔: %t\n", val)
	case Dog:
		fmt.Printf("  狗: %s\n", val.Name)
	default:
		fmt.Printf("  未知类型: %T\n", val)
	}
}

// 接口嵌套
type Reader interface {
	Read()
}

type Writer interface {
	Write()
}

// ReadWriter 嵌入两个接口
type ReadWriter interface {
	Reader
	Writer
}

type File struct {
	Name string
}

func (f File) Read() {
	fmt.Printf("  读取文件: %s\n", f.Name)
}

func (f File) Write() {
	fmt.Printf("  写入文件: %s\n", f.Name)
}

// 图形接口示例
type Shape interface {
	Area() float64
	Name() string
}

type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Name() string {
	return "矩形"
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Name() string {
	return "圆形"
}

type Triangle struct {
	Base   float64
	Height float64
}

func (t Triangle) Area() float64 {
	return 0.5 * t.Base * t.Height
}

func (t Triangle) Name() string {
	return "三角形"
}

// ============================================
// 第二部分：组合示例
// ============================================

// Person 基础类型
type Person struct {
	Name string
	Age  int
}

func (p Person) Introduce() {
	fmt.Printf("  我是%s，今年%d岁\n", p.Name, p.Age)
}

// Teacher 组合Person
type Teacher struct {
	Person  // 嵌入Person
	Subject string
}

func (t Teacher) Teach() {
	fmt.Printf("  %s正在教%s\n", t.Name, t.Subject)
}

// Student 组合Person并重写方法
type Student struct {
	Person
	Grade string
}

// 重写Introduce方法
func (s Student) Introduce() {
	fmt.Printf("  我是%s，%d岁，%s学生\n", s.Name, s.Age, s.Grade)
}

// 多重组合示例
type Device struct {
	ID   string
	Name string
}

func (d Device) ShowDeviceInfo() {
	fmt.Printf("  设备: ID=%s, 名称=%s\n", d.ID, d.Name)
}

type AI struct {
	Model   string
	Version string
}

func (a AI) Think() {
	fmt.Printf("  AI思考中... (模型: %s %s)\n", a.Model, a.Version)
}

type Battery struct {
	Capacity int
	Level    int
}

func (b Battery) CheckBattery() {
	fmt.Printf("  电池: %d/%d (%d%%)\n", b.Level, b.Capacity, b.Level*100/b.Capacity)
}

type Robot struct {
	Device
	AI
	Battery
}

// 员工系统示例
type Employee struct {
	ID     string
	Name   string
	Salary float64
}

func (e Employee) ShowInfo() {
	fmt.Printf("  员工: %s (%s), 工资: %.2f\n", e.Name, e.ID, e.Salary)
}

type Manager struct {
	Employee
	Department string
	TeamSize   int
}

func (m Manager) Manage() {
	fmt.Printf("  %s管理%s，团队人数: %d\n", m.Name, m.Department, m.TeamSize)
}

type Developer struct {
	Employee
	Language string
	Projects int
}

func (d Developer) Code() {
	fmt.Printf("  %s用%s开发，参与%d个项目\n", d.Name, d.Language, d.Projects)
}

// Worker 接口
type Worker interface {
	Work()
}

func (m Manager) Work() {
	fmt.Printf("  %s正在管理团队\n", m.Name)
}

func (d Developer) Work() {
	fmt.Printf("  %s正在写代码\n", d.Name)
}

// ============================================
// 辅助函数
// ============================================

func printCompositionVsInheritance() {
	fmt.Println("Java继承:")
	fmt.Println("┌────────────────────────────────┐")
	fmt.Println("│ class Person {                 │")
	fmt.Println("│     String name;               │")
	fmt.Println("│     int age;                   │")
	fmt.Println("│ }                              │")
	fmt.Println("│                                │")
	fmt.Println("│ class Teacher extends Person { │")
	fmt.Println("│     String subject;            │")
	fmt.Println("│ }                              │")
	fmt.Println("└────────────────────────────────┘")
	fmt.Println()
	fmt.Println("Go组合:")
	fmt.Println("┌────────────────────────────────┐")
	fmt.Println("│ type Person struct {           │")
	fmt.Println("│     Name string                │")
	fmt.Println("│     Age  int                   │")
	fmt.Println("│ }                              │")
	fmt.Println("│                                │")
	fmt.Println("│ type Teacher struct {          │")
	fmt.Println("│     Person   // 嵌入           │")
	fmt.Println("│     Subject string             │")
	fmt.Println("│ }                              │")
	fmt.Println("└────────────────────────────────┘")
}
