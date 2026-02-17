package main

//要求：用 map 统计字符串切片中每个单词出现次数，打印按单词排序后的键值对。

import "fmt"

func main() {
	fmt.Println("Hello, World!")
	slice := []string{"hello", "world", "hello", "go"}
	map1 := make(map[string]int)
	for _, v := range slice {
		map1[v]++
	}
	fmt.Println(map1)
}
