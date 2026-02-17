package main

//定义Printer接口（Print() string），让User、Product实现该接口，
//分别返回不同格式的字符串。
import "fmt"

type Printer interface {
	Print() string
}

type User struct {
	ID   int
	Name string
}

func (u *User) Print() string {
	return fmt.Sprintf("User ID: %d, Name: %s", u.ID, u.Name)
}

type Product struct {
	ID    int
	Name  string
	Price float64
}

func (p *Product) Print() string {
	return fmt.Sprintf("Product ID: %d, Name: %s, Price: %.2f", p.ID, p.Name, p.Price)
}

func main() {
	user := &User{ID: 1, Name: "John"}
	product := &Product{ID: 1, Name: "Product 1", Price: 100.0}

	fmt.Println(user.Print())
	fmt.Println(product.Print())
}
