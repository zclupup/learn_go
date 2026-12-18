package main

import "fmt"

// 目标：用一段小程序串起来常见 Go 语法
// 你可以每次只改一个函数，然后 go run 看输出变化

func isPass(score int) bool {
	return score >= 60
}

func sum(nums []int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func average(nums []int) float64 {
	if len(nums) == 0 {
		return 0
	}
	return float64(sum(nums)) / float64(len(nums))
}

func main() {
	fmt.Println("== Lesson 44: Syntax Warmup ==")

	// 1) 变量与类型推断
	name := "zhangcl"
	age := 23
	isStudent := true
	fmt.Println("name:", name, "age:", age, "isStudent:", isStudent)

	// 2) if 判断
	score := 78
	if isPass(score) {
		fmt.Println("score", score, "pass")
	} else {
		fmt.Println("score", score, "fail")
	}

	// 3) for 循环 + 切片
	nums := []int{10, 20, 30, 40}
	fmt.Println("nums:", nums)
	for i, v := range nums {
		fmt.Printf("index=%d value=%d\n", i, v)
	}

	// 4) 函数调用与返回值
	total := sum(nums)
	avg := average(nums)
	fmt.Println("sum:", total)
	fmt.Printf("average: %.2f\n", avg)

	// 5) append 追加
	nums = append(nums, 50)
	fmt.Println("after append:", nums)
}
