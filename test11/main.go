package main

//定义Product结构体（ID、Name、PriceCents），添加 JSON 标签，
//实现Discount(percent int)方法计算折扣后价格（返回 float64，处理 percent 合法性）。
import (
	"encoding/json"
	"errors"
	"fmt"
)

type Product struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	PriceCents int    `json:"price_cents"`
}

func (p *Product) Discount(percent int) (float64, error) {
	if percent < 0 || percent > 100 {
		return float64(p.PriceCents), errors.New("折扣百分比必须在0到100之间")
	}
	return float64(p.PriceCents) * (1 - float64(percent)/100), nil
}

func main() {
	p := &Product{
		ID:         1,
		Name:       "Product 1",
		PriceCents: 10000,
	}
	jsonData, err := json.Marshal(p)
	if err != nil {
		fmt.Println("JSON 序列化失败:", err)
		return
	}
	fmt.Println(string(jsonData))

	discountPrice, err := p.Discount(20) // 20%折扣
	if err != nil {
		fmt.Println("discount error:", err)
	} else {
		fmt.Printf("原价：%.2f元，20%%折扣后：%.2f元\n", float64(p.PriceCents)/100, discountPrice)
	}
	_, err = p.Discount(120)
	if err != nil {
		fmt.Println("折扣计算失败:", err)
	}
}
