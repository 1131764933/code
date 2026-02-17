package main

//编写LogAll(ps []Printer)函数，遍历切片并打印每个元素的Print()结果。
import "fmt"

//定义Printer接口，包含Print()方法

type Printer interface {
	Print()
}

type Person struct {
	Name string
	Age  int
}

func (p Person) Print() {
	fmt.Printf("Name: %s, Age: %d\n", p.Name, p.Age)
}

func LogAll(ps []Printer) {
	for _, p := range ps {
		p.Print()
	}
}

func main() {
	people := []Printer{
		Person{Name: "John", Age: 30},
		Person{Name: "Jane", Age: 25},
	}
	// LogAll(people)
	LogAll(people)
}
