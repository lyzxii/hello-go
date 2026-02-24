package main

import "fmt"

func main() {
	fmt.Println("=== Go vs Java 代码组织方式 ===\n")

	// ============ 核心区别 ============
	fmt.Println("--- 核心区别 ---")
	fmt.Println()
	fmt.Println("Java: 方法在类内部")
	fmt.Println("┌──────────────────────┐")
	fmt.Println("│ class Person {       │")
	fmt.Println("│   String name;       │  ← 字段在类里")
	fmt.Println("│   int age;           │")
	fmt.Println("│                      │")
	fmt.Println("│   void sayHello() {  │  ← 方法在类里")
	fmt.Println("│     ...              │")
	fmt.Println("│   }                  │")
	fmt.Println("│ }                    │")
	fmt.Println("└──────────────────────┘")
	fmt.Println()
	
	fmt.Println("Go: 方法在struct外部")
	fmt.Println("┌──────────────────────┐")
	fmt.Println("│ type Person struct { │")
	fmt.Println("│   Name string        │  ← 字段在struct里")
	fmt.Println("│   Age  int           │")
	fmt.Println("│ }                    │")
	fmt.Println("└──────────────────────┘")
	fmt.Println("         ↓")
	fmt.Println("┌──────────────────────┐")
	fmt.Println("│ func (p *Person)     │  ← 方法在外面")
	fmt.Println("│ SayHello() {         │     但绑定到Person")
	fmt.Println("│   ...                │")
	fmt.Println("│ }                    │")
	fmt.Println("└──────────────────────┘")
	fmt.Println()

	// ============ 完整对比 ============
	fmt.Println("=== 完整代码对比 ===\n")
	
	fmt.Println("--- Java代码（所有东西在类里） ---")
	fmt.Println("class Person {")
	fmt.Println("    // 1. 字段")
	fmt.Println("    private String name;")
	fmt.Println("    private int age;")
	fmt.Println("    ")
	fmt.Println("    // 2. 构造函数")
	fmt.Println("    public Person(String name, int age) {")
	fmt.Println("        this.name = name;")
	fmt.Println("        this.age = age;")
	fmt.Println("    }")
	fmt.Println("    ")
	fmt.Println("    // 3. 方法")
	fmt.Println("    public void sayHello() {")
	fmt.Println("        System.out.println(\"Hello \" + name);")
	fmt.Println("    }")
	fmt.Println("    ")
	fmt.Println("    public void setAge(int age) {")
	fmt.Println("        this.age = age;")
	fmt.Println("    }")
	fmt.Println("}")
	fmt.Println()
	
	fmt.Println("--- Go代码（方法在外面） ---")
	fmt.Println("// 1. 只定义数据结构")
	fmt.Println("type Person struct {")
	fmt.Println("    Name string  // 字段")
	fmt.Println("    Age  int")
	fmt.Println("}")
	fmt.Println()
	fmt.Println("// 2. 构造函数（普通函数）")
	fmt.Println("func NewPerson(name string, age int) *Person {")
	fmt.Println("    return &Person{Name: name, Age: age}")
	fmt.Println("}")
	fmt.Println()
	fmt.Println("// 3. 方法（在外面，通过接收者绑定）")
	fmt.Println("func (p *Person) SayHello() {")
	fmt.Println("    fmt.Println(\"Hello\", p.Name)")
	fmt.Println("}")
	fmt.Println()
	fmt.Println("func (p *Person) SetAge(age int) {")
	fmt.Println("    p.Age = age")
	fmt.Println("}")
	fmt.Println()

	// ============ 为什么Go这样设计？ ============
	fmt.Println("=== 为什么Go这样设计？ ===")
	fmt.Println()
	fmt.Println("原因1: 数据和行为分离")
	fmt.Println("  - struct只定义数据")
	fmt.Println("  - 方法可以在任何地方定义")
	fmt.Println()
	fmt.Println("原因2: 灵活性")
	fmt.Println("  - 可以给任何类型添加方法")
	fmt.Println("  - 包括基本类型（int, string等）")
	fmt.Println()
	fmt.Println("原因3: 避免循环依赖")
	fmt.Println("  - 方法可以在不同文件中定义")
	fmt.Println("  - 只要在同一个包内")
	fmt.Println()

	// ============ 实际演示 ============
	fmt.Println("=== 实际演示 ===\n")
	
	// 创建Person
	person := NewPerson("张三", 25)
	fmt.Printf("创建: %+v\n", person)
	
	// 调用方法
	person.SayHello()
	person.SetAge(26)
	person.Introduce()
	fmt.Println()

	// 创建Account
	account := NewAccount("李四", 1000)
	account.PrintBalance()
	account.Deposit(500)
	account.PrintBalance()
	fmt.Println()

	// ============ Go可以给任何类型添加方法 ============
	fmt.Println("--- Go的特色：给任何类型添加方法 ---")
	fmt.Println()
	
	// 给int类型添加方法
	var num MyInt = 10
	fmt.Printf("MyInt: %d\n", num)
	fmt.Printf("Double: %d\n", num.Double())
	fmt.Printf("IsEven: %t\n", num.IsEven())
	fmt.Println()
	
	// 给string类型添加方法
	var str MyString = "hello"
	fmt.Printf("MyString: %s\n", str)
	fmt.Printf("Upper: %s\n", str.Upper())
	fmt.Printf("Length: %d\n", str.Length())
	fmt.Println()

	// ============ 文件组织方式 ============
	fmt.Println("=== 文件组织方式 ===")
	fmt.Println()
	fmt.Println("Go的典型文件结构:")
	fmt.Println("┌─────────────────────────────┐")
	fmt.Println("│ person.go                   │")
	fmt.Println("├─────────────────────────────┤")
	fmt.Println("│ package mypackage           │")
	fmt.Println("│                             │")
	fmt.Println("│ // 定义struct               │")
	fmt.Println("│ type Person struct {        │")
	fmt.Println("│     Name string             │")
	fmt.Println("│     Age  int                │")
	fmt.Println("│ }                           │")
	fmt.Println("│                             │")
	fmt.Println("│ // 构造函数                 │")
	fmt.Println("│ func NewPerson(...) *Person │")
	fmt.Println("│                             │")
	fmt.Println("│ // 方法1                    │")
	fmt.Println("│ func (p *Person) Method1()  │")
	fmt.Println("│                             │")
	fmt.Println("│ // 方法2                    │")
	fmt.Println("│ func (p *Person) Method2()  │")
	fmt.Println("└─────────────────────────────┘")
	fmt.Println()
	
	fmt.Println("也可以分多个文件（同一个包）:")
	fmt.Println("┌─────────────────────────────┐")
	fmt.Println("│ person.go                   │")
	fmt.Println("│ - type Person struct { }    │")
	fmt.Println("│ - func NewPerson()          │")
	fmt.Println("└─────────────────────────────┘")
	fmt.Println("┌─────────────────────────────┐")
	fmt.Println("│ person_methods.go           │")
	fmt.Println("│ - func (p *Person) Method1()│")
	fmt.Println("│ - func (p *Person) Method2()│")
	fmt.Println("└─────────────────────────────┘")
	fmt.Println()

	// ============ 最佳实践 ============
	fmt.Println("=== 最佳实践（标准组织方式） ===")
	fmt.Println()
	fmt.Println("在一个文件中按顺序组织:")
	fmt.Println("1. package声明")
	fmt.Println("2. import导入")
	fmt.Println("3. 类型定义（struct）")
	fmt.Println("4. 构造函数（New函数）")
	fmt.Println("5. 方法定义")
	fmt.Println("6. 辅助函数")
	fmt.Println()
	
	fmt.Println("示例结构:")
	fmt.Println("┌──────────────────────────────┐")
	fmt.Println("│ package mypackage            │  ← 1. 包声明")
	fmt.Println("│                              │")
	fmt.Println("│ import \"fmt\"                │  ← 2. 导入")
	fmt.Println("│                              │")
	fmt.Println("│ type Person struct { }       │  ← 3. 类型定义")
	fmt.Println("│                              │")
	fmt.Println("│ func NewPerson() *Person { } │  ← 4. 构造函数")
	fmt.Println("│                              │")
	fmt.Println("│ func (p *Person) Method1() { }│ ← 5. 方法")
	fmt.Println("│ func (p *Person) Method2() { }│")
	fmt.Println("│                              │")
	fmt.Println("│ func helperFunc() { }        │  ← 6. 辅助函数")
	fmt.Println("└──────────────────────────────┘")
	fmt.Println()

	// ============ 关键理解 ============
	fmt.Println("=== 关键理解 ===")
	fmt.Println()
	fmt.Println("✓ struct只定义数据结构（字段）")
	fmt.Println("✓ 方法定义在struct外面")
	fmt.Println("✓ 通过接收者(receiver)绑定到struct")
	fmt.Println("✓ 方法和struct在同一个文件或同一个包")
	fmt.Println("✓ 调用时：instance.Method()")
	fmt.Println()
	fmt.Println("Java开发者记住:")
	fmt.Println("  Java: class { 字段; 方法; }")
	fmt.Println("  Go:   struct { 字段 }  + func (r) 方法")
	fmt.Println("         ↑                    ↑")
	fmt.Println("      只有数据          方法在外面")
}

// ============ Person 示例 ============

// 1. 定义struct（只有数据）
type Person struct {
	Name string
	Age  int
}

// 2. 构造函数（普通函数）
func NewPerson(name string, age int) *Person {
	return &Person{
		Name: name,
		Age:  age,
	}
}

// 3. 方法（在struct外面，通过接收者绑定）
func (p *Person) SayHello() {
	fmt.Printf("你好，我是%s\n", p.Name)
}

func (p *Person) SetAge(age int) {
	p.Age = age
}

func (p *Person) Introduce() {
	fmt.Printf("我叫%s，今年%d岁\n", p.Name, p.Age)
}

// ============ Account 示例 ============

type Account struct {
	Owner   string
	Balance float64
}

func NewAccount(owner string, balance float64) *Account {
	return &Account{
		Owner:   owner,
		Balance: balance,
	}
}

func (a *Account) Deposit(amount float64) {
	a.Balance += amount
}

func (a *Account) PrintBalance() {
	fmt.Printf("%s的余额: %.2f\n", a.Owner, a.Balance)
}

// ============ 给基本类型添加方法 ============

// 自定义int类型
type MyInt int

// 给int类型添加方法（Go特色）
func (m MyInt) Double() int {
	return int(m) * 2
}

func (m MyInt) IsEven() bool {
	return m%2 == 0
}

// 自定义string类型
type MyString string

func (s MyString) Upper() string {
	// 简化实现
	return string(s) + " (UPPER)"
}

func (s MyString) Length() int {
	return len(s)
}
