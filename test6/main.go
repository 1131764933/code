package main

//创建切片后截取子切片并修改，观察原切片变化；用 full slice 表达式避免该问题。
import "fmt"

func main() {
	fmt.Println("Hello, World!")
	slice := []int{1, 2, 3, 4, 5}
	slice1 := slice[1:3]
	slice1[0] = 100
	fmt.Println(slice)
	fmt.Println(slice1)
	slice2 := slice[:3]
	slice2[0] = 200
	fmt.Println(slice)
	fmt.Println(slice2)
	slice3 := slice[1:]
	slice3[0] = 300
	fmt.Println(slice)
}
