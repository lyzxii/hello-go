package main

import (
	"fmt"
	"math"
	"math/rand"
	"time"
	
	// 别名导入
	f "fmt"
	
	// 点导入（不推荐，会污染命名空间）
	// . "fmt"
	
	// 匿名导入（只执行包的init函数）
	_ "image/png"
)

/*
Go包管理基础

一、包的概念（Package）
1. 包是Go代码组织的基本单位
2. 每个.go文件必须属于一个包
3. 同一目录下的所有.go文件必须属于同一个包
4. 包名通常与目录名一致（但不强制）

对比Java：
- Go的package ≈ Java的package
- 但Go的包是目录级别的，不是文件级别的
- Java: com.example.project.User
- Go: example.com/project/user

二、特殊的包
1. main包：
   - 可执行程序的入口
   - 必须包含main()函数
   
2. 内置包（builtin）：
   - 无需导入即可使用
   - 如：len、cap、append、make、new等

三、包的导入（import）
*/

// 示例1: 标准库的使用
func demonstrateStandardLibrary() {
	fmt.Println("\n=== 示例1: 标准库使用 ===")
	
	// 使用fmt包
	fmt.Println("这是fmt包的Println函数")
	
	// 使用math包
	result := math.Sqrt(16)
	fmt.Printf("16的平方根是: %.2f\n", result)
	
	// 使用别名
	f.Println("使用别名f代替fmt")
	
	// 使用time包
	now := time.Now()
	fmt.Printf("当前时间: %v\n", now.Format("2006-01-02 15:04:05"))
}

// 示例2: 包的多种导入方式
func demonstrateImportTypes() {
	fmt.Println("\n=== 示例2: 包的导入方式 ===")
	
	/*
	1. 普通导入
	   import "fmt"
	   使用: fmt.Println()
	   
	2. 批量导入
	   import (
	       "fmt"
	       "time"
	   )
	   
	3. 别名导入
	   import f "fmt"
	   使用: f.Println()
	   场景: 避免包名冲突
	   
	4. 点导入（不推荐）
	   import . "fmt"
	   使用: Println() // 直接使用，无需包名前缀
	   问题: 污染命名空间，难以追踪函数来源
	   
	5. 匿名导入（下划线导入）
	   import _ "image/png"
	   作用: 只执行包的init函数，不使用包内容
	   场景: 数据库驱动、图片格式注册
	*/
	
	fmt.Println("导入方式详见代码注释")
}

// 示例3: 标准库常用包
func demonstrateCommonPackages() {
	fmt.Println("\n=== 示例3: 常用标准库 ===")
	
	// 1. fmt: 格式化I/O
	fmt.Println("1. fmt包: 输入输出")
	
	// 2. strings: 字符串处理
	// import "strings"
	// strings.Contains(), strings.Split()
	
	// 3. time: 时间处理
	fmt.Println("2. time包: 时间处理")
	time.Sleep(100 * time.Millisecond)
	
	// 4. math: 数学运算
	fmt.Printf("3. math包: π的值 = %.2f\n", math.Pi)
	
	// 5. math/rand: 随机数
	rand.Seed(time.Now().UnixNano())
	fmt.Printf("4. math/rand包: 随机数 = %d\n", rand.Intn(100))
}

/*
四、包的可见性（Visibility）

Go使用大小写来控制可见性（而不是public/private关键字）

1. 大写字母开头: 导出（Public）
   - 可以被其他包访问
   - 例: fmt.Println, math.Pi
   
2. 小写字母开头: 未导出（Private）
   - 只能在包内访问
   - 例: fmt包内的buffer变量

对比Java:
Java: public/protected/private关键字
Go: 首字母大小写
*/

// 导出的函数（其他包可以访问）
func PublicFunction() {
	fmt.Println("这是一个导出的函数")
}

// 导出的结构体
type PublicStruct struct {
	Name string      // 导出字段
	age  int         // 未导出字段（只能包内访问）
}

// 未导出的函数（只能包内访问）
func privateFunction() {
	fmt.Println("这是一个未导出的函数")
}

// 示例4: 可见性演示
func demonstrateVisibility() {
	fmt.Println("\n=== 示例4: 可见性 ===")
	
	// 可以使用fmt.Println（首字母大写，导出的）
	fmt.Println("可以使用")
	
	// 不能使用fmt.newPrinter（首字母小写，未导出）
	// fmt.newPrinter() // 编译错误
	
	// 本包内可以调用私有函数
	privateFunction()
	
	fmt.Println("可见性规则:")
	fmt.Println("- 大写开头: 导出（Public）")
	fmt.Println("- 小写开头: 未导出（Private）")
}

/*
五、init函数

特点:
1. 每个包可以有多个init函数
2. init函数没有参数和返回值
3. 不能被手动调用
4. 在main函数之前自动执行

执行顺序:
1. 导入的包的全局变量初始化
2. 导入的包的init函数
3. 当前包的全局变量初始化
4. 当前包的init函数
5. main函数（如果是main包）

对比Java:
类似于Java的静态初始化块 static { }
*/

var globalVar = initGlobalVar()

func initGlobalVar() int {
	fmt.Println("全局变量初始化")
	return 100
}

func init() {
	fmt.Println("init函数1执行")
}

func init() {
	fmt.Println("init函数2执行")
}

// 示例5: init函数演示
func demonstrateInit() {
	fmt.Println("\n=== 示例5: init函数 ===")
	fmt.Printf("全局变量的值: %d\n", globalVar)
	
	fmt.Println("\n执行顺序:")
	fmt.Println("1. 全局变量初始化")
	fmt.Println("2. init函数1")
	fmt.Println("3. init函数2")
	fmt.Println("4. main函数")
}

/*
六、包的命名规范

1. 包名:
   - 全小写
   - 简短、清晰
   - 不使用下划线或驼峰
   - 通常为单个单词
   
   好的命名: time, http, json, user
   不好的命名: timeUtils, http_client, JSON

2. 避免:
   - 不要使用常见词: util, common, base
   - 不要使用复数: users → user
   - 包名应该描述功能，不是类型

对比Java:
Java包名: com.company.project.module
Go包名: 通常只有最后一级，如 module
*/

func demonstrateNamingConvention() {
	fmt.Println("\n=== 示例6: 包命名规范 ===")
	
	fmt.Println("好的包名:")
	fmt.Println("- fmt (格式化)")
	fmt.Println("- http (HTTP功能)")
	fmt.Println("- json (JSON处理)")
	fmt.Println("- user (用户相关)")
	
	fmt.Println("\n不好的包名:")
	fmt.Println("- util (太通用)")
	fmt.Println("- common (没有明确含义)")
	fmt.Println("- users (不要用复数)")
}

/*
七、标准库包分类

1. 格式化和I/O:
   fmt, io, bufio, log

2. 字符串和文本:
   strings, strconv, unicode, regexp

3. 数学和数字:
   math, math/rand, math/big

4. 时间:
   time

5. 文件和路径:
   os, path, path/filepath, io/ioutil

6. 网络:
   net, net/http, net/url

7. 编码:
   encoding/json, encoding/xml, encoding/base64

8. 数据库:
   database/sql

9. 测试:
   testing

10. 并发:
    sync, context

11. 反射:
    reflect

12. 其他:
    errors, sort, flag
*/

func demonstrateStandardLibraryCategories() {
	fmt.Println("\n=== 示例7: 标准库分类 ===")
	fmt.Println("详见代码注释")
}

func main() {
	fmt.Println("=== Go包管理基础教程 ===")
	
	// 运行各个示例
	demonstrateStandardLibrary()
	demonstrateImportTypes()
	demonstrateCommonPackages()
	demonstrateVisibility()
	demonstrateInit()
	demonstrateNamingConvention()
	demonstrateStandardLibraryCategories()
	
	fmt.Println("\n=== 总结 ===")
	fmt.Println("1. 包是Go代码组织的基本单位")
	fmt.Println("2. 使用大小写控制可见性（非关键字）")
	fmt.Println("3. init函数在main之前自动执行")
	fmt.Println("4. 包名应简短、清晰、小写")
	fmt.Println("5. 熟悉标准库是高效开发的关键")
}
