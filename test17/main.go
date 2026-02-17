package main

//定义ValidationError结构体，
//包含Field（字段名）和Reason（原因），实现Error()方法返回格式化字符串。
import "fmt"

type ValidationError struct {
	Field  string
	Reason string
}

func (e ValidationError) Error() string {
	//fmt.Sprintf()函数用于格式化字符串，将Field和Reason拼接成字符串。
	return fmt.Sprintf("%s: %s", e.Field, e.Reason)
}



func main() {
	//创建一个ValidationError实例，并调用Error()方法打印错误信息。
	err := ValidationError{Field: "age", Reason: "invalid value"}
	fmt.Println(err.Error())
	// Output: age: invalid value
}
