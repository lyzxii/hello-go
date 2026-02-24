// Package user 提供用户管理相关功能
package user

import (
	"errors"
	"fmt"
)

/*
自定义包示例

这是一个独立的包，用于演示:
1. 如何创建自定义包
2. 如何控制可见性
3. 如何在其他包中使用

包名规范:
- 全小写
- 简短清晰
- 与目录名一致（推荐）
*/

// User 用户结构体（导出）
// 首字母大写，其他包可以访问
type User struct {
	ID       int    // 导出字段
	Name     string // 导出字段
	Email    string // 导出字段
	password string // 未导出字段（私有）
}

// 包级别的私有变量（未导出）
var userDatabase = make(map[int]*User)
var nextID = 1

// NewUser 创建新用户（导出的工厂函数）
// 这是Go中推荐的构造器模式
func NewUser(name, email, password string) *User {
	user := &User{
		ID:       nextID,
		Name:     name,
		Email:    email,
		password: password, // 可以在包内访问私有字段
	}
	nextID++
	userDatabase[user.ID] = user
	return user
}

// GetPassword 获取密码（导出方法）
// 提供受控的方式访问私有字段
func (u *User) GetPassword() string {
	return u.password
}

// SetPassword 设置密码（导出方法）
func (u *User) SetPassword(password string) error {
	if len(password) < 6 {
		return errors.New("密码长度至少6位")
	}
	u.password = password
	return nil
}

// String 实现fmt.Stringer接口（导出方法）
func (u *User) String() string {
	return fmt.Sprintf("User{ID: %d, Name: %s, Email: %s}", u.ID, u.Name, u.Email)
}

// Validate 验证用户信息（导出方法）
func (u *User) Validate() error {
	if u.Name == "" {
		return errors.New("用户名不能为空")
	}
	if u.Email == "" {
		return errors.New("邮箱不能为空")
	}
	if !isValidEmail(u.Email) {
		return errors.New("邮箱格式不正确")
	}
	return nil
}

// isValidEmail 验证邮箱格式（未导出的辅助函数）
// 首字母小写，只能在user包内使用
func isValidEmail(email string) bool {
	// 简化的验证逻辑
	return len(email) > 0 && email != ""
}

// FindByID 根据ID查找用户（导出函数）
func FindByID(id int) (*User, error) {
	user, exists := userDatabase[id]
	if !exists {
		return nil, fmt.Errorf("用户ID %d 不存在", id)
	}
	return user, nil
}

// FindAll 获取所有用户（导出函数）
func FindAll() []*User {
	users := make([]*User, 0, len(userDatabase))
	for _, user := range userDatabase {
		users = append(users, user)
	}
	return users
}

// Delete 删除用户（导出函数）
func Delete(id int) error {
	if _, exists := userDatabase[id]; !exists {
		return fmt.Errorf("用户ID %d 不存在", id)
	}
	delete(userDatabase, id)
	return nil
}

// Count 获取用户数量（导出函数）
func Count() int {
	return len(userDatabase)
}

// 包级别的init函数（自动执行）
func init() {
	fmt.Println("user包初始化...")
	// 可以在这里做一些初始化工作
	// 比如加载配置、初始化连接等
}

/*
包设计要点:

1. 命名:
   - 包名简洁、小写、单数
   - 不要使用util、common等通用名称

2. 可见性:
   - 导出: 大写开头（User, NewUser, FindByID）
   - 私有: 小写开头（password, userDatabase, isValidEmail）

3. 构造器:
   - 使用NewXxx函数而不是构造函数
   - 返回指针或值根据具体情况

4. 错误处理:
   - 返回error而不是panic
   - 错误信息清晰明确

5. 文档注释:
   - 导出的类型、函数、方法都应该有注释
   - 注释以名称开头

对比Java:
Java:
- 使用class关键字
- 使用private/public关键字
- 使用构造函数 new User()
- 每个类一个文件

Go:
- 使用package
- 使用首字母大小写
- 使用工厂函数 NewUser()
- 一个包可以有多个文件
*/
