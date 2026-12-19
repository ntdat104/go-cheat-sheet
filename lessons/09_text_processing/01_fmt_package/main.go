// Bài 09.01 — Package fmt (in ấn, định dạng, đọc dữ liệu)
// Nguồn: bổ sung (bài người học tự viết; nền tảng cho https://gobyexample.com/string-formatting)
// Chạy:  go run ./lessons/09_text_processing/01_fmt_package
//
// Mục tiêu:
//   - Phân biệt nhóm Print / Println / Printf và các biến thể S* (trả string), F* (ghi io.Writer).
//   - Nắm các verb cơ bản: %v %+v %#v %T %d %f %s %t %c %p.
//   - Tạo error có định dạng bằng fmt.Errorf.
//   - Đọc dữ liệu bằng Scan / Sscan / Sscanf / Fscan (từ stdin, string, io.Reader).
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	/* ================================================== fmt.Print ================================================== */
	// Print KHÔNG tự thêm khoảng trắng giữa các string và KHÔNG xuống dòng.
	fmt.Print("Hello")
	fmt.Print("World")
	fmt.Print("!") // Output: HelloWorld!

	fmt.Print("\n")                     // Add newline
	fmt.Print("Hello ", "World", "!\n") // Output: Hello World!

	// GOTCHA: Print chỉ chèn khoảng trắng giữa 2 toán hạng khi CẢ HAI đều không phải string.
	fmt.Print(1, 2, "a", "b", 3, "\n") // Output: 1 2ab3

	/* ================================================== fmt.Println ================================================== */
	// Println LUÔN chèn khoảng trắng giữa các toán hạng và thêm "\n" ở cuối.
	fmt.Println("Hello", "World", "!") // Output: Hello World !

	fmt.Println("Line 1")
	fmt.Println("Line 2")

	// fmt.Println can print any type
	name := "Go"
	version := 1.22
	fmt.Println("Language:", name, "Version:", version)
	// Output: Language: Go Version: 1.22

	/* ================================================== fmt.Printf ================================================== */
	// Printf nhận một format string chứa các "verb" (động từ định dạng) bắt đầu bằng %.
	fmt.Printf("Hello %s!\n", "World") // Output: Hello World!

	// Common format verbs:
	fmt.Printf("Integer: %d\n", 42)       // %d - decimal integer        → Integer: 42
	fmt.Printf("Float: %f\n", 3.14159)    // %f - float (mặc định 6 số lẻ) → Float: 3.141590
	fmt.Printf("String: %s\n", "Golang")  // %s - string                  → String: Golang
	fmt.Printf("Boolean: %t\n", true)     // %t - boolean                 → Boolean: true
	fmt.Printf("Character: %c\n", 65)     // %c - character (A)           → Character: A
	fmt.Printf("Type: %T\n", 3.14)        // %T - type of variable        → Type: float64
	fmt.Printf("Pointer: %p\n", &version) // %p - pointer address
	// Output (ví dụ): Pointer: 0xc000012345

	// Float formatting
	fmt.Printf("Pi (2 decimals): %.2f\n", 3.14159) // Output: Pi (2 decimals): 3.14
	fmt.Printf("Pi (5 decimals): %.5f\n", 3.14159) // Output: Pi (5 decimals): 3.14159

	// Combine strings, integers, etc.
	age := 25
	fmt.Printf("%s is %d years old.\n", name, age) // Output: Go is 25 years old.

	// GOTCHA: Printf không tự xuống dòng — quên "\n" là output dính vào dòng sau.
	// TIP: `go vet` kiểm tra format string: sai số lượng/kiểu đối số sẽ bị cảnh báo.

	/* ================================================== fmt.Sprintf ================================================== */
	// Nhóm S* trả về string thay vì in ra — dùng để build message, key cache, log...
	s1 := fmt.Sprint("Go", "Lang", 2025)   // "GoLang2025" (2025 là số nhưng đứng sau string → không có space)
	s2 := fmt.Sprintln("Go", "Lang", 2025) // includes space + newline
	s3 := fmt.Sprintf("Hello, %s! %d + %d = %d", "Gopher", 2, 3, 2+3)
	fmt.Print(s1, "\n", s2, s3, "\n")
	// Output:
	// GoLang2025
	// Go Lang 2025
	// Hello, Gopher! 2 + 3 = 5

	/* ================================================== fmt.Errorf ================================================== */
	// Errorf tạo error có định dạng. Dùng %w (thay vì %v) để "bọc" (wrap) một error khác,
	// giúp errors.Is / errors.As tra ngược được (xem chặng 06_errors).
	err2 := fmt.Errorf("error: invalid user id %d", 123)
	fmt.Println(err2) // Output: error: invalid user id 123

	/* ================================================== FORMAT VERBS EXAMPLES ================================================== */
	type User struct {
		Name string
		Age  int
	}
	u := User{"Tí", 21}

	fmt.Printf("%%v  → %v\n", u)  // default                    → {Tí 21}
	fmt.Printf("%%+v → %+v\n", u) // include field names        → {Name:Tí Age:21}
	fmt.Printf("%%#v → %#v\n", u) // Go syntax representation   → main.User{Name:"Tí", Age:21}
	fmt.Printf("%%T  → %T\n", u)  // type                       → main.User
	fmt.Printf("%%p  → %p\n", &u)
	// Output (ví dụ): %p  → 0xc000010030
	// TIP: "%%" in ra một ký tự % thật.

	/* ================================================== io.Writer ================================================== */
	// Nhóm F* (Fprint, Fprintf, Fprintln) ghi vào BẤT KỲ io.Writer nào:
	// file, os.Stderr, bytes.Buffer, http.ResponseWriter, strings.Builder...
	fmt.Println("\n=== 3. Write to io.Writer ===")

	// Bản gốc ghi thẳng vào thư mục hiện tại:
	//   f, err := os.Create("output.txt")
	// Theo quy ước repo, file tạm phải nằm trong os.MkdirTemp và được dọn dẹp.
	dir, err := os.MkdirTemp("", "fmt-demo-*")
	if err != nil {
		fmt.Println("Error creating temp dir:", err)
		return
	}
	defer os.RemoveAll(dir) // dọn dẹp toàn bộ thư mục tạm khi main kết thúc

	path := filepath.Join(dir, "output.txt")
	f, err := os.Create(path)
	if err != nil {
		fmt.Println("Error creating file:", err)
		return
	}
	fmt.Fprint(f, "This is written using Fprint.\n")
	fmt.Fprintf(f, "Current time: %v\n", time.Now())
	fmt.Fprintln(f, "End of file writing example.")
	// Đóng file trước khi đọc lại (thay cho `defer f.Close()` của bản gốc)
	// để chắc chắn dữ liệu đã được flush xuống đĩa.
	if err := f.Close(); err != nil {
		fmt.Println("Error closing file:", err)
		return
	}
	fmt.Println("→ Written to output.txt (trong thư mục tạm)")

	content, _ := os.ReadFile(path)
	fmt.Print(string(content))
	// Output (ví dụ):
	// This is written using Fprint.
	// Current time: 2026-12-19 10:00:00.123 +0700 +07 m=+0.000123
	// End of file writing example.

	/* ================================================== Scan from stdin ================================================== */
	// Bản gốc đọc từ bàn phím (stdin) — chương trình sẽ đứng chờ người dùng gõ:
	//   var name2 string
	//   fmt.Print("Enter your name: ")
	//   fmt.Scanln(&name2)
	//   fmt.Printf("Hello, %s!\n", name2)
	//
	// Theo quy ước repo (không chờ stdin), ta giả lập stdin bằng strings.NewReader.
	// fmt.Scanln(&x) thực chất chính là fmt.Fscanln(os.Stdin, &x).
	fakeStdin := strings.NewReader("Gopher\n")
	var name2 string
	fmt.Print("Enter your name: ")
	fmt.Fscanln(fakeStdin, &name2)
	fmt.Println()                     // vì không có người gõ Enter nên tự xuống dòng
	fmt.Printf("Hello, %s!\n", name2) // Output: Hello, Gopher!
	// GOTCHA: Scanln dừng ở khoảng trắng — "Nguyen Van A" chỉ đọc được "Nguyen".
	// TIP: muốn đọc cả dòng, dùng bufio.Scanner hoặc bufio.Reader.ReadString('\n').

	/* ================================================== Scan from string ================================================== */
	// Sscan coi mọi khoảng trắng (kể cả nhiều space) là dấu phân cách.
	str := "42  3.14     Go"
	var i int
	var fnum float64
	var word string
	fmt.Sscan(str, &i, &fnum, &word)
	fmt.Printf("Scanned from string → i=%d, f=%.2f, word=%s\n", i, fnum, word)
	// Output: Scanned from string → i=42, f=3.14, word=Go

	str2 := "John 25"
	var user string
	var age2 int
	fmt.Sscanf(str2, "%s %d", &user, &age2)
	fmt.Printf("Sscanf parsed → user=%s, age=%d\n", user, age2)
	// Output: Sscanf parsed → user=John, age=25

	// GOTCHA: các hàm Scan trả về (n int, err error) — code thật nên kiểm tra err.
	var bad int
	n, err := fmt.Sscan("abc", &bad)
	fmt.Println("n =", n, "| err =", err) // Output: n = 0 | err = expected integer

	/* ================================================== SCAN FROM io.Reader ================================================== */
	r := strings.NewReader("Golang 2025")
	var lang string
	var year int
	fmt.Fscan(r, &lang, &year)
	fmt.Printf("Read from io.Reader → lang=%s, year=%d\n", lang, year)
	// Output: Read from io.Reader → lang=Golang, year=2025
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Đổi fakeStdin thành strings.NewReader("Nguyen Van A\n") — name2 nhận được gì? Vì sao?
//   2. In bảng 3 user với Printf sao cho cột tên rộng 10 ký tự, căn trái (gợi ý: %-10s, xem bài 02).
//   3. Viết Errorf bọc err2 bằng %w rồi dùng errors.Is để kiểm tra.
