package main

import (
	"fmt"
	"sort"
)

func main() {
	//Map 映射是Go语言内置的一种类型，基本语法 map[KeyType]ValueType

	//map[string]int        // key是string，value是int
	//map[int]string        // key是int，value是string
	//map[string]Person     // key是string，value是结构体

	//map的特点：
	// map集合使用前一定要make
	// map的key-value 是无序的
	// key是不可以重复的，如果重复，则替换,value可以重复

	// 1. Map的定义和创建

	// 方式1: 声明map（零值为nil）
	var map1 map[string]int
	fmt.Printf("map1: %v, 长度: %d, 是否nil: %t\n", map1, len(map1), map1 == nil)
	// map1["key"] = 1  // panic: assignment to entry in nil map

	// 方式2: 使用make创建（推荐）
	map2 := make(map[string]int)
	fmt.Printf("map2: %v, 长度: %d\n", map2, len(map2))

	// 方式3: 使用字面量创建
	map3 := map[string]int{
		"apple":  5,
		"banana": 3,
		"orange": 7,
	}
	fmt.Printf("map3: %v, 长度: %d\n", map3, len(map3))

	// 方式4: 指定初始容量（性能优化）
	map4 := make(map[string]int, 100) // 预分配100个元素的容量
	fmt.Printf("map4: %v, 长度: %d\n", map4, len(map4))
	fmt.Println()

	//  Map的基本操作
	scores := make(map[string]int)

	// 添加/修改元素
	scores["张三"] = 95
	scores["李四"] = 87
	scores["王五"] = 92
	fmt.Printf("添加后: %v\n", scores)

	// 访问元素
	score := scores["张三"]
	fmt.Printf("张三的分数: %d\n", score)

	// 访问不存在的key（返回零值）
	score2 := scores["赵六"]
	fmt.Printf("赵六的分数: %d (零值)\n", score2)

	// 判断key是否存在（重要！）
	score3, exists := scores["张三"]
	if exists {
		fmt.Printf("张三存在，分数: %d\n", score3)
	}

	score4, exists := scores["赵六"]
	if exists {
		fmt.Printf("赵六存在，分数: %d\n", score4)
	} else {
		fmt.Printf("赵六不存在\n")
	}

	// 修改元素
	scores["张三"] = 98
	fmt.Printf("修改后: %v\n", scores)

	// 删除元素，delete是一个内置函数，如果key存在，则删除key-value，如果key不存在，则步操作
	delete(scores, "李四")
	fmt.Printf("删除李四后: %v\n", scores)

	// 删除不存在的key（不会panic）
	delete(scores, "不存在的key")

	//如果删除所有key，只能遍历一个一个删除，或者map = make(...) 创建一个新的，让原来的成为垃圾，被gc回收

	// 获取长度
	fmt.Printf("map长度: %d\n", len(scores))

	// Map的遍历
	fruits := map[string]int{
		"apple":  10,
		"banana": 5,
		"orange": 8,
		"grape":  12,
	}

	// 遍历key和value
	fmt.Println("遍历key和value:")
	for key, value := range fruits {
		fmt.Printf("  %s: %d\n", key, value)
	}

	// 只遍历key
	fmt.Println("只遍历key:")
	for key := range fruits {
		fmt.Printf("  %s\n", key)
	}

	// 只遍历value
	fmt.Println("只遍历value:")
	for _, value := range fruits {
		fmt.Printf("  %d\n", value)
	}
	fmt.Println()

	// Map的重要特点

	// 特点1: Map是无序的
	fmt.Println("特点1: Map是无序的")
	m := map[string]int{"a": 1, "b": 2, "c": 3, "d": 4}
	fmt.Print("第1次遍历: ")
	for k := range m {
		fmt.Printf("%s ", k)
	}
	fmt.Println()
	fmt.Print("第2次遍历: ")
	for k := range m {
		fmt.Printf("%s ", k)
	}
	fmt.Println()
	fmt.Println("注意: 每次遍历顺序可能不同！")
	fmt.Println()

	// 特点2: Map是引用类型
	fmt.Println("特点2: Map是引用类型")
	map5 := map[string]int{"a": 1, "b": 2}
	map6 := map5 // 共享底层数据

	map6["a"] = 100
	fmt.Printf("map5: %v\n", map5) // 被影响了
	fmt.Printf("map6: %v\n", map6)
	fmt.Println("修改map6会影响map5")
	fmt.Println()

	// 特点3: key必须是可比较类型
	fmt.Println("特点3: key必须是可比较类型")
	fmt.Println("可以作为key: int, string, float, bool, 指针, 数组, 结构体(字段可比较)")
	fmt.Println("不能作为key: slice, map, function")
	fmt.Println()

	// ============ 5. 不同类型的Map ============
	fmt.Println("--- 5. 不同类型的Map ---")

	// int作为key
	ages := map[int]string{
		1: "张三",
		2: "李四",
		3: "王五",
	}
	fmt.Printf("int作为key: %v\n", ages)

	// 结构体作为value
	type Person struct {
		Name string
		Age  int
	}
	people := map[string]Person{
		"p1": {Name: "张三", Age: 25},
		"p2": {Name: "李四", Age: 30},
	}
	fmt.Printf("结构体作为value: %v\n", people)

	// map嵌套map
	nested := map[string]map[string]int{
		"class1": {"math": 90, "english": 85},
		"class2": {"math": 88, "english": 92},
	}
	fmt.Printf("嵌套map: %v\n", nested)
	fmt.Println()

	// 6. Map作为函数参数

	testMap := map[string]int{"a": 1, "b": 2}
	fmt.Printf("调用前: %v\n", testMap)

	modifyMap(testMap)
	fmt.Printf("调用后: %v (被修改了)\n", testMap)
	fmt.Println("Map是引用类型，函数内修改会影响原map")
	fmt.Println()

	// 检查key是否存在

	data := map[string]int{"exists": 100}

	// 模式1: 只获取值（可能是零值）
	value1 := data["exists"]
	fmt.Printf("exists的值: %d\n", value1)

	value2 := data["not_exists"]
	fmt.Printf("not_exists的值: %d (零值，无法判断是否存在)\n", value2)

	// 模式2: 同时获取值和存在性（推荐）
	if value, exists := data["exists"]; exists {
		fmt.Printf("exists存在，值为: %d\n", value)
	}

	if value, exists := data["not_exists"]; exists {
		fmt.Printf("not_exists存在，值为: %d\n", value)
	} else {
		fmt.Printf("not_exists不存在\n")
	}

	// Map的实际应用

	// 示例1: 统计单词频率
	text := "hello world hello go world go go"
	wordCount := countWords(text)
	fmt.Printf("单词频率: %v\n", wordCount)

	// 示例2: 去重
	numbers := []int{1, 2, 3, 2, 4, 3, 5, 1}
	unique := removeDuplicates(numbers)
	fmt.Printf("原数组: %v\n", numbers)
	fmt.Printf("去重后: %v\n", unique)

	// 示例3: 分组
	students := []Student{
		{Name: "张三", Grade: "A"},
		{Name: "李四", Grade: "B"},
		{Name: "王五", Grade: "A"},
		{Name: "赵六", Grade: "B"},
	}
	grouped := groupByGrade(students)
	fmt.Println("按成绩分组:")
	for grade, stds := range grouped {
		fmt.Printf("  %s: %v\n", grade, stds)
	}
	fmt.Println()

	// 有序遍历Map ============

	unsorted := map[string]int{
		"dog":  3,
		"cat":  2,
		"bird": 5,
		"fish": 1,
		"lion": 4,
	}

	fmt.Println("原始map（无序）:")
	for k, v := range unsorted {
		fmt.Printf("  %s: %d\n", k, v)
	}

	fmt.Println("按key排序遍历:")
	sortedTraversal(unsorted)
	fmt.Println()

	// ============ 10. nil map vs 空map ============
	fmt.Println("--- 10. nil map vs 空map ---")

	var nilMap map[string]int       // nil map
	emptyMap := map[string]int{}    // 空map
	makeMap := make(map[string]int) // 空map

	fmt.Printf("nil map: %v, len=%d, ==nil: %t\n",
		nilMap, len(nilMap), nilMap == nil)
	fmt.Printf("空map1: %v, len=%d, ==nil: %t\n",
		emptyMap, len(emptyMap), emptyMap == nil)
	fmt.Printf("空map2: %v, len=%d, ==nil: %t\n",
		makeMap, len(makeMap), makeMap == nil)

	// nil map可以读取，但不能写入
	fmt.Printf("读取nil map: %d\n", nilMap["key"])
	// nilMap["key"] = 1  // panic!

	// 空map可以正常使用
	emptyMap["key"] = 1
	fmt.Printf("写入空map: %v\n", emptyMap)
	fmt.Println()

	// ============ Go vs Java 对比 ============
	fmt.Println("=== Go Map vs Java HashMap ===\n")

	fmt.Println("┌─────────────┬──────────────────┬──────────────────┐")
	fmt.Println("│ 操作        │ Go Map           │ Java HashMap     │")
	fmt.Println("├─────────────┼──────────────────┼──────────────────┤")
	fmt.Println("│ 创建        │ make(map[K]V)    │ new HashMap<>()  │")
	fmt.Println("│ 添加        │ m[k] = v         │ map.put(k, v)    │")
	fmt.Println("│ 获取        │ v := m[k]        │ v = map.get(k)   │")
	fmt.Println("│ 删除        │ delete(m, k)     │ map.remove(k)    │")
	fmt.Println("│ 存在性      │ v, ok := m[k]    │ map.containsKey()│")
	fmt.Println("│ 长度        │ len(m)           │ map.size()       │")
	fmt.Println("│ 遍历        │ for k,v:=range m │ for(Entry e:map) │")
	fmt.Println("│ 有序性      │ 无序             │ 无序             │")
	fmt.Println("└─────────────┴──────────────────┴──────────────────┘")
	fmt.Println()

	// ============ 常见陷阱 ============

	fmt.Println("陷阱1: nil map不能写入")
	trap1()
	fmt.Println()

	fmt.Println("陷阱2: Map是引用类型")
	trap2()
	fmt.Println()

	fmt.Println("陷阱3: 并发读写不安全")
	fmt.Println("  多个goroutine同时读写map会panic")
	fmt.Println("  解决方案: 使用sync.Map或加锁")
	fmt.Println()

	fmt.Println("陷阱4: 遍历时删除元素是安全的")
	trap4()
	fmt.Println()

	// ============ 最佳实践 ============
	fmt.Println("=== 最佳实践 ===")
	fmt.Println()
	fmt.Println("1. 检查key是否存在")
	fmt.Println("   if value, exists := m[key]; exists {")
	fmt.Println("       // key存在")
	fmt.Println("   }")
	fmt.Println()

	fmt.Println("2. 使用make创建map，不要使用nil map")
	fmt.Println("   m := make(map[string]int)  // ✅")
	fmt.Println("   var m map[string]int       // ❌ nil map")
	fmt.Println()

	fmt.Println("3. 预分配容量（大map性能优化）")
	fmt.Println("   m := make(map[string]int, 1000)")
	fmt.Println()

	fmt.Println("4. 需要有序遍历，先对key排序")
	fmt.Println("   keys := make([]string, 0, len(m))")
	fmt.Println("   for k := range m { keys = append(keys, k) }")
	fmt.Println("   sort.Strings(keys)")
	fmt.Println()

	fmt.Println("5. 并发访问使用sync.Map或互斥锁")
	fmt.Println("   var mu sync.Mutex")
	fmt.Println("   mu.Lock()")
	fmt.Println("   m[key] = value")
	fmt.Println("   mu.Unlock()")
	fmt.Println()

	fmt.Println("6. Map不能直接比较，只能与nil比较")
	fmt.Println("   m1 == nil  // ✅")
	fmt.Println("   m1 == m2   // ❌ 编译错误")
}

// ============ 辅助函数 ============

// 修改map
func modifyMap(m map[string]int) {
	m["a"] = 100
	m["c"] = 3
}

// 统计单词频率
func countWords(text string) map[string]int {
	words := map[string]int{}
	current := ""

	for _, char := range text + " " {
		if char == ' ' {
			if current != "" {
				words[current]++
				current = ""
			}
		} else {
			current += string(char)
		}
	}

	return words
}

// 数组去重
func removeDuplicates(nums []int) []int {
	seen := make(map[int]bool)
	result := []int{}

	for _, num := range nums {
		if !seen[num] {
			seen[num] = true
			result = append(result, num)
		}
	}

	return result
}

// 学生结构
type Student struct {
	Name  string
	Grade string
}

// 按成绩分组
func groupByGrade(students []Student) map[string][]Student {
	groups := make(map[string][]Student)

	for _, student := range students {
		groups[student.Grade] = append(groups[student.Grade], student)
	}

	return groups
}

// 有序遍历
func sortedTraversal(m map[string]int) {
	// 提取所有key
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}

	// 对key排序
	sort.Strings(keys)

	// 按顺序遍历
	for _, k := range keys {
		fmt.Printf("  %s: %d\n", k, m[k])
	}
}

// 陷阱1: nil map不能写入
func trap1() {
	var m map[string]int // nil map

	// 读取是安全的
	value := m["key"]
	fmt.Printf("  读取nil map: %d\n", value)

	// 写入会panic
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("  写入nil map panic: %v\n", r)
		}
	}()

	m["key"] = 1 // panic!
}

// 陷阱2: Map是引用类型
func trap2() {
	m1 := map[string]int{"a": 1, "b": 2}
	m2 := m1 // 共享底层数据

	fmt.Printf("  m1: %v\n", m1)
	fmt.Printf("  m2: %v\n", m2)

	m2["a"] = 100
	fmt.Println("  修改m2后:")
	fmt.Printf("  m1: %v (被影响了)\n", m1)
	fmt.Printf("  m2: %v\n", m2)
}

// 陷阱4: 遍历时删除
func trap4() {
	m := map[string]int{
		"a": 1,
		"b": 2,
		"c": 3,
		"d": 4,
	}

	fmt.Printf("  原map: %v\n", m)

	// 遍历时删除是安全的
	for k := range m {
		if m[k]%2 == 0 {
			delete(m, k)
		}
	}

	fmt.Printf("  删除偶数后: %v\n", m)

	//Map映射记心间：
	//键值对应很方便，
	//make创建别用nil，
	//写入nil会panic。
	//
	//Map遍历是无序，
	//每次顺序都不同，
	//需要有序先排key，
	//sort包来帮忙。
	//
	//Map是引用类型，
	//赋值共享底层数据，
	//修改一个都影响，
	//这点要记牢。
	//
	//检查key是否存在，
	//两个返回值最好，
	//value和exists，
	//判断准确不出错。
	//
	//并发访问要小心，
	//多个goroutine不安全，
	//加锁或用sync.Map，
	//保证安全不panic。
}
