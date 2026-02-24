package main

import "fmt"

func main() {
	//数据的定义： var 数组名 [长度]类型

	// 五种定义方式
	//var arr1 [5]int                        // 零值初始化
	//var arr2 [3]string = [3]string{"a","b","c"}  // 完整声明
	//arr3 := [4]int{1, 2, 3, 4}            // 简短声明
	//arr4 := [...]int{1, 2, 3}             // 自动推断长度
	//arr5 := [5]int{0: 10, 4: 50}          // 指定索引初始化

	//操作	Go	                        Java
	//定义	arr := [3]int{1,2,3}	    int[] arr = {1,2,3};
	//访问	arr[0]	                    arr[0]
	//修改	arr[0] = 10	                arr[0] = 10;
	//长度	len(arr)	                arr.length
	//遍历	for i, v := range arr	    for (int v : arr)
	//比较	arr1 == arr2	            Arrays.equals(arr1, arr2)
	//拷贝	copy := arr (自动拷贝)	    Arrays.copyOf(arr, len)

	// 方式1: 声明并指定长度（零值初始化）
	var arr1 [5]int // 声明长度为5的int数组，元素默认为0
	fmt.Printf("arr1: %v\n", arr1)

	// 方式2: 声明并初始化
	var arr2 [3]string = [3]string{"Go", "Java", "Python"}
	fmt.Printf("arr2: %v\n", arr2)

	// 方式3: 简短声明
	arr3 := [4]int{1, 2, 3, 4}
	fmt.Printf("arr3: %v\n", arr3)

	// 方式4: 自动推断长度（使用...）
	arr4 := [...]int{10, 20, 30, 40, 50} // 长度自动为5
	fmt.Printf("arr4: %v (长度: %d)\n", arr4, len(arr4))

	// 方式5: 指定索引初始化
	arr5 := [5]int{0: 100, 2: 200, 4: 300} // 其他位置为0
	fmt.Printf("arr5: %v\n", arr5)
	fmt.Println()

	// 数组的基本操作
	numbers := [5]int{10, 20, 30, 40, 50}

	// 访问元素
	fmt.Printf("第1个元素: %d\n", numbers[0])
	fmt.Printf("第3个元素: %d\n", numbers[2])

	// 修改元素
	numbers[0] = 100
	fmt.Printf("修改后: %v\n", numbers)

	// 获取长度
	fmt.Printf("数组长度: %d\n", len(numbers))

	// 遍历方式1: 传统for循环
	fmt.Print("遍历方式1: ")
	for i := 0; i < len(numbers); i++ {
		fmt.Printf("%d ", numbers[i])
	}

	// 遍历方式2: for range（推荐）
	fmt.Print("遍历方式2: ")
	for index, value := range numbers {
		fmt.Printf("[%d]=%d ", index, value)
	}

	// 只要值，不要索引
	for _, value := range numbers {
		fmt.Printf("%d ", value)
	}

	// 数组的特点

	// 特点1: 长度是类型的一部分，比如类型[3]int 或者 [5]int，类型不同不相等，编译错误
	var a1 [3]int
	var a2 [5]int
	fmt.Printf("a1类型: %T\n", a1) // [3]int
	fmt.Printf("a2类型: %T\n", a2) // [5]int
	// a1 = a2  // 编译错误：类型不同
	fmt.Println("注意：[3]int 和 [5]int 是不同的类型！")

	// 特点2: 数组是值类型（不是引用类型）
	original := [3]int{1, 2, 3}
	copy := original // 拷贝整个数组
	copy[0] = 100    // 修改copy不影响original
	fmt.Printf("原数组: %v\n", original)
	fmt.Printf("拷贝后: %v\n", copy)
	fmt.Println("数组赋值是拷贝，不是引用！")
	fmt.Println()

	// 数组的零值
	var intArr [3]int
	var floatArr [3]float64
	var boolArr [3]bool
	var stringArr [3]string

	fmt.Printf("int数组零值: %v\n", intArr)       // [0 0 0]
	fmt.Printf("float数组零值: %v\n", floatArr)   // [0 0 0]
	fmt.Printf("bool数组零值: %v\n", boolArr)     // [false false false]
	fmt.Printf("string数组零值: %v\n", stringArr) // ["" "" ""]
	fmt.Println()

	// 多维数组
	// 二维数组
	var matrix [3][4]int // 3行4列
	matrix[0][0] = 1
	matrix[1][2] = 5
	fmt.Printf("二维数组: %v\n", matrix)

	// 初始化二维数组
	matrix2 := [3][3]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}

	fmt.Println("初始化的二维数组:")
	for i := 0; i < len(matrix2); i++ {
		for j := 0; j < len(matrix2[i]); j++ {
			fmt.Printf("%d ", matrix2[i][j])
		}
		fmt.Println()
	}

	// 三维数组
	var cube [2][3][4]int
	fmt.Printf("三维数组类型: %T\n", cube)
	fmt.Println()

	// 数组作为函数参数
	arr := [3]int{1, 2, 3}
	fmt.Printf("调用前: %v\n", arr)
	modifyArray(arr) // 传递的是拷贝
	fmt.Printf("调用后: %v (没有变化)\n", arr)

	modifyArrayPointer(&arr) // 传递指针
	fmt.Printf("通过指针修改: %v (有变化)\n", arr)
	fmt.Println()

	// 数组比较

	arr6 := [3]int{1, 2, 3}
	arr7 := [3]int{1, 2, 3}
	arr8 := [3]int{1, 2, 4}

	fmt.Printf("arr6 == arr7: %t\n", arr6 == arr7) // true
	fmt.Printf("arr6 == arr8: %t\n", arr6 == arr8) // false
	fmt.Println("数组可以直接用 == 比较")
	fmt.Println()

	// 数组的实际应用 : 统计成绩
	scores := [5]int{85, 92, 78, 95, 88}
	sum := 0
	for _, score := range scores {
		sum += score
	}
	average := float64(sum) / float64(len(scores))
	fmt.Printf("成绩: %v\n", scores)
	fmt.Printf("总分: %d, 平均分: %.2f\n", sum, average)
	fmt.Println()

	// 示例2: 找最大值
	nums := [7]int{23, 45, 12, 67, 34, 89, 56}
	max := nums[0]
	maxIndex := 0
	for i, num := range nums {
		if num > max {
			max = num
			maxIndex = i
		}
	}
	fmt.Printf("数组: %v\n", nums)
	fmt.Printf("最大值: %d, 索引: %d\n", max, maxIndex)
	fmt.Println()

	// 实际开发中不怎么使用数组，而是使用切片
	// 切片（Slice）是Go语言中最常用的数据结构，比数组灵活得多
	//切片在内存中的表示:
	//
	//┌─────────────────────┐
	//│ ptr  (指针)         │ ───┐
	//│ len  (长度): 3      │    │
	//│ cap  (容量): 5      │    │
	//└─────────────────────┘    │
	//                           ↓
	//        底层数组: [1][2][3][0][0]
	//                 ↑──len──↑
	//                 ↑────cap────↑

	//要素	含义	函数
	//指针	指向底层数组	无法直接访问
	//长度	当前元素个数	len(slice)
	//容量	底层数组大小	cap(slice)

	// 方式1: 声明（nil切片）
	var s1 []int // nil, len=0, cap=0

	// 方式2: 字面量
	s2 := []int{1, 2, 3} // len=3, cap=3

	// 方式3: make（推荐）
	s3 := make([]int, 5)     // len=5, cap=5, [0 0 0 0 0]
	s4 := make([]int, 3, 10) // len=3, cap=10, [0 0 0]

	// 方式4: 从数组/切片
	arr := [5]int{1, 2, 3, 4, 5}
	s5 := arr[1:4] // [2 3 4]

	//特性	    数组 [n]T	  切片 []T
	//声明	    [5]int	      []int
	//长度	    固定	          动态
	//类型	    值类型	      引用类型
	//能否       append	❌	  ✅
	//底层	    数据本身	      指向数组的结构
	//传参	    拷贝整个数组	  拷贝切片结构（指针、len、cap）
	//使用频率	10%	          90%

	// 数组：固定长度，值类型
	array := [3]int{1, 2, 3}
	array2 := array // 拷贝整个数组
	array2[0] = 100 // 不影响array

	// 切片：动态长度，引用类型
	slice := []int{1, 2, 3}
	slice2 := slice          // 共享底层数组
	slice2[0] = 100          // 影响slice
	slice = append(slice, 4) // 可以动态增长

	// 数组：固定长度
	fixedArr := [3]int{1, 2, 3}
	fmt.Printf("数组: %v, 类型: %T\n", fixedArr, fixedArr)

	// 切片：动态长度
	dynamicSlice := []int{1, 2, 3} // 注意：没有长度
	fmt.Printf("切片: %v, 类型: %T\n", dynamicSlice, dynamicSlice)

	// 切片可以动态增长
	dynamicSlice = append(dynamicSlice, 4, 5)
	fmt.Printf("追加后: %v\n", dynamicSlice)
	fmt.Println()

	// ============ 最佳实践 ============
	fmt.Println("=== 最佳实践 ===")
	fmt.Println()
	fmt.Println("1. 长度已知且固定：使用数组")
	fmt.Println("   例如：var days [7]string  // 一周7天")
	fmt.Println()
	fmt.Println("2. 长度不确定或需要动态变化：使用切片（推荐）")
	fmt.Println("   例如：users := []User{}  // 用户列表")
	fmt.Println()
	fmt.Println("3. 数组作为函数参数：考虑用切片或指针")
	fmt.Println("   例如：func process(arr []int) {...}")
	fmt.Println()
	fmt.Println("4. 实际开发中：90%的情况用切片，10%用数组")
	fmt.Println()

	// ============ 常见陷阱 ============
	fmt.Println("=== 常见陷阱 ===")
	fmt.Println()

	fmt.Println("陷阱1: 数组赋值是拷贝")
	arr9 := [3]int{1, 2, 3}
	arr10 := arr9
	arr10[0] = 100
	fmt.Printf("  arr9: %v\n", arr9)   // [1 2 3]
	fmt.Printf("  arr10: %v\n", arr10) // [100 2 3]
	fmt.Println("  修改arr10不影响arr9")
	fmt.Println()

	fmt.Println("陷阱2: 不同长度的数组是不同类型")
	// var a [3]int
	// var b [5]int
	// a = b  // 编译错误
	fmt.Println("  [3]int 和 [5]int 不能互相赋值")
	fmt.Println()

	fmt.Println("陷阱3: 数组越界会panic")
	arr11 := [3]int{1, 2, 3}
	fmt.Printf("  arr11[2] = %d (正常)\n", arr11[2])
	// fmt.Println(arr11[5])  // panic: index out of range
	fmt.Println("  arr11[5] 会导致panic（运行时错误）")
}

// 数组作为参数（值传递）
func modifyArray(arr [3]int) {
	arr[0] = 100 // 只修改拷贝
	fmt.Printf("  函数内: %v\n", arr)
}

// 数组指针作为参数（引用传递）
func modifyArrayPointer(arr *[3]int) {
	arr[0] = 999 // 修改原数组
	fmt.Printf("  函数内: %v\n", *arr)
}
