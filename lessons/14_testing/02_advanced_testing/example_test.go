package main

import (
	"fmt"
	"strings"
)

// Example function: tên ExampleXxx (Xxx = tên hàm/kiểu được minh hoạ).
// go test chạy nó và so stdout với comment "Output:" ở cuối hàm.
// Đồng thời `go doc` / pkg.go.dev hiển thị nó như ví dụ sử dụng.
func ExampleReverse() {
	fmt.Println(Reverse("Hello, 世界"))
	fmt.Println(Reverse(Reverse("gopher")))
	// Output:
	// 界世 ,olleH
	// gopher
}

// Hậu tố _xxx (chữ thường) để có nhiều ví dụ cho cùng một hàm.
func ExampleSlugify_punctuation() {
	fmt.Println(Slugify("C++ vs Go?"))
	// Output: c-vs-go
}

func ExampleParseConfig() {
	cfg, err := ParseConfig(strings.NewReader("name = api\nport = 8080"))
	fmt.Println(cfg.Name, cfg.Port, err)
	// Output: api 8080 <nil>
}

// "Unordered output:" khi thứ tự dòng không xác định (vd duyệt map).
func Example_unorderedOutput() {
	for k, v := range map[string]int{"a": 1, "b": 2, "c": 3} {
		fmt.Println(k, v)
	}
	// Unordered output:
	// c 3
	// a 1
	// b 2
}

// GOTCHA: Example KHÔNG có comment Output thì chỉ được biên dịch, không được chạy.
