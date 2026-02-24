# Go语言学习笔记（10天速成）

> 适合有Java开发经验的工程师

## 目录

- [Day 1-2: 基础语法](#day-1-2-基础语法)
  - [变量定义](#1-变量定义)
  - [基本数据类型](#2-基本数据类型)
  - [类型转换](#3-类型转换)
- [Day 2: 运算符](#day-2-运算符)
- [Day 3: 流程控制](#day-3-流程控制)
  - [if语句](#1-if语句)
  - [switch语句](#2-switch语句)
  - [for循环](#3-for循环)
- [Day 4-5: 函数](#day-4-5-函数)
  - [函数定义](#1-函数定义)
  - [多返回值](#2-多返回值)
  - [错误处理](#3-错误处理)
  - [defer和recover](#4-defer和recover)
  - [匿名函数和闭包](#5-匿名函数和闭包)
- [Day 6-7: 数据结构](#day-6-7-数据结构)
  - [数组](#1-数组)
  - [切片](#2-切片slice)
  - [映射](#3-映射map)
- [Day 8-9: 面向对象](#day-8-9-面向对象)
  - [结构体](#1-结构体struct)
  - [方法](#2-方法)
  - [接口](#3-接口)
  - [组合](#4-组合)
- [Go vs Java 核心差异](#go-vs-java-核心差异)

---

## Day 1-2: 基础语法

### 1. 变量定义

Go提供了4种变量定义方式：

```go
// 方式1: 完整声明（指定类型）
var name string = "张三"
var age int = 25

// 方式2: 类型推导（省略类型）
var city = "北京"

// 方式3: 短变量声明（最常用，只能在函数内使用）
country := "中国"
isStudent := true

// 方式4: 批量声明
var (
    username = "admin"
    password = "123456"
    port     = 8080
)
```

#### Go vs Java

| 特性 | Go | Java |
|------|----|----|
| **类型位置** | 变量名后 `name string` | 变量名前 `String name` |
| **类型推导** | ✅ `:=` | ✅ `var` (Java 10+) |
| **零值** | 自动初始化 | 基本类型有默认值 |

### 2. 基本数据类型

#### 布尔类型
```go
var isValid bool      // 默认值: false
var isReady bool = true
```

#### 整数类型
```go
var i8 int8       // -128 到 127
var i16 int16     // -32768 到 32767
var i32 int32     // -2³¹ 到 2³¹-1 (≈ Java int)
var i64 int64     // -2⁶³ 到 2⁶³-1 (≈ Java long)
var i int         // 32位或64位（取决于系统）

// 无符号整数（Java没有）
var ui8 uint8     // 0 到 255
var ui16 uint16   // 0 到 65535
var ui32 uint32   // 0 到 2³²-1
var ui64 uint64   // 0 到 2⁶⁴-1

// 特殊类型
var b byte        // uint8的别名
var r rune        // int32的别名，表示Unicode码点
```

#### 浮点类型
```go
var f32 float32   // 单精度 (≈ Java float)
var f64 float64   // 双精度 (≈ Java double)
```

#### 字符串类型
```go
var str string       // 默认值: ""
name := "Go语言"
multiLine := `这是一个
多行字符串`
```

#### 类型零值

| 类型 | 零值 |
|------|------|
| `bool` | `false` |
| 整数类型 | `0` |
| 浮点类型 | `0.0` |
| `string` | `""` (空字符串) |
| 指针、切片、map、channel、interface、函数 | `nil` |

### 3. 类型转换

#### 基本类型转字符串

```go
import "strconv"

// 整数 -> 字符串
num := 123
str := strconv.Itoa(num)              // "123"
str := strconv.FormatInt(int64(num), 10)  // "123"

// 浮点数 -> 字符串
f := 3.14
str := strconv.FormatFloat(f, 'f', 2, 64)  // "3.14"

// 布尔 -> 字符串
b := true
str := strconv.FormatBool(b)         // "true"

// 使用fmt.Sprintf（通用但较慢）
str := fmt.Sprintf("%d", 123)        // "123"
str := fmt.Sprintf("%.2f", 3.14)     // "3.14"
```

#### 重要规则

1. **必须显式转换**（不能自动转换）
```go
var i int = 100
var f float64 = float64(i)  // 必须显式转换

// ❌ var f float64 = i  // 编译错误
```

2. **不同整数类型不能混用**
```go
var i32 int32 = 10
var i64 int64 = 20
// result := i32 + i64  // ❌ 编译错误
result := int64(i32) + i64  // ✅ 正确
```

---

## Day 2: 运算符

### 算术运算符
```go
a, b := 10, 3
a + b  // 13 (加法)
a - b  // 7  (减法)
a * b  // 30 (乘法)
a / b  // 3  (整数除法)
a % b  // 1  (取模)
```

### 自增自减
```go
i := 5
i++  // ✅ 只能后置
// ++i  // ❌ 不支持前置

// ❌ j := i++  // 不能作为表达式
```

### 比较运算符
```go
==  // 等于
!=  // 不等于
<   // 小于
>   // 大于
<=  // 小于等于
>=  // 大于等于
```

### 逻辑运算符
```go
&&  // 逻辑与
||  // 逻辑或
!   // 逻辑非
```

### 位运算符
```go
&   // 按位与
|   // 按位或
^   // 按位异或
<<  // 左移
>>  // 右移
&^  // 位清除（Go特有）
```

### Go vs Java 关键区别

| 特性 | Go | Java |
|------|----|----|
| **++/--** | 只能后置 | 前后置都可以 |
| **三元运算符** | ❌ 无 `? :` | ✅ 有 |
| **位清除** | ✅ `&^` | ❌ 无（需要 `& ~`） |

---

## Day 3: 流程控制

### 1. if语句

#### 基本用法
```go
// 条件不需要括号，但大括号必须有
if age >= 18 {
    fmt.Println("成年")
}

// if-else
if score >= 60 {
    fmt.Println("及格")
} else {
    fmt.Println("不及格")
}

// if-else if-else
if grade >= 90 {
    fmt.Println("优秀")
} else if grade >= 80 {
    fmt.Println("良好")
} else {
    fmt.Println("及格")
}
```

#### if的初始化语句（Go特色）
```go
// 可以在if中声明变量，作用域仅限于if块
if num := 10; num > 0 {
    fmt.Println(num)  // num在这里可用
}
// fmt.Println(num)  // ❌ num在这里不可用

// 常见模式：错误处理
if err := doSomething(); err != nil {
    fmt.Println("错误:", err)
}
```

### 2. switch语句

#### 基本用法
```go
day := 3
switch day {
case 1:
    fmt.Println("星期一")
case 2:
    fmt.Println("星期二")
case 3:
    fmt.Println("星期三")  // 自动break
default:
    fmt.Println("其他")
}
```

#### 多值匹配
```go
switch month {
case 1, 3, 5, 7, 8, 10, 12:
    fmt.Println("31天")
case 4, 6, 9, 11:
    fmt.Println("30天")
case 2:
    fmt.Println("28/29天")
}
```

#### 无条件switch
```go
score := 85
switch {  // 没有条件表达式
case score >= 90:
    fmt.Println("优秀")
case score >= 80:
    fmt.Println("良好")
case score >= 60:
    fmt.Println("及格")
default:
    fmt.Println("不及格")
}
```

#### fallthrough
```go
num := 1
switch num {
case 1:
    fmt.Println("case 1")
    fallthrough  // 强制执行下一个case
case 2:
    fmt.Println("case 2")  // 会被执行
}
```

### 3. for循环

Go只有for循环，没有while和do-while。

#### 标准for循环
```go
for i := 0; i < 5; i++ {
    fmt.Println(i)
}
```

#### while风格
```go
count := 0
for count < 3 {  // 类似while
    fmt.Println(count)
    count++
}
```

#### 无限循环
```go
for {  // 类似while(true)
    if condition {
        break
    }
}
```

#### for range遍历

**遍历数组/切片**
```go
arr := []int{10, 20, 30}

// 获取索引和值
for index, value := range arr {
    fmt.Printf("[%d]=%d\n", index, value)
}

// 只要索引
for index := range arr {
    fmt.Println(index)
}

// 只要值
for _, value := range arr {
    fmt.Println(value)
}
```

**遍历字符串**
```go
str := "Hello世界"
for index, char := range str {
    fmt.Printf("%d: %c\n", index, char)
}
// 注意：索引不连续（中文占多个字节）
```

**遍历map**
```go
m := map[string]int{"a": 1, "b": 2}

// 遍历key和value
for key, value := range m {
    fmt.Printf("%s: %d\n", key, value)
}

// 只遍历key
for key := range m {
    fmt.Println(key)
}
```

#### break和continue
```go
// break: 跳出循环
for i := 0; i < 10; i++ {
    if i == 5 {
        break
    }
}

// continue: 跳过当前迭代
for i := 0; i < 10; i++ {
    if i%2 == 0 {
        continue
    }
    fmt.Println(i)  // 只打印奇数
}
```

#### 标签（跳出多层循环）
```go
outer:
for i := 0; i < 3; i++ {
    for j := 0; j < 3; j++ {
        if i == 1 && j == 1 {
            break outer  // 跳出外层循环
        }
        fmt.Printf("(%d,%d) ", i, j)
    }
}
```

---

## Day 4-5: 函数

### 1. 函数定义

```go
// 基本函数
func add(a, b int) int {
    return a + b
}

// 多个参数类型相同可以简写
func multiply(a, b int) int {
    return a * b
}

// 无返回值
func printHello() {
    fmt.Println("Hello")
}
```

### 2. 多返回值（Go特色）

```go
// 返回多个值
func divide(a, b int) (int, int) {
    quotient := a / b
    remainder := a % b
    return quotient, remainder
}

// 使用
q, r := divide(10, 3)
fmt.Printf("商: %d, 余数: %d\n", q, r)

// 忽略某个返回值
result, _ := divide(10, 3)
```

#### 命名返回值
```go
func divide(a, b int) (quotient, remainder int) {
    quotient = a / b
    remainder = a % b
    return  // 自动返回命名的变量
}
```

### 3. 错误处理

Go不使用异常（try-catch），而是返回error。

```go
func safeDivide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("除数不能为0")
    }
    return a / b, nil
}

// 调用
result, err := safeDivide(10, 2)
if err != nil {
    fmt.Println("错误:", err)
    return
}
fmt.Println("结果:", result)
```

#### 标准错误处理模式

```go
// 1. 立即检查错误
result, err := doSomething()
if err != nil {
    // 处理错误
    return err
}
// 使用result

// 2. 检查并返回
if err := doSomething(); err != nil {
    return err
}
```

#### 关键要点

1. **error是接口类型**，`nil`表示无错误
2. **检查error是否为nil**，而不是检查结果值
3. **error作为最后一个返回值**

```go
// ✅ 正确
func doSomething() (result string, err error) { }

// ❌ 不推荐
func doSomething() (err error, result string) { }
```

### 4. defer和recover

#### defer延迟执行
```go
func example() {
    defer fmt.Println("3. 最后执行")
    fmt.Println("1. 第一")
    fmt.Println("2. 第二")
}
// 输出: 1, 2, 3

// 多个defer按LIFO（后进先出）顺序执行
defer fmt.Println("1")  // 最后执行
defer fmt.Println("2")  // 倒数第二
defer fmt.Println("3")  // 最先执行
```

#### 常用场景
```go
// 资源清理
file, err := os.Open("file.txt")
if err != nil {
    return err
}
defer file.Close()  // 函数结束时自动关闭

// 解锁
mu.Lock()
defer mu.Unlock()
```

#### panic和recover
```go
func safeFunction() {
    defer func() {
        if r := recover(); r != nil {
            fmt.Println("捕获panic:", r)
        }
    }()
    
    panic("出错了")  // 触发panic
}
```

#### panic vs error

| 场景 | 使用 error | 使用 panic |
|------|-----------|-----------|
| **预期错误** | ✅ | ❌ |
| **业务逻辑错误** | ✅ | ❌ |
| **编程错误** | ❌ | ✅ |
| **不可恢复错误** | ❌ | ✅ |

### 5. 可变参数

```go
func sum(numbers ...int) int {
    total := 0
    for _, num := range numbers {
        total += num
    }
    return total
}

// 调用
sum(1, 2, 3)
sum(1, 2, 3, 4, 5)

// 展开切片
nums := []int{1, 2, 3}
sum(nums...)
```

### 6. 匿名函数和闭包

#### 匿名函数
```go
// 定义并立即调用
result := func(a, b int) int {
    return a + b
}(5, 3)

// 赋值给变量
add := func(a, b int) int {
    return a + b
}
result := add(5, 3)
```

#### 闭包
```go
func makeCounter() func() int {
    count := 0  // 被闭包捕获
    return func() int {
        count++
        return count
    }
}

counter := makeCounter()
fmt.Println(counter())  // 1
fmt.Println(counter())  // 2
fmt.Println(counter())  // 3
```

### 7. 函数作为参数和返回值

```go
// 函数作为参数
func calculate(a, b int, op func(int, int) int) int {
    return op(a, b)
}

result := calculate(10, 5, func(x, y int) int {
    return x + y
})

// 函数作为返回值
func makeAdder(x int) func(int) int {
    return func(y int) int {
        return x + y
    }
}

add10 := makeAdder(10)
result := add10(5)  // 15
```

---

## Day 6-7: 数据结构

### 1. 数组

#### 定义和创建
```go
// 声明
var arr1 [5]int  // [0 0 0 0 0]

// 初始化
arr2 := [3]int{1, 2, 3}

// 自动推断长度
arr3 := [...]int{1, 2, 3, 4, 5}

// 指定索引初始化
arr4 := [5]int{0: 100, 4: 500}
```

#### 基本操作
```go
// 访问
arr := [5]int{10, 20, 30, 40, 50}
first := arr[0]   // 10

// 修改
arr[0] = 100

// 长度
length := len(arr)  // 5

// 遍历
for i := 0; i < len(arr); i++ {
    fmt.Println(arr[i])
}

for index, value := range arr {
    fmt.Printf("[%d]=%d\n", index, value)
}
```

#### 数组的重要特点

1. **长度是类型的一部分**
```go
var a [3]int
var b [5]int
// a = b  // ❌ 编译错误：类型不同
```

2. **数组是值类型**
```go
arr1 := [3]int{1, 2, 3}
arr2 := arr1  // 拷贝整个数组
arr2[0] = 100  // 不影响arr1
```

### 2. 切片（Slice）

切片是动态数组，Go中最常用的数据结构。

#### 定义和创建
```go
// 声明（nil切片）
var s1 []int

// 字面量
s2 := []int{1, 2, 3}

// make创建
s3 := make([]int, 5)       // 长度5，容量5
s4 := make([]int, 3, 10)   // 长度3，容量10

// 从数组创建
arr := [5]int{1, 2, 3, 4, 5}
s5 := arr[1:4]  // [2 3 4]
```

#### 切片的三要素

```go
s := make([]int, 3, 5)
len(s)  // 3 (长度：元素个数)
cap(s)  // 5 (容量：底层数组大小)
```

#### append操作
```go
s := []int{1, 2, 3}

// 追加单个元素
s = append(s, 4)

// 追加多个元素
s = append(s, 5, 6, 7)

// 追加另一个切片
more := []int{8, 9}
s = append(s, more...)
```

**重要：append必须接收返回值！**

#### 切片操作
```go
s := []int{0, 1, 2, 3, 4, 5}

s[2:5]   // [2 3 4]   从索引2到4
s[:3]    // [0 1 2]   从开始到2
s[3:]    // [3 4 5]   从索引3到结尾
s[:]     // [0 1 2 3 4 5]  完整切片
```

#### copy函数
```go
// 深拷贝
src := []int{1, 2, 3}
dst := make([]int, len(src))
copy(dst, src)

dst[0] = 100  // 不影响src
```

#### 切片是引用类型
```go
s1 := []int{1, 2, 3}
s2 := s1  // 共享底层数组

s2[0] = 100
fmt.Println(s1)  // [100 2 3] 被影响
```

#### nil切片 vs 空切片
```go
var nilSlice []int           // nil
emptySlice := []int{}        // 非nil
makeSlice := make([]int, 0)  // 非nil

nilSlice == nil    // true
emptySlice == nil  // false

// 都可以append
nilSlice = append(nilSlice, 1)
```

#### 常见操作

**删除元素**
```go
func remove(s []int, i int) []int {
    return append(s[:i], s[i+1:]...)
}
```

**插入元素**
```go
func insert(s []int, i int, value int) []int {
    s = append(s, 0)
    copy(s[i+1:], s[i:])
    s[i] = value
    return s
}
```

### 3. 映射（Map）

Map是键值对的无序集合。

#### 定义和创建
```go
// 声明（nil map，不能写入）
var m1 map[string]int

// make创建
m2 := make(map[string]int)

// 字面量
m3 := map[string]int{
    "apple":  5,
    "banana": 3,
}

// 预分配容量
m4 := make(map[string]int, 100)
```

#### 基本操作
```go
m := make(map[string]int)

// 添加/修改
m["apple"] = 5
m["banana"] = 3

// 访问
value := m["apple"]  // 5

// 访问不存在的key（返回零值）
value2 := m["orange"]  // 0

// 检查key是否存在（重要！）
if value, exists := m["apple"]; exists {
    fmt.Println("存在:", value)
}

// 删除
delete(m, "apple")

// 长度
length := len(m)
```

#### 遍历
```go
m := map[string]int{"a": 1, "b": 2, "c": 3}

// 遍历key和value
for key, value := range m {
    fmt.Printf("%s: %d\n", key, value)
}

// 只遍历key
for key := range m {
    fmt.Println(key)
}
```

#### Map的特点

1. **无序**：每次遍历顺序可能不同
2. **引用类型**：赋值共享底层数据
3. **key必须可比较**：int, string, float, bool, 指针, 数组, 结构体

#### nil map vs 空map
```go
var nilMap map[string]int        // nil
emptyMap := make(map[string]int) // 非nil

nilMap == nil    // true
emptyMap == nil  // false

// nil map可以读，不能写
value := nilMap["key"]  // ✅ 安全
// nilMap["key"] = 1    // ❌ panic!

// 空map可以读写
emptyMap["key"] = 1  // ✅ 正确
```

#### 有序遍历
```go
m := map[string]int{"dog": 3, "cat": 2, "bird": 5}

// 提取key并排序
keys := make([]string, 0, len(m))
for k := range m {
    keys = append(keys, k)
}
sort.Strings(keys)

// 按顺序遍历
for _, k := range keys {
    fmt.Printf("%s: %d\n", k, m[k])
}
```

---

## Day 8-9: 面向对象

Go没有类，使用struct和接口实现面向对象。

### 1. 结构体（Struct）

#### 定义和创建
```go
// 定义结构体（包级别）
type Person struct {
    Name string
    Age  int
}

// 创建实例
p1 := Person{Name: "张三", Age: 25}
p2 := Person{"李四", 30}  // 按顺序赋值
var p3 Person              // 零值初始化
p4 := &Person{Name: "王五", Age: 35}  // 指针
```

#### 访问字段
```go
p := Person{Name: "张三", Age: 25}

// 访问
name := p.Name

// 修改
p.Age = 26

// 指针也可以直接访问（自动解引用）
ptr := &p
ptr.Age = 27  // Go自动转换为 (*ptr).Age
```

### 2. 方法

方法是绑定到类型的函数。

#### 定义方法
```go
type Person struct {
    Name string
    Age  int
}

// 值接收者（不修改接收者）
func (p Person) SayHello() {
    fmt.Printf("Hello, I'm %s\n", p.Name)
}

// 指针接收者（可以修改接收者）
func (p *Person) SetAge(age int) {
    p.Age = age
}
```

#### 函数 vs 方法

```go
// 函数（独立）
func NewPerson(name string) *Person {
    return &Person{Name: name}
}

// 方法（绑定到类型）
func (p *Person) SayHello() {
    fmt.Println(p.Name)
}

// 使用
person := NewPerson("张三")  // 调用函数
person.SayHello()            // 调用方法
```

#### 值接收者 vs 指针接收者

| 接收者类型 | 使用场景 |
|-----------|---------|
| **值接收者** | 不修改接收者、接收者很小 |
| **指针接收者** | 需要修改接收者、接收者很大 |

```go
type Person struct {
    Name string
}

// 值接收者
func (p Person) GetName() string {
    return p.Name  // 只读
}

// 指针接收者
func (p *Person) SetName(name string) {
    p.Name = name  // 修改
}
```

### 3. 封装

通过大小写控制可见性。

```go
type Account struct {
    Owner   string  // 公开（首字母大写）
    balance float64 // 私有（首字母小写）
}

// 公开方法访问私有字段
func (a *Account) GetBalance() float64 {
    return a.balance
}

func (a *Account) Deposit(amount float64) {
    a.balance += amount
}
```

### 4. 构造函数

Go没有构造函数，使用New函数模拟。

```go
type Person struct {
    Name string
    Age  int
}

// 构造函数
func NewPerson(name string, age int) *Person {
    return &Person{
        Name: name,
        Age:  age,
    }
}

// 使用
p := NewPerson("张三", 25)
```

#### 选项模式（高级）
```go
type Config struct {
    Host string
    Port int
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

func NewConfig(opts ...Option) *Config {
    c := &Config{
        Host: "localhost",
        Port: 8080,
    }
    for _, opt := range opts {
        opt(c)
    }
    return c
}

// 使用
config := NewConfig(
    WithHost("192.168.1.1"),
    WithPort(9090),
)
```

### 5. 组合（替代继承）

Go没有继承，使用组合（嵌入）。

```go
// 基础类型
type Person struct {
    Name string
    Age  int
}

func (p Person) SayHello() {
    fmt.Println("Hello", p.Name)
}

// 组合：嵌入Person
type Teacher struct {
    Person         // 嵌入
    Subject string
}

func (t Teacher) Teach() {
    fmt.Println(t.Name, "教", t.Subject)
}

// 使用
t := Teacher{
    Person: Person{Name: "李老师", Age: 35},
    Subject: "数学",
}
t.SayHello()  // 可以调用Person的方法
t.Teach()     // 自己的方法
```

### 6. 接口

接口定义行为，隐式实现。

#### 定义和实现
```go
// 定义接口
type Animal interface {
    Speak()
    Move()
}

// Dog实现Animal接口（隐式）
type Dog struct {
    Name string
}

func (d Dog) Speak() {
    fmt.Println("汪汪汪")
}

func (d Dog) Move() {
    fmt.Println("奔跑")
}

// 使用
var animal Animal = Dog{Name: "旺财"}
animal.Speak()
animal.Move()
```

#### 多态
```go
animals := []Animal{
    Dog{Name: "小黑"},
    Cat{Name: "小白"},
}

for _, a := range animals {
    a.Speak()  // 多态调用
}
```

#### 空接口
```go
// interface{} 可以表示任意类型
func printAnything(v interface{}) {
    fmt.Println(v)
}

printAnything("hello")
printAnything(123)
printAnything(true)
```

#### 类型断言
```go
var i interface{} = "hello"

// 方式1: 直接断言
str := i.(string)

// 方式2: 安全断言（推荐）
if str, ok := i.(string); ok {
    fmt.Println("是字符串:", str)
}

// 方式3: 类型switch
switch v := i.(type) {
case string:
    fmt.Println("字符串:", v)
case int:
    fmt.Println("整数:", v)
default:
    fmt.Println("其他类型")
}
```

---

## Go vs Java 核心差异

### 语法差异

| 特性 | Go | Java |
|------|----|----|
| **包管理** | `package` | `package` |
| **导入** | `import "fmt"` | `import java.util.*` |
| **变量声明** | `name string` | `String name` |
| **类型推导** | `:=` | `var` (Java 10+) |
| **常量** | `const` | `final` |
| **可见性** | 大小写 | `public/private` |

### 面向对象差异

| 特性 | Go | Java |
|------|----|----|
| **类** | `struct` | `class` |
| **继承** | 组合（嵌入） | `extends` |
| **接口** | 隐式实现 | `implements` |
| **多态** | 接口 | 继承+接口 |
| **构造函数** | `New函数` | `constructor` |
| **方法重载** | ❌ 不支持 | ✅ 支持 |

### 错误处理差异

| 特性 | Go | Java |
|------|----|----|
| **异常** | ❌ 无 | ✅ `try-catch` |
| **错误返回** | ✅ `(result, error)` | ❌ |
| **panic** | ✅ （少用） | - |
| **defer** | ✅ | ❌ (用`finally`) |

### 数据结构差异

| Go | Java等价 |
|----|---------|
| 数组 `[5]int` | `int[]` |
| 切片 `[]int` | `ArrayList<Integer>` |
| 映射 `map[K]V` | `HashMap<K,V>` |

### 并发差异

| 特性 | Go | Java |
|------|----|----|
| **轻量级线程** | `goroutine` | `Thread` |
| **通信** | `channel` | `Queue` |
| **并发模型** | CSP | 共享内存 |

---

## 最佳实践总结

### 1. 变量命名
- 使用驼峰命名法
- 首字母大写表示导出（public）
- 首字母小写表示未导出（private）

### 2. 错误处理
```go
// ✅ 推荐
result, err := doSomething()
if err != nil {
    return err
}

// ❌ 不推荐
result, _ := doSomething()  // 忽略错误
```

### 3. 资源清理
```go
file, err := os.Open("file.txt")
if err != nil {
    return err
}
defer file.Close()  // 使用defer
```

### 4. 切片预分配
```go
// ✅ 推荐（已知大小）
s := make([]int, 0, 1000)

// ❌ 不推荐（频繁扩容）
var s []int
```

### 5. 接口设计
- 保持接口小而精
- 在使用方定义接口
- 优先使用组合而非继承

### 6. 并发安全
- Map并发不安全，使用`sync.Map`或加锁
- 使用channel进行goroutine通信

---

## 学习资源

### 官方资源
- [Go官方文档](https://golang.org/doc/)
- [Go Tour](https://tour.golang.org/)
- [Effective Go](https://golang.org/doc/effective_go.html)

### 推荐书籍
- 《Go语言圣经》
- 《Go语言实战》
- 《Go Web编程》

### 练习项目
1. 命令行工具
2. Web API服务
3. 并发爬虫
4. 数据库应用

---

## 快速参考

### 常用命令
```bash
go run main.go      # 运行程序
go build           # 编译
go test            # 测试
go mod init        # 初始化模块
go mod tidy        # 整理依赖
go fmt             # 格式化代码
```

### 常用包
```go
import (
    "fmt"          // 格式化I/O
    "strings"      // 字符串处理
    "strconv"      // 类型转换
    "errors"       // 错误处理
    "time"         // 时间
    "os"           // 操作系统
    "io"           // I/O操作
    "net/http"     // HTTP
    "encoding/json" // JSON
)
```

---

**恭喜你完成Go语言10天速成！继续实践，多写代码，你会越来越熟练。加油！** 🚀
