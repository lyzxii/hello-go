# fmt.Printf 格式化占位符速查

## 快速回答你的问题

```go
fmt.Printf("isValid 默认值: %v (类型: %T)\n", isValid, isValid)
```

- **%v** = **Value（值）** - 打印变量的**默认格式的值**
- **%T** = **Type（类型）** - 打印变量的**类型**

### 示例

```go
isValid := true

fmt.Printf("%v\n", isValid)        // 输出: true
fmt.Printf("%T\n", isValid)        // 输出: bool
fmt.Printf("%v %T\n", isValid, isValid)  // 输出: true bool
```

---

## 常用占位符分类

### 🔥 最常用（必须掌握）

| 占位符 | 含义 | 示例 | 输出 |
|--------|------|------|------|
| `%v` | 值（默认格式） | `fmt.Printf("%v", 42)` | `42` |
| `%T` | 类型 | `fmt.Printf("%T", 42)` | `int` |
| `%d` | 十进制整数 | `fmt.Printf("%d", 42)` | `42` |
| `%s` | 字符串 | `fmt.Printf("%s", "Go")` | `Go` |
| `%f` | 浮点数 | `fmt.Printf("%f", 3.14)` | `3.140000` |
| `%.2f` | 保留2位小数 | `fmt.Printf("%.2f", 3.14159)` | `3.14` |

### 📊 通用占位符

```go
type Person struct {
    Name string
    Age  int
}
p := Person{"张三", 30}

fmt.Printf("%v\n", p)    // 输出: {张三 30}
fmt.Printf("%+v\n", p)   // 输出: {Name:张三 Age:30}
fmt.Printf("%#v\n", p)   // 输出: main.Person{Name:"张三", Age:30}
fmt.Printf("%T\n", p)    // 输出: main.Person
```

| 占位符 | 说明 |
|--------|------|
| `%v` | 默认格式 |
| `%+v` | 添加字段名（结构体） |
| `%#v` | Go语法表示（带类型） |
| `%T` | 类型 |

### 🔢 整数

```go
num := 42

fmt.Printf("%d\n", num)    // 42 (十进制)
fmt.Printf("%b\n", num)    // 101010 (二进制)
fmt.Printf("%o\n", num)    // 52 (八进制)
fmt.Printf("%x\n", num)    // 2a (十六进制)
fmt.Printf("%X\n", num)    // 2A (十六进制大写)
fmt.Printf("%c\n", 65)     // A (Unicode字符)
```

### 📈 浮点数

```go
pi := 3.141592653589793

fmt.Printf("%f\n", pi)      // 3.141593 (默认6位小数)
fmt.Printf("%.2f\n", pi)    // 3.14 (2位小数)
fmt.Printf("%.4f\n", pi)    // 3.1416 (4位小数)
fmt.Printf("%e\n", pi)      // 3.141593e+00 (科学计数法)
fmt.Printf("%g\n", pi)      // 3.141592653589793 (自动选择)
```

### 📝 字符串

```go
str := "Hello Go"

fmt.Printf("%s\n", str)     // Hello Go
fmt.Printf("%q\n", str)     // "Hello Go" (带引号)
fmt.Printf("%x\n", str)     // 48656c6c6f20476f (十六进制)
```

### ✅ 布尔值

```go
isValid := true

fmt.Printf("%t\n", isValid)  // true
fmt.Printf("%v\n", isValid)  // true (也可以用%v)
```

### 👉 指针

```go
num := 42
ptr := &num

fmt.Printf("%p\n", ptr)      // 0xc000012088 (内存地址)
fmt.Printf("%v\n", ptr)      // 0xc000012088
```

---

## 宽度和对齐

### 整数对齐

```go
num := 42

fmt.Printf("|%d|\n", num)       // |42|
fmt.Printf("|%5d|\n", num)      // |   42| (右对齐，宽度5)
fmt.Printf("|%-5d|\n", num)     // |42   | (左对齐，宽度5)
fmt.Printf("|%05d|\n", num)     // |00042| (前导0，宽度5)
```

### 浮点数格式化

```go
pi := 3.141592653589793

fmt.Printf("%.2f\n", pi)        // 3.14 (2位小数)
fmt.Printf("%8.2f\n", pi)       // "    3.14" (总宽度8，小数2位)
fmt.Printf("%-8.2f\n", pi)      // "3.14    " (左对齐)
```

### 字符串对齐

```go
name := "Go"

fmt.Printf("|%s|\n", name)      // |Go|
fmt.Printf("|%10s|\n", name)    // |        Go| (右对齐)
fmt.Printf("|%-10s|\n", name)   // |Go        | (左对齐)
```

---

## 特殊占位符

```go
// %% - 打印百分号本身
fmt.Printf("完成度: 85%%\n")              // 完成度: 85%
fmt.Printf("完成度: %.2f%%\n", 85.5)     // 完成度: 85.50%
```

---

## 实用技巧

### 1. 调试时打印变量

```go
// 同时打印值和类型（最常用的调试技巧）
fmt.Printf("变量: %v (类型: %T)\n", variable, variable)

// 示例
num := 42
fmt.Printf("num: %v (类型: %T)\n", num, num)
// 输出: num: 42 (类型: int)
```

### 2. 打印结构体

```go
type User struct {
    Name string
    Age  int
}
user := User{"张三", 30}

fmt.Printf("%v\n", user)     // {张三 30}
fmt.Printf("%+v\n", user)    // {Name:张三 Age:30} ← 推荐
fmt.Printf("%#v\n", user)    // main.User{Name:"张三", Age:30}
```

### 3. 格式化表格

```go
fmt.Printf("%-15s %5s %8s\n", "Name", "Age", "Score")
fmt.Printf("%-15s %5d %8.2f\n", "张三", 25, 98.5)
fmt.Printf("%-15s %5d %8.2f\n", "李四", 30, 87.3)

// 输出:
// Name            Age    Score
// 张三              25    98.50
// 李四              30    87.30
```

### 4. 条件调试

```go
debug := true
if debug {
    fmt.Printf("[DEBUG] 变量值: %v, 类型: %T\n", variable, variable)
}
```

---

## Go vs Java 对比

### Java

```java
String name = "张三";
int age = 25;
double score = 98.5;

// Java的printf
System.out.printf("姓名: %s, 年龄: %d, 分数: %.2f\n", name, age, score);
```

### Go

```go
name := "张三"
age := 25
score := 98.5

// Go的Printf
fmt.Printf("姓名: %s, 年龄: %d, 分数: %.2f\n", name, age, score)

// Go特有: %v 万能占位符
fmt.Printf("姓名: %v, 年龄: %v, 分数: %v\n", name, age, score)

// Go特有: %T 打印类型
fmt.Printf("类型: %T, %T, %T\n", name, age, score)
// 输出: 类型: string, int, float64
```

**主要区别：**
- Go有`%v`（万能占位符）和`%T`（打印类型）
- Go没有Java的`%n`（换行符）
- Go的格式化更简洁

---

## 完整速查表

| 占位符 | 说明 | 示例输出 |
|--------|------|----------|
| **通用** |
| `%v` | 默认格式 | `42`, `"hello"`, `{张三 30}` |
| `%+v` | 结构体带字段名 | `{Name:张三 Age:30}` |
| `%#v` | Go语法表示 | `main.Person{Name:"张三"}` |
| `%T` | 类型 | `int`, `string`, `main.Person` |
| `%%` | 百分号本身 | `%` |
| **布尔** |
| `%t` | true/false | `true` |
| **整数** |
| `%d` | 十进制 | `42` |
| `%b` | 二进制 | `101010` |
| `%o` | 八进制 | `52` |
| `%x` | 十六进制（小写） | `2a` |
| `%X` | 十六进制（大写） | `2A` |
| `%c` | Unicode字符 | `A` |
| `%U` | Unicode格式 | `U+4E2D` |
| **浮点** |
| `%f` | 浮点数 | `3.141593` |
| `%.2f` | 2位小数 | `3.14` |
| `%e` | 科学计数法 | `3.14e+00` |
| `%g` | 自动选择 | `3.14159` |
| **字符串** |
| `%s` | 字符串 | `Hello` |
| `%q` | 带引号 | `"Hello"` |
| **指针** |
| `%p` | 内存地址 | `0xc000012088` |
| **宽度** |
| `%5d` | 右对齐宽度5 | `   42` |
| `%-5d` | 左对齐宽度5 | `42   ` |
| `%05d` | 前导0宽度5 | `00042` |

---

## 记忆技巧

| 占位符 | 助记 |
|--------|------|
| `%v` | **V**alue（值） |
| `%T` | **T**ype（类型） |
| `%d` | **D**ecimal（十进制） |
| `%f` | **F**loat（浮点） |
| `%s` | **S**tring（字符串） |
| `%t` | **T**rue/False（布尔） |
| `%p` | **P**ointer（指针） |
| `%b` | **B**inary（二进制） |
| `%x` | He**X**（十六进制） |
| `%c` | **C**haracter（字符） |

---

## 总结

1. **%v** 是最常用的占位符，适用于任何类型
2. **%T** 用于调试时查看变量类型
3. **%d** 用于整数，**%.2f** 用于保留小数
4. 调试技巧：`fmt.Printf("%v (%T)\n", var, var)` 同时打印值和类型

**运行示例代码：**
```bash
go run /Users/yanpeidong/goland/hello-go/com.hello.go/fmt_format_verbs.go
```
