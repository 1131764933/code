package main

//写一个函数 `dedup` 接收 `[]string` 返回去重后的新切片，保持原顺序。

import "fmt"

func main() {
	fmt.Println("Hello, World!")
	slice := []string{"a", "b", "a", "c", "b"}
	fmt.Println(dedup(slice))
}

func dedup(slice []string) []string {
	m := make(map[string]struct{})
	n := make([]string, 0, len(slice))
	for _, v := range slice {
		if _, ok := m[v]; !ok {
			m[v] = struct{}{}
			n = append(n, v)
		}
	}
	return n
}
