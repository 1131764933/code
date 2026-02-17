package main

//编写泛型高阶函数Filter，接收任意类型切片和谓词函数，返回过滤后的新切片。
import "fmt"

func Filter[T any](slice []T, predicate func(T) bool) []T {
	n := make([]T, 0, len(slice))
	for _, v := range slice {
		if predicate(v) {
			n = append(n, v)
		}
	}
	return n
}

func main() {
	slice := []int{1, 2, 3, 4, 5}
	slice = Filter(slice, func(v int) bool {
		return v%2 == 0
	})
	fmt.Println(slice)
}
