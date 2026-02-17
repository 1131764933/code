package main

import "fmt"

func init() {
	fmt.Println("init runs before main")
}

func main() {

	fmt.Println("Hello, Go! 人生苦短，let's Go.")
}
