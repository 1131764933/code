package main

//实现safeCall(fn func())，通过defer+recover捕获 panic，打印 panic 信息和堆栈。

import (
	"fmt"
	"log"
	"runtime/debug"
)

// safeCall 捕获函数执行中的panic，记录堆栈
func safeCall(fn func()) {
	defer func() {
		// 捕获panic
		if r := recover(); r != nil {
			// 打印panic信息和堆栈
			log.Printf("=== PANIC DETECTED ===\nPanic value: %v\n=== STACK TRACE ===\n%s", r, debug.Stack())
		}
	}()
	// 执行目标函数
	fn()
}
func main() {
	// 测试1：正常函数
	fmt.Println("测试正常函数：")
	safeCall(func() {
		fmt.Println("执行正常逻辑")
	})
	// 测试2：触发panic的函数
	fmt.Println("\n测试panic函数：")
	safeCall(func() {
		fmt.Println("执行panic逻辑")
		// 模拟空指针panic
		var p *string
		*p = "test" // 触发panic: runtime error: invalid memory address or nil pointer dereference
	})

	// 测试3：数组越界panic
	fmt.Println("\n测试数组越界panic：")
	safeCall(func() {
		arr := []int{1, 2, 3}
		fmt.Println(arr[10]) // 触发panic: index out of range [10] with length 3
	})
}
