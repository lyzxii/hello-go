package main

import (
	"fmt"
	"os"
)

/*
Go Modules 详解（Go 1.11+）

一、什么是Go Modules？

Go Modules是Go语言的依赖管理系统（Go 1.11引入，Go 1.13默认启用）

对比Java:
- Go Modules ≈ Maven/Gradle
- go.mod ≈ pom.xml/build.gradle
- go.sum ≈ Maven的lock文件

二、GOPATH vs Go Modules

GOPATH时代（旧）:
- 所有项目必须在$GOPATH/src下
- 难以管理不同项目的依赖版本
- 没有版本锁定

Go Modules时代（新）:
- 项目可以放在任何位置
- 每个项目独立管理依赖
- 版本锁定，可重现构建
- 支持多版本共存

三、核心文件

1. go.mod
   - 定义模块路径和依赖
   - 类似pom.xml
   
2. go.sum
   - 依赖的校验和（hash）
   - 确保依赖完整性
   - 类似lock文件

四、模块路径

格式: 域名/组织/项目
例如:
- github.com/gin-gonic/gin
- golang.org/x/tools
- example.com/myproject

对比Java:
Java: com.example.myproject (反向域名)
Go: example.com/myproject (正向URL)
*/

func demonstrateGoModConcepts() {
	fmt.Println("=== Go Modules 核心概念 ===\n")
	
	fmt.Println("1. 什么是Go Modules?")
	fmt.Println("   Go的官方依赖管理工具，类似Java的Maven")
	
	fmt.Println("\n2. 核心文件:")
	fmt.Println("   - go.mod: 定义模块和依赖")
	fmt.Println("   - go.sum: 依赖校验和")
	
	fmt.Println("\n3. 模块路径:")
	fmt.Println("   - github.com/user/project")
	fmt.Println("   - example.com/myapp")
}

/*
五、常用命令

1. go mod init
   初始化模块，创建go.mod

   用法:
   go mod init github.com/user/project
   
   对比Java:
   类似 mvn archetype:generate

2. go mod tidy
   添加缺失的依赖，删除未使用的依赖
   
   对比Java:
   类似 mvn dependency:tree + 清理

3. go mod download
   下载依赖到本地缓存
   
   对比Java:
   类似 mvn dependency:resolve

4. go mod vendor
   将依赖复制到vendor目录
   
   对比Java:
   类似 mvn dependency:copy-dependencies

5. go mod verify
   验证依赖的完整性

6. go mod graph
   打印模块依赖图

7. go mod why
   解释为什么需要某个依赖

8. go list -m all
   列出所有依赖

9. go get
   添加或更新依赖
   
   例子:
   go get github.com/gin-gonic/gin@latest  // 最新版本
   go get github.com/gin-gonic/gin@v1.7.0  // 指定版本
   go get -u                                // 更新所有依赖
*/

func demonstrateGoModCommands() {
	fmt.Println("\n=== Go Modules 常用命令 ===\n")
	
	commands := []struct {
		Command     string
		Description string
		Example     string
	}{
		{"go mod init", "初始化模块", "go mod init example.com/myapp"},
		{"go mod tidy", "整理依赖", "go mod tidy"},
		{"go mod download", "下载依赖", "go mod download"},
		{"go mod vendor", "创建vendor目录", "go mod vendor"},
		{"go mod verify", "验证依赖", "go mod verify"},
		{"go mod graph", "依赖关系图", "go mod graph"},
		{"go get", "添加/更新依赖", "go get github.com/gin-gonic/gin"},
		{"go list -m all", "列出所有依赖", "go list -m all"},
	}
	
	for i, cmd := range commands {
		fmt.Printf("%d. %s\n", i+1, cmd.Command)
		fmt.Printf("   描述: %s\n", cmd.Description)
		fmt.Printf("   示例: %s\n\n", cmd.Example)
	}
}

/*
六、go.mod文件结构

示例 go.mod:

module example.com/myapp

go 1.21

require (
    github.com/gin-gonic/gin v1.9.0
    gorm.io/gorm v1.24.0
)

require (
    github.com/gin-contrib/sse v0.1.0 // indirect
    github.com/go-playground/validator/v10 v10.11.2 // indirect
)

replace (
    github.com/old/package => github.com/new/package v1.0.0
)

exclude (
    github.com/bad/package v1.0.0
)

解释:
1. module: 模块路径
2. go: Go版本
3. require: 直接依赖
4. require + indirect: 间接依赖（自动添加）
5. replace: 替换依赖（用于本地开发或fork）
6. exclude: 排除特定版本

对比Java pom.xml:
- module ≈ <groupId> + <artifactId>
- require ≈ <dependencies>
- replace ≈ <dependencyManagement>
*/

func demonstrateGoModFile() {
	fmt.Println("\n=== go.mod 文件结构 ===\n")
	
	exampleGoMod := `module example.com/myapp

go 1.21

require (
    github.com/gin-gonic/gin v1.9.0
    gorm.io/gorm v1.24.0
)

require (
    github.com/gin-contrib/sse v0.1.0 // indirect
)

replace (
    github.com/old/pkg => github.com/new/pkg v1.0.0
)

exclude (
    github.com/bad/pkg v1.0.0
)`
	
	fmt.Println(exampleGoMod)
	
	fmt.Println("\n字段说明:")
	fmt.Println("- module: 模块路径（必须）")
	fmt.Println("- go: Go版本（推荐）")
	fmt.Println("- require: 依赖声明")
	fmt.Println("- replace: 依赖替换")
	fmt.Println("- exclude: 排除版本")
}

/*
七、版本管理

Go使用语义化版本（Semantic Versioning）

格式: vMAJOR.MINOR.PATCH
例如: v1.2.3

1. 获取最新版本:
   go get github.com/pkg/errors@latest

2. 获取特定版本:
   go get github.com/pkg/errors@v0.9.1

3. 获取特定分支:
   go get github.com/pkg/errors@master

4. 获取特定commit:
   go get github.com/pkg/errors@commit_hash

5. 升级所有依赖:
   go get -u

6. 升级minor和patch:
   go get -u=patch

特殊版本:
- v0: 主版本号为0的版本（开发中）
- v2+: 主版本号大于1需要在import路径中包含版本号
  例: import "github.com/pkg/errors/v2"

对比Java:
Java Maven: <version>1.2.3</version>
Go: v1.2.3 (必须有v前缀)
*/

func demonstrateVersioning() {
	fmt.Println("\n=== 版本管理 ===\n")
	
	fmt.Println("语义化版本: vMAJOR.MINOR.PATCH")
	fmt.Println("例如: v1.2.3")
	
	fmt.Println("\n获取依赖:")
	fmt.Println("go get package@latest      # 最新版本")
	fmt.Println("go get package@v1.2.3      # 指定版本")
	fmt.Println("go get package@master      # 指定分支")
	fmt.Println("go get -u                  # 升级所有")
	
	fmt.Println("\n版本约束:")
	fmt.Println("- v0.x.x: 开发版本，API可能变化")
	fmt.Println("- v1.x.x: 稳定版本，向后兼容")
	fmt.Println("- v2+: 主版本升级，需要修改import路径")
}

/*
八、私有仓库配置

1. 配置GOPRIVATE环境变量:
   export GOPRIVATE=github.com/mycompany/*

2. 配置Git凭据:
   git config --global url."git@github.com:".insteadOf "https://github.com/"

3. 使用replace指向本地:
   replace example.com/private/pkg => ../private/pkg

4. 使用.netrc文件（用于HTTPS认证）

对比Java:
类似Maven的settings.xml配置私服
*/

func demonstratePrivateRepos() {
	fmt.Println("\n=== 私有仓库配置 ===\n")
	
	fmt.Println("1. 设置GOPRIVATE:")
	fmt.Println("   export GOPRIVATE=github.com/mycompany/*")
	
	fmt.Println("\n2. 配置Git:")
	fmt.Println("   git config --global url.\"git@github.com:\".insteadOf \"https://github.com/\"")
	
	fmt.Println("\n3. 使用replace:")
	fmt.Println("   replace example.com/pkg => ../local/pkg")
}

/*
九、实际操作流程

1. 创建新项目:
   mkdir myproject
   cd myproject
   go mod init github.com/user/myproject

2. 添加依赖:
   go get github.com/gin-gonic/gin

3. 编写代码并导入:
   import "github.com/gin-gonic/gin"

4. 整理依赖:
   go mod tidy

5. 构建:
   go build

6. 运行:
   go run main.go

7. 更新依赖:
   go get -u
   go mod tidy
*/

func demonstrateWorkflow() {
	fmt.Println("\n=== 实际操作流程 ===\n")
	
	steps := []string{
		"mkdir myproject && cd myproject",
		"go mod init github.com/user/myproject",
		"go get github.com/gin-gonic/gin",
		"# 编写代码，导入依赖",
		"go mod tidy",
		"go build",
		"go run main.go",
	}
	
	for i, step := range steps {
		fmt.Printf("%d. %s\n", i+1, step)
	}
}

/*
十、常见问题

1. 依赖下载慢？
   使用代理:
   export GOPROXY=https://goproxy.cn,direct
   export GOPROXY=https://goproxy.io,direct

2. 依赖冲突？
   go mod tidy
   检查go.sum

3. 清理缓存？
   go clean -modcache

4. 本地开发依赖？
   使用replace:
   replace example.com/pkg => ../pkg

5. vendor目录？
   go mod vendor (将依赖复制到项目中)
   go build -mod=vendor (使用vendor构建)

对比Java:
1. Maven慢? 换镜像
2. 依赖冲突? mvn dependency:tree
3. 清理? mvn clean
*/

func demonstrateCommonIssues() {
	fmt.Println("\n=== 常见问题 ===\n")
	
	issues := []struct {
		Problem  string
		Solution string
	}{
		{"依赖下载慢", "export GOPROXY=https://goproxy.cn,direct"},
		{"依赖冲突", "go mod tidy"},
		{"清理缓存", "go clean -modcache"},
		{"本地开发", "使用replace指令"},
		{"离线构建", "go mod vendor"},
	}
	
	for i, issue := range issues {
		fmt.Printf("%d. 问题: %s\n", i+1, issue.Problem)
		fmt.Printf("   解决: %s\n\n", issue.Solution)
	}
}

/*
十一、环境变量

重要的Go环境变量:

1. GOROOT: Go安装路径
2. GOPATH: 工作空间路径（Go Modules时代不那么重要）
3. GOBIN: go install安装路径
4. GOPROXY: 模块代理
5. GOPRIVATE: 私有模块（不走代理）
6. GOSUMDB: 校验和数据库
7. GO111MODULE: 是否启用modules（on/off/auto）

查看环境变量:
go env
*/

func demonstrateEnvironmentVariables() {
	fmt.Println("\n=== 环境变量 ===\n")
	
	fmt.Println("重要环境变量:")
	fmt.Println("GOROOT:", os.Getenv("GOROOT"))
	fmt.Println("GOPATH:", os.Getenv("GOPATH"))
	fmt.Println("GOPROXY:", os.Getenv("GOPROXY"))
	
	fmt.Println("\n查看所有环境变量:")
	fmt.Println("go env")
	
	fmt.Println("\n设置环境变量:")
	fmt.Println("go env -w GOPROXY=https://goproxy.cn,direct")
}

func main() {
	fmt.Println("===================================")
	fmt.Println("    Go Modules 完整教程")
	fmt.Println("===================================")
	
	demonstrateGoModConcepts()
	demonstrateGoModCommands()
	demonstrateGoModFile()
	demonstrateVersioning()
	demonstratePrivateRepos()
	demonstrateWorkflow()
	demonstrateCommonIssues()
	demonstrateEnvironmentVariables()
	
	fmt.Println("\n===================================")
	fmt.Println("    总结")
	fmt.Println("===================================")
	fmt.Println("1. Go Modules是官方依赖管理工具")
	fmt.Println("2. go mod init初始化项目")
	fmt.Println("3. go mod tidy整理依赖")
	fmt.Println("4. go get添加/更新依赖")
	fmt.Println("5. 使用GOPROXY加速下载")
	fmt.Println("6. go.mod定义依赖，go.sum锁定版本")
}
