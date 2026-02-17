package main

//用闭包实现NewCounter(start int) func() int，每次调用返回递增值。
import "fmt"

func NewCounter(start int) func() int {
	count := start
	return func() int {
		count++
		return count
	}
}
func main() {
	counter := NewCounter(0)
	fmt.Println(counter())
	fmt.Println(counter())
	fmt.Println(counter())
}
