package main

//练习 3：返回 (result, error) 并打印错误
import (
	"errors"
	"fmt"
)

func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("除数不能为0")
	}
	return a / b, nil
}

func main() {
	result, err := divide(10, 0)
	if err != nil {
		fmt.Println("错误：", err)
	} else {
		fmt.Println("结果：", result)
	}
	fmt.Println("Hello, World!")
}
