package utils

import "math"

/*
同一个包的多个文件

注意:
1. 同一目录下的所有.go文件必须属于同一个包
2. 包名必须一致（都是package utils）
3. 这些文件会被视为一个整体
4. 可以互相访问彼此的私有成员
*/

// MathUtils 数学工具（导出）
type MathUtils struct{}

// Max 返回最大值（导出方法）
func (MathUtils) Max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Min 返回最小值（导出方法）
func (MathUtils) Min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Abs 绝对值（导出函数）
func Abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// IsPrime 判断是否为质数（导出函数）
func IsPrime(n int) bool {
	if n <= 1 {
		return false
	}
	if n <= 3 {
		return true
	}
	if n%2 == 0 || n%3 == 0 {
		return false
	}
	
	// 使用辅助函数
	return checkPrime(n)
}

// checkPrime 检查质数的辅助函数（未导出）
// 可以在同一包的其他文件中访问
func checkPrime(n int) bool {
	sqrtN := int(math.Sqrt(float64(n)))
	for i := 5; i <= sqrtN; i += 6 {
		if n%i == 0 || n%(i+2) == 0 {
			return false
		}
	}
	return true
}

// Power 计算幂（导出函数）
func Power(base, exp int) int {
	result := 1
	for i := 0; i < exp; i++ {
		result *= base
	}
	return result
}
