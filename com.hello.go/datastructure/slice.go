package main

import "fmt"

func main() {
	fmt.Println("=== Go语言切片（Slice）详解 ===\n")

	// ============ 1. 切片的定义 ============
	fmt.Println("--- 1. 切片的定义 ---")
	
	// 方式1: 声明切片（零值为nil）
	var slice1 []int
	fmt.Printf("slice1: %v, 长度: %d, 容量: %d, 是否nil: %t\n", 
		slice1, len(slice1), cap(slice1), slice1 == nil)
	
	// 方式2: 使用字面量创建
	slice2 := []int{1, 2, 3, 4, 5}
	fmt.Printf("slice2: %v, 长度: %d, 容量: %d\n", 
		slice2, len(slice2), cap(slice2))
	
	// 方式3: 使用make创建
	slice3 := make([]int, 5)      // 长度5，容量5
	fmt.Printf("slice3: %v, 长度: %d, 容量: %d\n", 
		slice3, len(slice3), cap(slice3))
	
	slice4 := make([]int, 3, 10)  // 长度3，容量10
	fmt.Printf("slice4: %v, 长度: %d, 容量: %d\n", 
		slice4, len(slice4), cap(slice4))
	
	// 方式4: 从数组创建切片
	arr := [5]int{1, 2, 3, 4, 5}
	slice5 := arr[1:4]  // 从索引1到3（不包括4）
	fmt.Printf("slice5: %v, 长度: %d, 容量: %d\n", 
		slice5, len(slice5), cap(slice5))
	fmt.Println()

	// ============ 2. 切片的三要素：指针、长度、容量 ============
	fmt.Println("--- 2. 切片的三要素 ---")
	fmt.Println("切片内部结构:")
	fmt.Println("┌─────────────────┐")
	fmt.Println("│ ptr  (指针)     │ ← 指向底层数组")
	fmt.Println("│ len  (长度)     │ ← 切片元素个数")
	fmt.Println("│ cap  (容量)     │ ← 底层数组容量")
	fmt.Println("└─────────────────┘")
	fmt.Println()
	
	s := make([]int, 3, 5)
	fmt.Printf("切片: %v\n", s)
	fmt.Printf("len(s) = %d (当前元素个数)\n", len(s))
	fmt.Printf("cap(s) = %d (底层数组容量)\n", cap(s))
	fmt.Println()

	// ============ 3. 切片 vs 数组 ============
	fmt.Println("--- 3. 切片 vs 数组 ---")
	
	// 数组：固定长度
	array := [3]int{1, 2, 3}
	fmt.Printf("数组: %v, 类型: %T\n", array, array)
	
	// 切片：动态长度（注意没有长度）
	slice := []int{1, 2, 3}
	fmt.Printf("切片: %v, 类型: %T\n", slice, slice)
	
	// 切片可以动态增长
	slice = append(slice, 4, 5)
	fmt.Printf("追加后: %v\n", slice)
	fmt.Println()

	// ============ 4. 切片操作：append ============
	fmt.Println("--- 4. append操作（最重要） ---")
	
	// append添加元素
	nums := []int{1, 2, 3}
	fmt.Printf("原切片: %v, len=%d, cap=%d\n", nums, len(nums), cap(nums))
	
	nums = append(nums, 4)
	fmt.Printf("append(4): %v, len=%d, cap=%d\n", nums, len(nums), cap(nums))
	
	// append多个元素
	nums = append(nums, 5, 6, 7)
	fmt.Printf("append(5,6,7): %v, len=%d, cap=%d\n", nums, len(nums), cap(nums))
	
	// append另一个切片（注意...）
	more := []int{8, 9, 10}
	nums = append(nums, more...)
	fmt.Printf("append切片: %v, len=%d, cap=%d\n", nums, len(nums), cap(nums))
	fmt.Println()

	// ============ 5. 切片操作：切分 ============
	fmt.Println("--- 5. 切片操作：切分（slice） ---")
	
	original := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	fmt.Printf("原切片: %v\n", original)
	
	// [start:end] 从start到end-1
	sub1 := original[2:5]
	fmt.Printf("original[2:5]: %v\n", sub1)  // [2 3 4]
	
	// [:end] 从开始到end-1
	sub2 := original[:4]
	fmt.Printf("original[:4]: %v\n", sub2)   // [0 1 2 3]
	
	// [start:] 从start到结尾
	sub3 := original[6:]
	fmt.Printf("original[6:]: %v\n", sub3)   // [6 7 8 9]
	
	// [:] 完整切片
	sub4 := original[:]
	fmt.Printf("original[:]: %v\n", sub4)    // [0 1 2 3 4 5 6 7 8 9]
	fmt.Println()

	// ============ 6. 切片是引用类型（重要） ============
	fmt.Println("--- 6. 切片是引用类型 ---")
	
	slice6 := []int{1, 2, 3, 4, 5}
	slice7 := slice6  // 共享底层数组
	
	fmt.Printf("slice6: %v\n", slice6)
	fmt.Printf("slice7: %v\n", slice7)
	
	// 修改slice7会影响slice6
	slice7[0] = 100
	fmt.Println("修改 slice7[0] = 100 后:")
	fmt.Printf("slice6: %v (被影响了)\n", slice6)
	fmt.Printf("slice7: %v\n", slice7)
	fmt.Println()

	// ============ 7. copy函数：深拷贝 ============
	fmt.Println("--- 7. copy函数：深拷贝 ---")
	
	src := []int{1, 2, 3, 4, 5}
	dst := make([]int, len(src))
	
	n := copy(dst, src)  // 深拷贝
	fmt.Printf("拷贝了 %d 个元素\n", n)
	fmt.Printf("src: %v\n", src)
	fmt.Printf("dst: %v\n", dst)
	
	// 修改dst不影响src
	dst[0] = 100
	fmt.Println("修改 dst[0] = 100 后:")
	fmt.Printf("src: %v (没被影响)\n", src)
	fmt.Printf("dst: %v\n", dst)
	fmt.Println()

	// ============ 8. 切片作为函数参数 ============
	fmt.Println("--- 8. 切片作为函数参数 ---")
	
	slice8 := []int{1, 2, 3, 4, 5}
	fmt.Printf("调用前: %v\n", slice8)
	
	modifySlice(slice8)
	fmt.Printf("调用后: %v (被修改了)\n", slice8)
	
	// append不会影响原切片（需要返回）
	slice9 := []int{1, 2, 3}
	fmt.Printf("append前: %v\n", slice9)
	appendSlice(slice9)
	fmt.Printf("append后: %v (没变化)\n", slice9)
	
	slice9 = appendSlice(slice9)
	fmt.Printf("接收返回值: %v (有变化)\n", slice9)
	fmt.Println()

	// ============ 9. 切片的扩容机制 ============
	fmt.Println("--- 9. 切片的扩容机制 ---")
	demonstrateGrowth()
	fmt.Println()

	// ============ 10. nil切片 vs 空切片 ============
	fmt.Println("--- 10. nil切片 vs 空切片 ---")
	
	var nilSlice []int           // nil切片
	emptySlice := []int{}        // 空切片
	makeSlice := make([]int, 0)  // 空切片
	
	fmt.Printf("nil切片: %v, len=%d, cap=%d, ==nil: %t\n", 
		nilSlice, len(nilSlice), cap(nilSlice), nilSlice == nil)
	fmt.Printf("空切片1: %v, len=%d, cap=%d, ==nil: %t\n", 
		emptySlice, len(emptySlice), cap(emptySlice), emptySlice == nil)
	fmt.Printf("空切片2: %v, len=%d, cap=%d, ==nil: %t\n", 
		makeSlice, len(makeSlice), cap(makeSlice), makeSlice == nil)
	
	// 都可以append
	nilSlice = append(nilSlice, 1)
	emptySlice = append(emptySlice, 2)
	fmt.Println("都可以append")
	fmt.Println()

	// ============ 11. 多维切片 ============
	fmt.Println("--- 11. 多维切片 ---")
	
	// 二维切片
	matrix := [][]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}
	fmt.Println("二维切片:")
	for _, row := range matrix {
		fmt.Println(row)
	}
	
	// 动态创建二维切片
	rows, cols := 3, 4
	matrix2 := make([][]int, rows)
	for i := range matrix2 {
		matrix2[i] = make([]int, cols)
	}
	fmt.Printf("动态二维切片: %v\n", matrix2)
	fmt.Println()

	// ============ 12. 实际应用示例 ============
	fmt.Println("--- 12. 实际应用示例 ---")
	
	// 示例1: 过滤切片
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	evens := filterEven(numbers)
	fmt.Printf("偶数: %v\n", evens)
	
	// 示例2: 删除元素
	slice10 := []int{1, 2, 3, 4, 5}
	fmt.Printf("删除前: %v\n", slice10)
	slice10 = removeElement(slice10, 2)  // 删除索引2
	fmt.Printf("删除后: %v\n", slice10)
	
	// 示例3: 插入元素
	slice11 := []int{1, 2, 4, 5}
	fmt.Printf("插入前: %v\n", slice11)
	slice11 = insertElement(slice11, 2, 3)  // 在索引2插入3
	fmt.Printf("插入后: %v\n", slice11)
	fmt.Println()

	// ============ Go vs Java 对比 ============
	fmt.Println("=== Go vs Java 集合对比 ===\n")
	
	fmt.Println("Go切片 vs Java ArrayList:")
	fmt.Println("┌────────────┬──────────────────┬──────────────────┐")
	fmt.Println("│ 操作       │ Go Slice         │ Java ArrayList   │")
	fmt.Println("├────────────┼──────────────────┼──────────────────┤")
	fmt.Println("│ 定义       │ []int            │ ArrayList<Integer>│")
	fmt.Println("│ 创建       │ []int{1,2,3}     │ new ArrayList<>()│")
	fmt.Println("│ 添加       │ append(s, 1)     │ list.add(1)      │")
	fmt.Println("│ 访问       │ s[0]             │ list.get(0)      │")
	fmt.Println("│ 长度       │ len(s)           │ list.size()      │")
	fmt.Println("│ 切分       │ s[1:3]           │ list.subList()   │")
	fmt.Println("│ 遍历       │ for _, v := range│ for (int v : list)│")
	fmt.Println("└────────────┴──────────────────┴──────────────────┘")
	fmt.Println()

	// ============ 常见陷阱 ============
	fmt.Println("=== 常见陷阱 ===\n")
	
	fmt.Println("陷阱1: 切片共享底层数组")
	trap1()
	fmt.Println()
	
	fmt.Println("陷阱2: append可能导致底层数组变化")
	trap2()
	fmt.Println()
	
	fmt.Println("陷阱3: 循环变量地址问题")
	trap3()
	fmt.Println()

	// ============ 最佳实践 ============
	fmt.Println("=== 最佳实践 ===")
	fmt.Println()
	fmt.Println("1. 预分配容量（性能优化）")
	fmt.Println("   // 不好")
	fmt.Println("   var s []int")
	fmt.Println("   for i := 0; i < 1000; i++ {")
	fmt.Println("       s = append(s, i)  // 可能多次扩容")
	fmt.Println("   }")
	fmt.Println()
	fmt.Println("   // 好")
	fmt.Println("   s := make([]int, 0, 1000)  // 预分配")
	fmt.Println("   for i := 0; i < 1000; i++ {")
	fmt.Println("       s = append(s, i)  // 不会扩容")
	fmt.Println("   }")
	fmt.Println()
	
	fmt.Println("2. append必须接收返回值")
	fmt.Println("   s = append(s, value)  // ✅")
	fmt.Println("   append(s, value)      // ❌ 错误")
	fmt.Println()
	
	fmt.Println("3. 需要独立副本时使用copy")
	fmt.Println("   dst := make([]int, len(src))")
	fmt.Println("   copy(dst, src)")
	fmt.Println()
	
	fmt.Println("4. 切片作为函数参数，修改会影响原切片")
	fmt.Println("   func modify(s []int) {")
	fmt.Println("       s[0] = 100  // 会影响原切片")
	fmt.Println("   }")
}

// ============ 辅助函数 ============

// 修改切片元素
func modifySlice(s []int) {
	if len(s) > 0 {
		s[0] = 999
	}
}

// append不会影响原切片（除非返回）
func appendSlice(s []int) []int {
	return append(s, 100)
}

// 演示扩容
func demonstrateGrowth() {
	s := make([]int, 0, 1)
	fmt.Printf("初始: len=%d, cap=%d\n", len(s), cap(s))
	
	for i := 0; i < 10; i++ {
		s = append(s, i)
		fmt.Printf("append %d: len=%d, cap=%d", i, len(s), cap(s))
		if cap(s) > len(s)-1 {
			fmt.Print(" (扩容了)")
		}
		fmt.Println()
	}
	fmt.Println("扩容策略: 容量不足时，通常翻倍扩容")
}

// 过滤偶数
func filterEven(nums []int) []int {
	result := make([]int, 0)
	for _, num := range nums {
		if num%2 == 0 {
			result = append(result, num)
		}
	}
	return result
}

// 删除元素
func removeElement(s []int, index int) []int {
	return append(s[:index], s[index+1:]...)
}

// 插入元素
func insertElement(s []int, index int, value int) []int {
	// 扩容
	s = append(s, 0)
	// 移动元素
	copy(s[index+1:], s[index:])
	// 插入
	s[index] = value
	return s
}

// 陷阱1: 切片共享底层数组
func trap1() {
	arr := [5]int{1, 2, 3, 4, 5}
	s1 := arr[0:3]  // [1 2 3]
	s2 := arr[2:5]  // [3 4 5]
	
	fmt.Printf("  s1: %v\n", s1)
	fmt.Printf("  s2: %v\n", s2)
	
	s1[2] = 999  // 修改s1的第3个元素
	
	fmt.Println("  修改 s1[2] = 999 后:")
	fmt.Printf("  s1: %v\n", s1)
	fmt.Printf("  s2: %v (s2[0]也变了)\n", s2)
	fmt.Println("  原因: s1和s2共享底层数组")
}

// 陷阱2: append可能导致底层数组变化
func trap2() {
	s1 := []int{1, 2, 3}
	s2 := s1
	
	fmt.Printf("  s1: %v, cap=%d\n", s1, cap(s1))
	fmt.Printf("  s2: %v, cap=%d\n", s2, cap(s2))
	
	s1 = append(s1, 4, 5, 6, 7)  // 可能扩容，底层数组改变
	s1[0] = 999
	
	fmt.Println("  s1 append后修改:")
	fmt.Printf("  s1: %v\n", s1)
	fmt.Printf("  s2: %v (没被影响)\n", s2)
	fmt.Println("  原因: append扩容导致s1使用新的底层数组")
}

// 陷阱3: 循环变量地址
func trap3() {
	s := []int{1, 2, 3}
	var ptrs []*int
	
	// 错误方式
	for _, v := range s {
		ptrs = append(ptrs, &v)  // v的地址不变
	}
	
	fmt.Print("  错误方式: ")
	for _, ptr := range ptrs {
		fmt.Printf("%d ", *ptr)  // 都是3
	}
	fmt.Println()
	
	// 正确方式
	ptrs = nil
	for _, v := range s {
		temp := v
		ptrs = append(ptrs, &temp)
	}
	
	fmt.Print("  正确方式: ")
	for _, ptr := range ptrs {
		fmt.Printf("%d ", *ptr)  // 1 2 3
	}
	fmt.Println()
}
