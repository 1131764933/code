package main

//练习 1：打印当前时间与命令行参数
import (
	"fmt"
	"os"
	"time"
)

func main() {
	now := time.Now().Format("2006-01-02 15:04:05")
	fmt.Println("当前时间：", now)

	for i := 0; i < len(os.Args); i++ {
		fmt.Println("命令行参数：", os.Args[i])
	}
	fmt.Println("Hello, World!")
}
