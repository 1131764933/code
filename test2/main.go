package main

//练习 2：字符串字节长度与 rune 数
//要求：定义字符串变量（如 s := "Go语言123"）
//分别输出其字节长度、rune 数，并通过 range 遍历打印每个字符。
import "fmt"

func main() {
	s := "Go语言123"
	fmt.Println("字符串：", s)
	fmt.Println("字节长度：", len(s))
	fmt.Println("rune 数：", len([]rune(s)))
	for _, v := range s {
		fmt.Println(v)
	}
	fmt.Println("Hello, World!")
}
