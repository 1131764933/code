package main

//：实现 Average 函数,用到error

import (
	"errors"
	"fmt"
)

func Average(numbers []float64) (float64, error) {
	if len(numbers) == 0 {
		return 0, errors.New("切片为空")
	}
	sum := 0.0
	for _, number := range numbers {
		sum += number
	}
	return sum / float64(len(numbers)), nil
}

func main() {
	numbers := []float64{1, 2, 3, 4, 5}
	fmt.Println(Average(numbers))
}
