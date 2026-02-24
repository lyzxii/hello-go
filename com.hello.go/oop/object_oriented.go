package main

import "fmt"

func main() {

	//Go语言也是面向对象编程
	//Go 支持面向对象编程OOP，但是并不是纯粹的面向对象语言，所以说支持面向对象编程比较准确
	//Go 中没有类class，Go语言的结构体struct和其他编程语言的类class有相同地位，可以理解Go语言是基于struct来实现OOP
	//Go 面向对象编程比较简单，没有传统OOP的方法重载、构造函数，this指针
	//Go 仍然有面向对象编程中的继承、封装、多态特性，没有extends关键字，继承是通过匿名字段实现

	// ============ 1. 结构体（Struct）- 替代类 ============

	// 定义结构体
	type Person struct {
		Name string
		Age  int
	}

	// 创建结构体实例
	p1 := Person{Name: "张三", Age: 25}
	fmt.Printf("p1: %+v\n", p1)

	// 零值初始化
	var p2 Person
	fmt.Printf("p2: %+v\n", p2)

	// 部分初始化
	p3 := Person{Name: "李四"}
	fmt.Printf("p3: %+v\n", p3)

	p15 := Person{"李六", 13}
	fmt.Printf("p5: %+v\n", p15)

	//p是指针，p其实是指向的就是地址，应该给这个地址指向的对象的字段赋值
	var p *Person = new(Person)

	//*p的就是解应用，根据地址取值
	(*p).Name = "张修"
	(*p).Age = 18
	p.Age = 19 //go编译器底层对p.Age转化成(*p).Age

	// 指针类型
	p4 := &Person{Name: "王五", Age: 30}
	fmt.Printf("p4: %+v\n", p4)
	fmt.Println()

	// ============ 2. 方法（Methods） ============

	// 值接收者方法
	p5 := Person{Name: "赵六", Age: 28}
	p5.SayHello()
	p5.Introduce()

	// 指针接收者方法
	fmt.Printf("修改前: %+v\n", p5)
	p5.SetAge(30)
	fmt.Printf("修改后: %+v\n", p5)

	// 指针调用值方法，值调用指针方法都可以（Go自动转换）
	p6 := &Person{Name: "孙七", Age: 22}
	p6.SayHello() // 指针调用值方法
	p6.SetAge(25) // 指针调用指针方法
	fmt.Println()

	// ============ 3. 封装（大小写控制可见性） ============
	fmt.Println("--- 3. 封装（通过大小写控制） ---")

	// 公开字段（首字母大写）
	type Account struct {
		Owner   string  // 公开（导出）
		balance float64 // 私有（未导出）
	}

	acc := Account{Owner: "张三"}
	fmt.Printf("Owner: %s\n", acc.Owner) // 可以访问
	// fmt.Println(acc.balance)  // 错误：小写字母开头，包外不可访问

	// 提供公开方法访问私有字段
	acc.Deposit(1000)
	fmt.Printf("余额: %.2f\n", acc.GetBalance())
	acc.Withdraw(300)
	fmt.Printf("余额: %.2f\n", acc.GetBalance())
	fmt.Println()

	// ============ 4. 构造函数（工厂函数） ============
	fmt.Println("--- 4. 构造函数（工厂函数模式） ---")

	// Go没有构造函数，使用New函数模拟
	student := NewStudent("张三", 20, "S001")
	student.Print()

	// 带选项的构造函数
	config := NewConfig(
		WithHost("localhost"),
		WithPort(8080),
		WithTimeout(30),
	)
	config.Print()
	fmt.Println()

	// ============ 5. 组合（替代继承） ============
	fmt.Println("--- 5. 组合（Go没有继承） ---")

	// 通过嵌入结构体实现组合
	teacher := Teacher{
		Person:  Person{Name: "李老师", Age: 35},
		Subject: "数学",
	}

	// 可以直接访问嵌入结构体的字段和方法
	fmt.Printf("教师: %s, 年龄: %d, 科目: %s\n",
		teacher.Name, teacher.Age, teacher.Subject)
	teacher.SayHello() // 继承了Person的方法
	teacher.Teach()    // Teacher自己的方法
	fmt.Println()

	// ============ 6. 接口（Interface） ============
	fmt.Println("--- 6. 接口（隐式实现） ---")

	// 定义接口
	var animal Animal

	// Dog实现了Animal接口
	dog := Dog{Name: "旺财"}
	animal = dog // 隐式实现，不需要显式声明
	animal.Speak()
	animal.Move()

	// Cat也实现了Animal接口
	cat := Cat{Name: "咪咪"}
	animal = cat
	animal.Speak()
	animal.Move()

	// 多态
	animals := []Animal{
		Dog{Name: "小黑"},
		Cat{Name: "小白"},
		Dog{Name: "大黄"},
	}

	fmt.Println("多态演示:")
	for _, a := range animals {
		a.Speak()
	}
	fmt.Println()

	// ============ 7. 接口嵌套 ============
	fmt.Println("--- 7. 接口嵌套（组合） ---")

	robot := Robot{ID: "R001"}
	var worker Worker = robot

	worker.Work()
	worker.Move()
	fmt.Println()

	// ============ 8. 空接口（任意类型） ============
	fmt.Println("--- 8. 空接口（interface{}） ---")

	printAnything("Hello")
	printAnything(123)
	printAnything(true)
	printAnything(Person{Name: "张三", Age: 25})
	fmt.Println()

	// ============ 9. 类型断言 ============
	fmt.Println("--- 9. 类型断言 ---")

	var i interface{} = "hello"

	// 方式1: 直接断言（可能panic）
	str := i.(string)
	fmt.Printf("字符串: %s\n", str)

	// 方式2: 安全断言（推荐）
	if str, ok := i.(string); ok {
		fmt.Printf("是字符串: %s\n", str)
	}

	if num, ok := i.(int); ok {
		fmt.Printf("是整数: %d\n", num)
	} else {
		fmt.Println("不是整数")
	}

	// 类型switch
	checkType(123)
	checkType("hello")
	checkType(true)
	checkType(Person{Name: "张三"})
	fmt.Println()

	// ============ 10. 方法值和方法表达式 ============
	fmt.Println("--- 10. 方法值和方法表达式 ---")

	p := Person{Name: "张三", Age: 25}

	// 方法值（绑定到特定实例）
	sayHello := p.SayHello
	sayHello() // 调用

	// 方法表达式（需要传递接收者）
	introduce := Person.Introduce
	introduce(p) // 需要传递p
	fmt.Println()

	// ============ Go vs Java 对比 ============
	fmt.Println("=== Go vs Java 面向对象对比 ===\n")

	fmt.Println("┌──────────────┬────────────────┬────────────────┐")
	fmt.Println("│ 特性         │ Go             │ Java           │")
	fmt.Println("├──────────────┼────────────────┼────────────────┤")
	fmt.Println("│ 类           │ struct         │ class          │")
	fmt.Println("│ 继承         │ 组合(嵌入)     │ extends        │")
	fmt.Println("│ 接口实现     │ 隐式           │ implements     │")
	fmt.Println("│ 多态         │ 接口           │ 继承+接口      │")
	fmt.Println("│ 构造函数     │ New函数        │ constructor    │")
	fmt.Println("│ 封装         │ 大小写         │ private/public │")
	fmt.Println("│ 方法重载     │ 不支持         │ 支持           │")
	fmt.Println("│ this/self    │ 接收者         │ this           │")
	fmt.Println("│ 抽象类       │ 无             │ abstract       │")
	fmt.Println("│ 泛型         │ 1.18+支持      │ 完全支持       │")
	fmt.Println("└──────────────┴────────────────┴────────────────┘")
	fmt.Println()

	// ============ 完整示例：设计一个系统 ============
	fmt.Println("=== 完整示例：图书管理系统 ===\n")

	library := NewLibrary("市图书馆")

	// 添加图书
	library.AddBook(&Book{
		ID:     "B001",
		Title:  "Go语言编程",
		Author: "张三",
	})
	library.AddBook(&Book{
		ID:     "B002",
		Title:  "Java核心技术",
		Author: "李四",
	})

	// 查找图书
	if book := library.FindBook("B001"); book != nil {
		book.Display()
	}

	// 列出所有图书
	library.ListBooks()
	fmt.Println()

	// ============ 关键概念总结 ============
	fmt.Println("=== 关键概念总结 ===")
	fmt.Println()
	fmt.Println("1. Go没有类，使用struct")
	fmt.Println("2. Go没有继承，使用组合（嵌入）")
	fmt.Println("3. 接口是隐式实现的")
	fmt.Println("4. 通过大小写控制可见性")
	fmt.Println("5. 值接收者 vs 指针接收者")
	fmt.Println("6. 空接口可以表示任意类型")
	fmt.Println("7. 组合优于继承的设计哲学")
}

// ============ 类型定义 ============

// Person 结构体
type Person struct {
	Name string
	Age  int
}

// 值接收者方法（不修改接收者）
func (p Person) SayHello() {
	fmt.Printf("你好，我是%s\n", p.Name)
}

func (p Person) Introduce() {
	fmt.Printf("我叫%s，今年%d岁\n", p.Name, p.Age)
}

// 指针接收者方法（可以修改接收者）
func (p *Person) SetAge(age int) {
	p.Age = age
}

func (p *Person) Birthday() {
	p.Age++
}

// Account 账户（封装示例）
type Account struct {
	Owner   string  // 公开
	balance float64 // 私有
}

// 公开方法访问私有字段
func (a *Account) Deposit(amount float64) {
	if amount > 0 {
		a.balance += amount
	}
}

func (a *Account) Withdraw(amount float64) bool {
	if amount > 0 && a.balance >= amount {
		a.balance -= amount
		return true
	}
	return false
}

func (a *Account) GetBalance() float64 {
	return a.balance
}

// Student 学生（构造函数示例）
type Student struct {
	Name string
	Age  int
	ID   string
}

// 构造函数（工厂函数）
func NewStudent(name string, age int, id string) *Student {
	return &Student{
		Name: name,
		Age:  age,
		ID:   id,
	}
}

func (s *Student) Print() {
	fmt.Printf("学生: %s, 年龄: %d, 学号: %s\n", s.Name, s.Age, s.ID)
}

// Config 配置（选项模式）
type Config struct {
	Host    string
	Port    int
	Timeout int
}

type Option func(*Config)

func WithHost(host string) Option {
	return func(c *Config) {
		c.Host = host
	}
}

func WithPort(port int) Option {
	return func(c *Config) {
		c.Port = port
	}
}

func WithTimeout(timeout int) Option {
	return func(c *Config) {
		c.Timeout = timeout
	}
}

func NewConfig(opts ...Option) *Config {
	config := &Config{
		Host:    "0.0.0.0", // 默认值
		Port:    80,
		Timeout: 10,
	}

	for _, opt := range opts {
		opt(config)
	}

	return config
}

func (c *Config) Print() {
	fmt.Printf("配置: Host=%s, Port=%d, Timeout=%d\n",
		c.Host, c.Port, c.Timeout)
}

// Teacher 教师（组合示例）
type Teacher struct {
	Person  // 嵌入Person
	Subject string
}

func (t *Teacher) Teach() {
	fmt.Printf("%s正在教%s\n", t.Name, t.Subject)
}

// Animal 接口
type Animal interface {
	Speak()
	Move()
}

// Dog 实现Animal接口
type Dog struct {
	Name string
}

func (d Dog) Speak() {
	fmt.Printf("%s: 汪汪汪\n", d.Name)
}

func (d Dog) Move() {
	fmt.Printf("%s在奔跑\n", d.Name)
}

// Cat 实现Animal接口
type Cat struct {
	Name string
}

func (c Cat) Speak() {
	fmt.Printf("%s: 喵喵喵\n", c.Name)
}

func (c Cat) Move() {
	fmt.Printf("%s在跳跃\n", c.Name)
}

// 接口嵌套
type Mover interface {
	Move()
}

type Worker interface {
	Work()
	Mover // 嵌入接口
}

type Robot struct {
	ID string
}

func (r Robot) Work() {
	fmt.Printf("机器人%s正在工作\n", r.ID)
}

func (r Robot) Move() {
	fmt.Printf("机器人%s正在移动\n", r.ID)
}

// 空接口
func printAnything(v interface{}) {
	fmt.Printf("值: %v, 类型: %T\n", v, v)
}

// 类型断言
func checkType(v interface{}) {
	switch v := v.(type) {
	case int:
		fmt.Printf("整数: %d\n", v)
	case string:
		fmt.Printf("字符串: %s\n", v)
	case bool:
		fmt.Printf("布尔: %t\n", v)
	case Person:
		fmt.Printf("Person: %+v\n", v)
	default:
		fmt.Printf("未知类型: %T\n", v)
	}
}

// 图书管理系统示例
type Book struct {
	ID     string
	Title  string
	Author string
}

func (b *Book) Display() {
	fmt.Printf("图书: ID=%s, 书名=%s, 作者=%s\n",
		b.ID, b.Title, b.Author)
}

type Library struct {
	Name  string
	Books []*Book
}

// 函数
func NewLibrary(name string) *Library {
	return &Library{
		Name:  name,
		Books: make([]*Book, 0),
	}
}

// 方法（绑定到类型）
func (l *Library) AddBook(book *Book) {
	l.Books = append(l.Books, book)
}

func (l *Library) FindBook(id string) *Book {
	for _, book := range l.Books {
		if book.ID == id {
			return book
		}
	}
	return nil
}

func (l *Library) ListBooks() {
	fmt.Printf("%s 图书列表:\n", l.Name)
	for _, book := range l.Books {
		book.Display()
	}
}
