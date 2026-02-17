package main

import "fmt"

func main() {
	i := 0
	defer fmt.Println("defer i:", i) // 注册时i=0，执行时仍打印0
	i++
	fmt.Println("main i:", i) // 打印1
}
