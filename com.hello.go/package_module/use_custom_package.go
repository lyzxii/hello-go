package main

import (
	"fmt"
	
	// 导入自定义包
	// 注意: 实际使用时，包路径应该是完整的模块路径
	// 例如: "github.com/user/project/mypackage/user"
	// 这里使用相对路径仅作演示
	"example.com/hello-go/mypackage/user"
	"example.com/hello-go/mypackage/utils"
)

/*
使用自定义包

项目结构:
mypackage/
├── user/
│   └── user.go
├── utils/
│   ├── string_utils.go
│   └── math_utils.go
└── main.go

导入路径:
- 如果使用了go modules，导入路径是: 模块名/包路径
- 例如: github.com/username/project/mypackage/user

对比Java:
Java: import com.example.project.User;
Go: import "github.com/username/project/user"
*/

func demonstrateUserPackage() {
	fmt.Println("=== 示例1: 使用user包 ===\n")
	
	// 1. 创建用户（使用工厂函数）
	user1 := user.NewUser("张三", "zhangsan@example.com", "password123")
	fmt.Printf("创建用户: %s\n", user1)
	
	// 2. 访问导出字段
	fmt.Printf("用户ID: %d\n", user1.ID)
	fmt.Printf("用户名: %s\n", user1.Name)
	fmt.Printf("邮箱: %s\n", user1.Email)
	
	// 3. 不能直接访问私有字段
	// fmt.Println(user1.password) // 编译错误: user1.password未定义
	
	// 4. 通过方法访问私有字段
	fmt.Printf("密码（通过方法）: %s\n", user1.GetPassword())
	
	// 5. 修改密码
	err := user1.SetPassword("newpass123")
	if err != nil {
		fmt.Printf("修改密码失败: %v\n", err)
	} else {
		fmt.Println("密码修改成功")
	}
	
	// 6. 验证用户
	err = user1.Validate()
	if err != nil {
		fmt.Printf("验证失败: %v\n", err)
	} else {
		fmt.Println("用户信息有效")
	}
	
	fmt.Println()
}

func demonstrateUserDatabase() {
	fmt.Println("=== 示例2: 用户数据库操作 ===\n")
	
	// 创建多个用户
	user.NewUser("李四", "lisi@example.com", "pass456")
	user.NewUser("王五", "wangwu@example.com", "pass789")
	
	// 查询用户数量
	fmt.Printf("当前用户数: %d\n", user.Count())
	
	// 根据ID查找
	foundUser, err := user.FindByID(1)
	if err != nil {
		fmt.Printf("查找失败: %v\n", err)
	} else {
		fmt.Printf("找到用户: %s\n", foundUser)
	}
	
	// 查找所有用户
	allUsers := user.FindAll()
	fmt.Println("\n所有用户:")
	for _, u := range allUsers {
		fmt.Printf("  - %s\n", u)
	}
	
	// 删除用户
	err = user.Delete(2)
	if err != nil {
		fmt.Printf("删除失败: %v\n", err)
	} else {
		fmt.Printf("用户2已删除，剩余用户数: %d\n", user.Count())
	}
	
	fmt.Println()
}

func demonstrateUtilsPackage() {
	fmt.Println("=== 示例3: 使用utils包 ===\n")
	
	// 1. 使用StringUtils
	strUtils := utils.StringUtils{}
	
	text := "Hello Go"
	fmt.Printf("原文: %s\n", text)
	fmt.Printf("大写: %s\n", strUtils.ToUpper(text))
	fmt.Printf("小写: %s\n", strUtils.ToLower(text))
	fmt.Printf("反转: %s\n", strUtils.Reverse(text))
	
	// 2. 使用包级函数
	words := []string{"Go", "is", "awesome"}
	joined := utils.Join(words, " ")
	fmt.Printf("\n连接字符串: %s\n", joined)
	fmt.Printf("是否包含'awesome': %v\n", utils.Contains(joined, "awesome"))
	
	// 3. 使用包级常量
	fmt.Printf("\nutils包版本: %s\n", utils.Version)
	fmt.Printf("作者: %s\n", utils.Author)
	
	fmt.Println()
}

func demonstrateMathUtils() {
	fmt.Println("=== 示例4: 使用MathUtils ===\n")
	
	// 1. 使用MathUtils
	mathUtils := utils.MathUtils{}
	
	a, b := 10, 20
	fmt.Printf("Max(%d, %d) = %d\n", a, b, mathUtils.Max(a, b))
	fmt.Printf("Min(%d, %d) = %d\n", a, b, mathUtils.Min(a, b))
	
	// 2. 使用包级函数
	fmt.Printf("\nAbs(-42) = %d\n", utils.Abs(-42))
	
	// 3. 判断质数
	numbers := []int{2, 3, 4, 5, 17, 20}
	fmt.Println("\n质数检测:")
	for _, n := range numbers {
		fmt.Printf("%d 是质数: %v\n", n, utils.IsPrime(n))
	}
	
	// 4. 计算幂
	fmt.Printf("\nPower(2, 10) = %d\n", utils.Power(2, 10))
	
	fmt.Println()
}

func demonstratePackageVisibility() {
	fmt.Println("=== 示例5: 包的可见性 ===\n")
	
	fmt.Println("✓ 可以访问:")
	fmt.Println("  - user.NewUser (导出函数)")
	fmt.Println("  - user.User (导出类型)")
	fmt.Println("  - user.User.Name (导出字段)")
	fmt.Println("  - user.User.GetPassword() (导出方法)")
	fmt.Println("  - utils.Version (导出常量)")
	
	fmt.Println("\n✗ 不能访问:")
	fmt.Println("  - user.userDatabase (未导出变量)")
	fmt.Println("  - user.User.password (未导出字段)")
	fmt.Println("  - user.isValidEmail (未导出函数)")
	fmt.Println("  - utils.initialized (未导出变量)")
	fmt.Println("  - utils.checkPrime (未导出函数)")
	
	fmt.Println("\n规则: 首字母大写=导出(Public), 首字母小写=未导出(Private)")
	fmt.Println()
}

/*
包管理最佳实践

1. 包的组织:
   按功能组织，而不是按类型
   好: user/, order/, payment/
   差: models/, controllers/, services/

2. 包的大小:
   - 一个包不要太大（一般不超过10个文件）
   - 一个包不要太小（避免过度拆分）
   - 平衡是关键

3. 包的命名:
   - 简洁、清晰、小写
   - 避免: util, common, base, helper
   - 使用: http, json, user, order

4. 循环依赖:
   - Go不允许循环依赖
   - 如果出现，说明设计有问题
   - 解决: 提取公共部分或重新设计

5. internal包:
   - internal/目录下的包只能被父目录及其子目录导入
   - 用于内部实现，防止被外部使用

6. 文档:
   - 为导出的类型、函数、方法添加注释
   - 注释以名称开头
   - 使用go doc查看文档

对比Java:
Java:
- 按层分包（controller, service, dao）
- 使用接口定义契约
- 复杂的包结构

Go:
- 按功能分包（user, order, payment）
- 隐式接口实现
- 扁平的包结构
*/

func demonstrateBestPractices() {
	fmt.Println("=== 包管理最佳实践 ===\n")
	
	fmt.Println("1. 按功能组织包:")
	fmt.Println("   ✓ user/, order/, payment/")
	fmt.Println("   ✗ models/, controllers/, services/")
	
	fmt.Println("\n2. 包命名:")
	fmt.Println("   ✓ http, json, user")
	fmt.Println("   ✗ util, common, helper")
	
	fmt.Println("\n3. 避免循环依赖:")
	fmt.Println("   - 重新设计包结构")
	fmt.Println("   - 提取公共部分")
	
	fmt.Println("\n4. 使用internal包:")
	fmt.Println("   - 限制包的可见性")
	fmt.Println("   - 防止内部API被外部使用")
	
	fmt.Println("\n5. 编写文档:")
	fmt.Println("   - 为导出成员添加注释")
	fmt.Println("   - 使用go doc查看")
	
	fmt.Println()
}

func main() {
	fmt.Println("===================================")
	fmt.Println("    使用自定义包示例")
	fmt.Println("===================================\n")
	
	// 包初始化时会自动执行init函数
	// 你会看到: "user包初始化..." 和 "utils包初始化..."
	
	demonstrateUserPackage()
	demonstrateUserDatabase()
	demonstrateUtilsPackage()
	demonstrateMathUtils()
	demonstratePackageVisibility()
	demonstrateBestPractices()
	
	fmt.Println("===================================")
	fmt.Println("    总结")
	fmt.Println("===================================")
	fmt.Println("1. 包是Go代码组织的基本单位")
	fmt.Println("2. 使用大小写控制可见性")
	fmt.Println("3. 按功能组织包，不是按层")
	fmt.Println("4. 避免循环依赖")
	fmt.Println("5. 合理使用internal包")
	fmt.Println("6. 为导出成员编写文档")
}

/*
注意: 实际运行此文件需要:

1. 初始化模块:
   cd /Users/yanpeidong/goland/hello-go/com.hello.go/package_module
   go mod init example.com/hello-go

2. 修改import路径为实际路径

3. 运行:
   go run mypackage/main.go

或者直接使用相对导入（不推荐用于生产）
*/
