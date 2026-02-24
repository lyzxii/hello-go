// Package utils 提供通用工具函数
package utils

import (
	"fmt"
	"strings"
)

/*
工具包示例

注意: 虽然这个包命名为utils，但在实际项目中
应该避免使用util、utils、common这样的通用包名

更好的做法是根据功能命名:
- stringutil → strings
- dateutil → time
- fileutil → file
*/

// StringUtils 字符串工具（导出）
type StringUtils struct{}

// ToUpper 转大写（导出方法）
func (StringUtils) ToUpper(s string) string {
	return strings.ToUpper(s)
}

// ToLower 转小写（导出方法）
func (StringUtils) ToLower(s string) string {
	return strings.ToLower(s)
}

// Reverse 反转字符串（导出方法）
func (StringUtils) Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// Contains 检查是否包含（导出函数）
func Contains(s, substr string) bool {
	return strings.Contains(s, substr)
}

// Join 连接字符串（导出函数）
func Join(elements []string, sep string) string {
	return strings.Join(elements, sep)
}

// 包级别常量（导出）
const (
	Version = "1.0.0"
	Author  = "Go Developer"
)

// 包级别变量（未导出）
var initialized = false

func init() {
	fmt.Println("utils包初始化...")
	initialized = true
}
