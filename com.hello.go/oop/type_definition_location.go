package main

import "fmt"

// ============================================
// ✅ 正确：type定义在包级别（文件顶层）
// ============================================

// 在包级别定义Person（和import同级）
type Person struct {
	Name string
	Age  int
}

// 在包级别定义Account
type Account struct {
	Owner   string
	Balance float64
}

// ============================================
// ✅ 正确：构造函数也在包级别
// ============================================

func NewPerson(name string, age int) *Person {
	return &Person{Name: name, Age: age}
}

// ============================================
// ✅ 正确：方法在包级别（通过接收者绑定）
// ============================================

func (p *Person) SayHello() {
	fmt.Printf("Hello, I'm %s\n", p.Name)
}

func (p *Person) GetAge() int {
	return p.Age
}

// ============================================
// main函数（程序入口）
// ============================================

func main() {
	fmt.Println("=== Go类型定义的位置 ===\n")

	// ============ 1. 包级别 vs 函数级别 ============
	fmt.Println("--- 1. 包级别 vs 函数级别 ---")
	fmt.Println()
	fmt.Println("包级别（Package Level）：")
	fmt.Println("  - 定义在文件顶层")
	fmt.Println("  - 和 package、import 同级")
	fmt.Println("  - 包内所有地方都可以访问")
	fmt.Println()
	fmt.Println("函数级别（Function Level）：")
	fmt.Println("  - 定义在函数/方法内部")
	fmt.Println("  - 只在该函数内有效")
	fmt.Println("  - 不能定义type（只能定义变量）")
	fmt.Println()

	// ============ 2. 正确的文件结构 ============
	fmt.Println("--- 2. 正确的文件结构 ---")
	fmt.Println()
	printCorrectStructure()
	fmt.Println()

	// ============ 3. 错误示例 ============
	fmt.Println("--- 3. 错误示例（不能在函数里定义type） ---")
	fmt.Println()
	
	// ❌ 错误：不能在函数里定义type
	// type Student struct {  // 编译错误！
	//     Name string
	// }
	
	fmt.Println("❌ 错误写法:")
	fmt.Println("func main() {")
	fmt.Println("    type Student struct {  // 编译错误！")
	fmt.Println("        Name string")
	fmt.Println("    }")
	fmt.Println("}")
	fmt.Println()
	fmt.Println("错误原因: type定义不能在函数内部")
	fmt.Println()

	// ============ 4. 函数内可以定义什么？ ============
	fmt.Println("--- 4. 函数内可以定义什么？ ---")
	fmt.Println()
	
	// ✅ 可以定义变量
	name := "张三"
	age := 25
	fmt.Printf("变量: name=%s, age=%d\n", name, age)
	
	// ✅ 可以创建struct实例
	person := Person{Name: "李四", Age: 30}
	fmt.Printf("实例: %+v\n", person)
	
	// ✅ 可以定义匿名函数
	add := func(a, b int) int {
		return a + b
	}
	fmt.Printf("匿名函数: add(3,4) = %d\n", add(3, 4))
	
	// ❌ 不能定义type
	fmt.Println("❌ 不能定义新的type")
	fmt.Println()

	// ============ 5. 与Java对比 ============
	fmt.Println("--- 5. 与Java对比 ---")
	fmt.Println()
	compareWithJava()
	fmt.Println()

	// ============ 6. 实际使用 ============
	fmt.Println("--- 6. 实际使用（使用包级别定义的类型） ---")
	fmt.Println()
	
	// 使用包级别定义的Person
	p := NewPerson("王五", 28)
	p.SayHello()
	fmt.Printf("年龄: %d\n", p.GetAge())
	
	// 使用包级别定义的Account
	acc := Account{Owner: "赵六", Balance: 1000}
	fmt.Printf("账户: %+v\n", acc)
	fmt.Println()

	// ============ 7. 作用域演示 ============
	fmt.Println("--- 7. 作用域演示 ---")
	fmt.Println()
	demonstrateScope()
	fmt.Println()

	// ============ 8. 典型的Go文件结构 ============
	fmt.Println("--- 8. 典型的Go文件结构 ---")
	fmt.Println()
	showTypicalFileStructure()
}

// ============================================
// 辅助函数
// ============================================

func printCorrectStructure() {
	fmt.Println("✅ 正确的文件结构:")
	fmt.Println()
	fmt.Println("┌─────────────────────────────────────┐")
	fmt.Println("│ package main                        │  ← 1. 包声明")
	fmt.Println("│                                     │")
	fmt.Println("│ import \"fmt\"                        │  ← 2. 导入")
	fmt.Println("│                                     │")
	fmt.Println("│ // 在包级别定义type                 │")
	fmt.Println("│ type Person struct {                │  ← 3. 类型定义")
	fmt.Println("│     Name string                     │     （包级别）")
	fmt.Println("│     Age  int                        │")
	fmt.Println("│ }                                   │")
	fmt.Println("│                                     │")
	fmt.Println("│ // 在包级别定义构造函数             │")
	fmt.Println("│ func NewPerson(...) *Person {       │  ← 4. 函数")
	fmt.Println("│     return &Person{...}             │     （包级别）")
	fmt.Println("│ }                                   │")
	fmt.Println("│                                     │")
	fmt.Println("│ // 在包级别定义方法                 │")
	fmt.Println("│ func (p *Person) SayHello() {       │  ← 5. 方法")
	fmt.Println("│     fmt.Println(p.Name)             │     （包级别）")
	fmt.Println("│ }                                   │")
	fmt.Println("│                                     │")
	fmt.Println("│ func main() {                       │  ← 6. main函数")
	fmt.Println("│     // 在函数内使用type             │     （包级别）")
	fmt.Println("│     p := NewPerson(\"张三\", 25)      │")
	fmt.Println("│     p.SayHello()                    │")
	fmt.Println("│ }                                   │")
	fmt.Println("└─────────────────────────────────────┘")
}

func compareWithJava() {
	fmt.Println("Java:")
	fmt.Println("// Person.java 文件")
	fmt.Println("public class Person {")
	fmt.Println("    private String name;")
	fmt.Println("    private int age;")
	fmt.Println("    ")
	fmt.Println("    public Person(String name, int age) {")
	fmt.Println("        this.name = name;")
	fmt.Println("    }")
	fmt.Println("    ")
	fmt.Println("    public void sayHello() {")
	fmt.Println("        System.out.println(name);")
	fmt.Println("    }")
	fmt.Println("}")
	fmt.Println()
	fmt.Println("// Main.java 文件")
	fmt.Println("public class Main {")
	fmt.Println("    public static void main(String[] args) {")
	fmt.Println("        Person p = new Person(\"张三\", 25);")
	fmt.Println("        p.sayHello();")
	fmt.Println("    }")
	fmt.Println("}")
	fmt.Println()
	fmt.Println("Go:")
	fmt.Println("// person.go 文件")
	fmt.Println("package main")
	fmt.Println()
	fmt.Println("type Person struct {  // 包级别")
	fmt.Println("    Name string")
	fmt.Println("    Age  int")
	fmt.Println("}")
	fmt.Println()
	fmt.Println("func NewPerson(...) *Person {  // 包级别")
	fmt.Println("    return &Person{...}")
	fmt.Println("}")
	fmt.Println()
	fmt.Println("func (p *Person) SayHello() {  // 包级别")
	fmt.Println("    fmt.Println(p.Name)")
	fmt.Println("}")
	fmt.Println()
	fmt.Println("func main() {  // 包级别")
	fmt.Println("    p := NewPerson(\"张三\", 25)")
	fmt.Println("    p.SayHello()")
	fmt.Println("}")
}

func demonstrateScope() {
	// 包级别的Person可以在这里使用
	p := Person{Name: "包级别的Person", Age: 30}
	fmt.Printf("使用包级别定义的Person: %+v\n", p)
	
	// 函数级别的变量
	localVar := "我是函数内的变量"
	fmt.Printf("函数内变量: %s\n", localVar)
	
	// 嵌套函数
	innerFunc := func() {
		// 可以访问外层的localVar
		fmt.Printf("嵌套函数访问外层变量: %s\n", localVar)
		
		// 也可以访问包级别的Person
		p2 := Person{Name: "嵌套函数中", Age: 25}
		fmt.Printf("嵌套函数中使用Person: %+v\n", p2)
	}
	innerFunc()
}

func showTypicalFileStructure() {
	fmt.Println("典型的Go项目文件结构:")
	fmt.Println()
	fmt.Println("myproject/")
	fmt.Println("├── main.go")
	fmt.Println("│   ├── package main")
	fmt.Println("│   ├── import (...)")
	fmt.Println("│   └── func main() { }")
	fmt.Println("│")
	fmt.Println("├── person.go")
	fmt.Println("│   ├── package main")
	fmt.Println("│   ├── type Person struct { }     ← 包级别")
	fmt.Println("│   ├── func NewPerson() { }       ← 包级别")
	fmt.Println("│   └── func (p) Method() { }      ← 包级别")
	fmt.Println("│")
	fmt.Println("└── account.go")
	fmt.Println("    ├── package main")
	fmt.Println("    ├── type Account struct { }    ← 包级别")
	fmt.Println("    ├── func NewAccount() { }      ← 包级别")
	fmt.Println("    └── func (a) Method() { }      ← 包级别")
	fmt.Println()
	fmt.Println("注意:")
	fmt.Println("  - 所有type定义都在包级别")
	fmt.Println("  - 同一个包的多个文件可以共享type")
	fmt.Println("  - type不能在函数内定义")
}

// ============================================
// 演示：包级别的其他类型
// ============================================

// 自定义类型（包级别）
type UserID int
type Email string

// 接口（包级别）
type Speaker interface {
	Speak() string
}

// 常量（包级别）
const MaxAge = 150

// 变量（包级别）
var GlobalCounter int = 0
