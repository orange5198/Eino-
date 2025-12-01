package main

import (
	"fmt"
	"sync"
)

// generator 生成从 0 开始的整数序列
func generator(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, n := range nums {
			out <- n
		}
	}()
	return out
}

// square 平方处理
func square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			out <- n * n
		}
	}()
	return out
}

// multiply 乘法处理
func multiply(in <-chan int, factor int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			out <- n * factor
		}
	}()
	return out
}

func main() {
	// Pipeline 模式示例
	fmt.Println("Pipeline 模式示例:")
	nums := generator(1, 2, 3, 4, 5)
	squared := square(nums)
	result := multiply(squared, 2)

	for n := range result {
		fmt.Println(n)
	}

	// Fan-in 模式示例
	fmt.Println("\nFan-in 模式示例:")
	ch1 := generator(1, 3, 5)
	ch2 := generator(2, 4, 6)

	merged := fanIn(ch1, ch2)
	for n := range merged {
		fmt.Println(n)
	}
}

// fanIn 合并多个 channel 的数据
func fanIn(channels ...<-chan int) <-chan int {
	var wg sync.WaitGroup
	out := make(chan int)

	// 为每个输入 channel 启动一个 goroutine
	output := func(c <-chan int) {
		defer wg.Done()
		for n := range c {
			out <- n
		}
	}

	wg.Add(len(channels))
	for _, c := range channels {
		go output(c)
	}

	// 启动一个 goroutine 等待所有输入 channel 完成后关闭输出 channel
	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}
