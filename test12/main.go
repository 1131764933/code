package main

//定义Employee结构体，嵌入User和Audit，新增Title字段，
//演示字段提升、显式访问及冲突处理（模拟同名字段场景）。
import "fmt"

type User struct {
	ID   int
	Name string
}

type Audit struct {
	ID   int
	Time string
}

type Employee struct {
	User
	Audit
	Title string
}

func (e *Employee) GetName() string {
	return e.Name
}

func (e *Employee) GetTitle() string {
	return e.Title
}

func (e *Employee) GetID() int {
	return e.User.ID
}

func (e *Employee) GetTime() string {
	return e.Time
}

func (e *Employee) GetAuditID() int {
	return e.Audit.ID
}

func main() {
	e := &Employee{
		User:  User{ID: 1, Name: "John"},
		Audit: Audit{ID: 1, Time: "2021-01-01"},
		Title: "Manager",
	}
	fmt.Println("Employee Name:", e.GetName())
	fmt.Println("Employee Title:", e.GetTitle())
	fmt.Println("Employee ID:", e.GetID())
	fmt.Println("Employee Audit ID:", e.GetAuditID())
	fmt.Println("Employee Time:", e.GetTime())
}
