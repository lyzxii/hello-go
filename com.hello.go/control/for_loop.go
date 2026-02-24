package main

import "fmt"

func main() {
	//Go只有for，没有while和do-while
	//循环类型	Go写法	                                   Java等价写法
	//标准for	for i := 0; i < 10; i++ { }	               for (int i = 0; i < 10; i++) { }
	//while风格	for i < 10 { }	                           while (i < 10) { }
	//无限循环	for { }	                                   while (true) { }
	//foreach	for i, v := range arr { }	               for (Type v : arr) { }
	//do-while	不支持	                                   do { } while (condition);

	// ============ 1. 基本 for 循环 (类似Java) ============
	fmt.Println("--- 1. 基本 for 循环 ---")

	// 标准三段式for循环
	for i := 0; i < 5; i++ {
		fmt.Printf("i = %d\n", i)
	}
	fmt.Println()

	// ============ 2. while 风格的 for 循环 (Go没有while) ============
	fmt.Println("--- 2. while 风格的 for 循环 ---")

	count := 0
	for count < 3 { // 只有条件，类似 while
		fmt.Printf("count = %d\n", count)
		count++
	}
	fmt.Println()

	// ============ 3. 无限循环 ============
	fmt.Println("--- 3. 无限循环 (for + break) ---")

	num := 0
	for { // 无条件，死循环，类似 while(true)
		fmt.Printf("num = %d\n", num)
		num++
		if num >= 3 {
			break // 跳出循环
		}
	}
	fmt.Println()

	// ============ 4. for range 遍历数组/切片 ============
	fmt.Println("--- 4. for range 遍历数组/切片 ---")

	// 遍历数组
	arr := [5]int{10, 20, 30, 40, 50}

	// 方式1: 获取索引和值
	for index, value := range arr {
		fmt.Printf("arr[%d] = %d\n", index, value)
	}
	fmt.Println()

	// 方式2: 只获取索引
	for index := range arr {
		fmt.Printf("索引: %d\n", index)
	}
	fmt.Println()

	// 方式3: 只获取值（使用 _ 忽略索引）
	for _, value := range arr {
		fmt.Printf("值: %d\n", value)
	}
	fmt.Println()

	// 方式4: 只遍历不获取（少见）
	for range arr {
		fmt.Println("遍历一次")
	}
	fmt.Println()

	// ============ 5. for range 遍历切片 ============
	fmt.Println("--- 5. for range 遍历切片 ---")

	slice := []string{"Go", "Java", "Python", "JavaScript"}
	for i, lang := range slice {
		fmt.Printf("%d: %s\n", i, lang)
	}
	fmt.Println()

	// ============ 6. for range 遍历字符串 ============
	fmt.Println("--- 6. for range 遍历字符串 ---")

	str := "Hello世界"

	// 遍历字符串（按rune，不是byte）
	for index, char := range str {
		fmt.Printf("索引: %d, 字符: %c, Unicode: %d\n", index, char, char)
	}
	fmt.Println()

	// 注意：索引不是连续的（中文占3个字节）
	fmt.Println("字符串长度（字节）:", len(str))
	fmt.Println("字符串长度（字符）:", len([]rune(str)))
	fmt.Println()

	// ============ 7. for range 遍历 map ============
	fmt.Println("--- 7. for range 遍历 map ---")

	// 创建map
	scores := map[string]int{
		"张三": 95,
		"李四": 87,
		"王五": 92,
	}

	// 遍历key和value
	for name, score := range scores {
		fmt.Printf("%s: %d分\n", name, score)
	}
	fmt.Println()

	// 只遍历key
	for name := range scores {
		fmt.Printf("姓名: %s\n", name)
	}
	fmt.Println()

	// 注意：map遍历顺序是随机的！
	fmt.Println("多次遍历map，顺序可能不同")
	for i := 0; i < 2; i++ {
		fmt.Printf("第%d次: ", i+1)
		for name := range scores {
			fmt.Printf("%s ", name)
		}
		fmt.Println()
	}
	fmt.Println()

	// ============ 8. break 和 continue ============
	fmt.Println("--- 8. break 和 continue ---")

	// break: 跳出循环
	fmt.Println("使用break:")
	for i := 0; i < 10; i++ {
		if i == 5 {
			break // 遇到5时跳出
		}
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	// continue: 跳过本次循环
	fmt.Println("使用continue:")
	for i := 0; i < 10; i++ {
		if i%2 == 0 {
			continue // 跳过偶数
		}
		fmt.Printf("%d ", i)
	}
	fmt.Println("\n")

	// ============ 9. 嵌套循环 ============
	fmt.Println("--- 9. 嵌套循环 ---")

	// 打印乘法表
	for i := 1; i <= 3; i++ {
		for j := 1; j <= 3; j++ {
			fmt.Printf("%d*%d=%d ", i, j, i*j)
		}
		fmt.Println()
	}
	fmt.Println()

	// ============ 10. 标签 (label) 用于跳出多层循环 ============
	fmt.Println("--- 10. 标签 label (跳出多层循环) ---")

	// 不使用标签（只能跳出内层循环）
	fmt.Println("不使用标签:")
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if i == 1 && j == 1 {
				break // 只跳出内层循环
			}
			fmt.Printf("(%d,%d) ", i, j)
		}
		fmt.Println()
	}
	fmt.Println()

	// 使用标签（可以跳出外层循环）
	fmt.Println("使用标签:")
outer: // 标签定义
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if i == 1 && j == 1 {
				break outer // 跳出外层循环
			}
			fmt.Printf("(%d,%d) ", i, j)
		}
		fmt.Println()
	}
	fmt.Println()

	// 标签配合continue
	fmt.Println("标签配合continue:")
outer2:
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue outer2 // 跳到外层循环的下一次迭代
			}
			fmt.Printf("(%d,%d) ", i, j)
		}
		fmt.Println()
	}
	fmt.Println()

	// ============ 11. for range 的值拷贝陷阱 ============
	fmt.Println("--- 11. for range 的值拷贝陷阱 ---")

	// 陷阱1: 修改值不会影响原数组
	arr2 := [3]int{1, 2, 3}
	fmt.Printf("原数组: %v\n", arr2)
	for _, value := range arr2 {
		value = value * 2 // 修改的是拷贝，不影响原数组
	}
	fmt.Printf("修改后: %v (没有变化)\n", arr2)

	// 正确方式：使用索引
	for i := range arr2 {
		arr2[i] = arr2[i] * 2
	}
	fmt.Printf("正确修改: %v\n", arr2)
	fmt.Println()

	// 陷阱2: 循环变量地址问题
	fmt.Println("循环变量地址陷阱:")
	slice2 := []int{1, 2, 3}
	var ptrs []*int
	for _, v := range slice2 {
		ptrs = append(ptrs, &v) // 错误：v的地址始终相同
	}
	fmt.Print("错误方式: ")
	for _, ptr := range ptrs {
		fmt.Printf("%d ", *ptr) // 都是3
	}
	fmt.Println()

	// 正确方式：创建新变量
	var ptrs2 []*int
	for _, v := range slice2 {
		temp := v // 创建新变量
		ptrs2 = append(ptrs2, &temp)
	}
	fmt.Print("正确方式: ")
	for _, ptr := range ptrs2 {
		fmt.Printf("%d ", *ptr)
	}
	fmt.Println("\n")

	// ============ Go vs Java 主要区别 ============
	fmt.Println("=== Go vs Java 主要区别 ===\n")

	fmt.Println("--- 区别1: Go只有for，没有while和do-while ---")
	fmt.Println("Go:   for i < 10 { ... }        (代替while)")
	fmt.Println("Go:   for { ... }               (代替while(true))")
	fmt.Println("Java: while (i < 10) { ... }")
	fmt.Println("Java: do { ... } while (i < 10)")
	fmt.Println()

	fmt.Println("--- 区别2: for条件不需要括号 ---")
	fmt.Println("Go:   for i := 0; i < 10; i++ { ... }")
	fmt.Println("Java: for (int i = 0; i < 10; i++) { ... }")
	fmt.Println()

	fmt.Println("--- 区别3: for range vs foreach ---")
	fmt.Println("Go:   for index, value := range array { ... }")
	fmt.Println("Java: for (Type value : array) { ... }")
	fmt.Println("Go的for range更强大，可以同时获取索引和值")
	fmt.Println()

	fmt.Println("--- 区别4: i++和i--只能后置且不能在表达式中 ---")
	fmt.Println("Go:   不支持 for (i := 0; i < 10; ++i)")
	fmt.Println("Java: 支持 for (int i = 0; i < 10; ++i)")
	fmt.Println()

	fmt.Println("--- 区别5: 变量作用域 ---")
	fmt.Println("Go:   for i := 0; i < 10; i++ { } // i只在循环内有效")
	fmt.Println("Java: for (int i = 0; i < 10; i++) { } // i也只在循环内")
	fmt.Println("两者相同，但Go的 := 更简洁")
	fmt.Println()

	fmt.Println("--- 区别6: 标签位置 ---")
	fmt.Println("Go:   label: for { break label }")
	fmt.Println("Java: label: for { break label; }  (注意分号)")
	fmt.Println()

	// ============ 实际应用示例 ============
	fmt.Println("=== 实际应用示例 ===\n")

	fmt.Println("--- 示例1: 查找元素 ---")
	numbers := []int{5, 12, 8, 23, 7, 15}
	target := 23
	found := false
	for i, num := range numbers {
		if num == target {
			fmt.Printf("找到 %d，索引为 %d\n", target, i)
			found = true
			break
		}
	}
	if !found {
		fmt.Printf("%d 不存在\n", target)
	}
	fmt.Println()

	fmt.Println("--- 示例2: 统计频率 ---")
	text := "hello world"
	freq := make(map[rune]int)
	for _, char := range text {
		freq[char]++
	}
	fmt.Println("字符频率:")
	for char, count := range freq {
		if char != ' ' {
			fmt.Printf("  '%c': %d次\n", char, count)
		}
	}
	fmt.Println()

	fmt.Println("--- 示例3: 过滤元素 ---")
	nums := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	var evens []int
	for _, num := range nums {
		if num%2 == 0 {
			evens = append(evens, num)
		}
	}
	fmt.Printf("偶数: %v\n", evens)
	fmt.Println()

	fmt.Println("--- 示例4: 矩阵遍历 ---")
	matrix := [][]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}
	fmt.Println("矩阵:")
	for i, row := range matrix {
		for j, val := range row {
			fmt.Printf("[%d][%d]=%d ", i, j, val)
		}
		fmt.Println()
	}
	fmt.Println()

	// ============ 最佳实践 ============
	fmt.Println("=== 最佳实践 ===")
	fmt.Println("1. 遍历时不需要索引，用 for _, v := range 忽略索引")
	fmt.Println("2. 需要修改元素，用索引方式: for i := range arr { arr[i] = ... }")
	fmt.Println("3. map遍历顺序随机，需要有序请先对key排序")
	fmt.Println("4. 避免在for range中获取变量地址（会有陷阱）")
	fmt.Println("5. 无限循环用 for { }，比 for true { } 更简洁")
	fmt.Println("6. 跳出多层循环使用标签，提高代码可读性")
}
