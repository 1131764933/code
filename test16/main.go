package main

//定义Box类型，内部持有any类型值，
//提供AsString() string方法，通过类型断言 / 切换返回不同类型的字符串表示。
import (
	"fmt"
)

type Box struct {
	any interface{}
}

func (b Box) AsString() string {
	switch v := b.any.(type) {
	case int:
		return fmt.Sprintf("int: %d", v)
	case string:
		return fmt.Sprintf("string: %s", v)
	case float64:
		return fmt.Sprintf("float64: %f", v)
	default:
		return "unknown type"
	}
}
func main() {
	box := Box{any: 42}
	fmt.Println(box.AsString()) // 输出: int: 42

	box = Box{any: "hello"}
	fmt.Println(box.AsString()) // 输出: string: hello

	box = Box{any: 3.14}
	fmt.Println(box.AsString()) // 输出: float64: 3.140000

	box = Box{any: true}
	fmt.Println(box.AsString()) // 输出: unknown type

}
