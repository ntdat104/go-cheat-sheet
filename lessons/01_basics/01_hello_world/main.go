// Bài 01.01 — Hello World
// Nguồn: https://gobyexample.com/hello-world (mở rộng thêm)
// Chạy:  go run ./lessons/01_basics/01_hello_world
//
// Mục tiêu:
//   - Hiểu cấu trúc tối thiểu của một chương trình Go: package main + func main.
//   - Phân biệt `go run` (biên dịch tạm rồi chạy) và `go build` (tạo file thực thi).
//   - Biết các công cụ đi kèm: go fmt, go vet, go doc.
//   - Làm quen với fmt.Println / fmt.Printf.
package main

// import khai báo các package mà file này dùng.
// "fmt" (format) là package chuẩn để in/đọc dữ liệu có định dạng.
// GOTCHA: import một package mà không dùng là LỖI BIÊN DỊCH (không phải warning).
// Go cố tình nghiêm khắc để code luôn gọn gàng.
import (
	"fmt"
	"os"
	"runtime"
)

// main là điểm bắt đầu (entry point) của chương trình.
//   - Chỉ package tên `main` mới tạo ra file thực thi được.
//   - func main không nhận tham số và không trả về gì.
//     Muốn đọc tham số dòng lệnh dùng os.Args; muốn trả exit code dùng os.Exit.
func main() {
	/* ======================= 1. Hello world kinh điển ======================= */
	fmt.Println("==== 1. Hello world kinh điển ====")
	fmt.Println("hello world") // Output: hello world

	/* ======================= 2. Println, Print, Printf ======================= */
	fmt.Println("==== 2. Println, Print, Printf ====")
	// Println: tự thêm dấu cách giữa các đối số và xuống dòng ở cuối.
	fmt.Println("xin", "chào", 2025) // Output: xin chào 2025

	// Print: KHÔNG tự xuống dòng; chỉ thêm dấu cách giữa 2 đối số khi cả hai đều không phải string.
	fmt.Print("a", "b", 1, 2, "\n") // Output: ab1 2

	// Printf: in theo "format verb" (động từ định dạng). %s chuỗi, %d số nguyên, %v giá trị bất kỳ.
	name, age := "Gopher", 15
	fmt.Printf("%s năm nay %d tuổi\n", name, age) // Output: Gopher năm nay 15 tuổi
	// TIP: %v in mọi thứ, %+v in struct kèm tên field, %T in kiểu dữ liệu.
	fmt.Printf("%v %T\n", age, age) // Output: 15 int

	/* ======================= 3. Thông tin môi trường ======================= */
	fmt.Println("==== 3. Thông tin môi trường ====")
	// runtime cho biết phiên bản Go và hệ điều hành đang chạy.
	fmt.Println("Go version:", runtime.Version()) // Output (ví dụ): Go version: go1.26.1
	fmt.Println("OS/Arch:", runtime.GOOS+"/"+runtime.GOARCH)
	// Output (ví dụ): OS/Arch: darwin/arm64

	// os.Args[0] là đường dẫn tới file thực thi. Với `go run` đó là file tạm trong thư mục cache.
	fmt.Println("số tham số dòng lệnh:", len(os.Args)-1) // Output: số tham số dòng lệnh: 0

	/* ======================= 4. go run vs go build ======================= */
	fmt.Println("==== 4. go run vs go build ====")
	// go run ./lessons/01_basics/01_hello_world
	//     -> biên dịch vào thư mục tạm, chạy ngay, rồi bỏ file thực thi. Tiện khi học/thử nghiệm.
	// go build -o hello ./lessons/01_basics/01_hello_world
	//     -> tạo file thực thi `hello` (static binary, không cần cài Go trên máy đích).
	//     ./hello
	// GOOS=linux GOARCH=amd64 go build ...
	//     -> cross-compile: build cho Linux ngay trên macOS/Windows.
	fmt.Println("go run = build tạm + chạy; go build = tạo binary")

	/* ======================= 5. Công cụ đi kèm ======================= */
	fmt.Println("==== 5. Công cụ đi kèm ====")
	// go fmt ./...    -> định dạng code theo chuẩn duy nhất (tab, khoảng trắng...). Không cãi nhau về style!
	// gofmt -l .      -> liệt kê file chưa được format (dùng trong CI).
	// go vet ./...    -> phát hiện lỗi đáng ngờ (Printf sai verb, copy mutex...).
	// go doc fmt.Println -> xem tài liệu ngay trong terminal.
	// TIP: Cấu hình editor tự chạy gofmt/goimports khi lưu file.
	fmt.Println("hãy chạy: gofmt -l . && go vet ./...")

	// GOTCHA: Dấu `{` mở khối PHẢI nằm cùng dòng với `func main()`.
	// Go tự chèn dấu `;` ở cuối dòng, nên viết `{` xuống dòng sẽ gây lỗi cú pháp.

	// GOTCHA: Biến khai báo mà không dùng cũng là lỗi biên dịch: "declared and not used".
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Build thành binary bằng `go build -o /tmp/hello ./lessons/01_basics/01_hello_world` rồi chạy `/tmp/hello a b`.
//      Quan sát dòng "số tham số dòng lệnh".
//   2. Thêm `import "strings"` mà không dùng, chạy lại và đọc thông báo lỗi.
//   3. Thử `fmt.Printf("%d\n", "abc")` rồi chạy `go vet` xem nó cảnh báo gì.
