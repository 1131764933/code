package main

//实现WrapLoad(id int) error，
//调用底层load函数并多层包装错误，使用errors.Is/As解析错误链。
import (
	"errors"
	"fmt"
)

func WrapLoad(id int) error {
	err := load(id)
	if err != nil {
		return fmt.Errorf("load %d: %w", id, err)
	}
	
	return nil
}
func load(id int) error {
	return fmt.Errorf("load %d: %w", id, nil)
}
func main() {
	err := WrapLoad(1)
	fmt.Println(err)
	fmt.Println(errors.Is(err, nil))

}
