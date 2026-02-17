package main

//练习 3：Post 构造函数（字段校验 + JSON 标签）
//要求：编写NewPost(title string, content string) (*Post, error)，
//要求标题非空、内容可选，补全 JSON 标签，测试序列化。
import (
	"encoding/json"
	"errors"
	"fmt"
)

type Post struct {
	ID      int    `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

func NewPost(title string, content string) (*Post, error) {
	if title == "" {
		return nil, errors.New("标题不能为空")
	}
	return &Post{ID: 1, Title: title, Content: content}, nil
}

func main() {
	post, err := NewPost("Hello, World!", "This is a test post.")
	if err != nil {
		fmt.Println("创建帖子失败:", err)
	}
	jsonData, err := json.Marshal(post)
	if err != nil {
		fmt.Println("序列化失败:", err)
	}

	fmt.Println("帖子内容:", string(jsonData))
}
