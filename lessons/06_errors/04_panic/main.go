// Bài 06.04 — Panic
// Nguồn: https://gobyexample.com/panic (mở rộng thêm)
// Chạy:  go run ./lessons/06_errors/04_panic
//
// LƯU Ý: chương trình này CỐ Ý kết thúc bằng panic ở cuối => exit code 2. Đó là bình thường.
//
// Mục tiêu:
//   - Hiểu panic: dừng luồng bình thường, chạy các defer, rồi kết thúc chương trình.
//   - Nhận biết các runtime panic phổ biến (index out of range, nil map, nil pointer...).
//   - Biết khi nào ĐƯỢC dùng panic (lỗi lập trình, MustXxx khi khởi tạo) và khi nào KHÔNG.
package main

import (
	"errors"
	"fmt"
	"os"
	"regexp"
)

// MustXxx: quy ước cho hàm panic thay vì trả lỗi, dùng khi đầu vào là HẰNG SỐ do lập trình viên
// viết (vd regex trong code). Nếu sai thì là bug => nên phát hiện sớm lúc khởi động.
var emailRe = regexp.MustCompile(`^[^@\s]+@[^@\s]+$`)

func mustPositive(n int) int {
	if n <= 0 {
		panic(fmt.Sprintf("mustPositive: got %d", n))
	}
	return n
}

// tryRun chạy f và báo lại thông điệp panic (dùng recover — chi tiết ở bài 06.05)
// để ta có thể quan sát nhiều loại panic mà chương trình không dừng.
func tryRun(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%-14s => panic: %v\n", name, r)
		}
	}()
	f()
}

func main() {
	/* ======================= 1. Runtime panic thường gặp ======================= */
	fmt.Println("==== 1. Runtime panic thường gặp ====")
	tryRun("index", func() {
		s := []int{1, 2, 3}
		i := 5
		_ = s[i]
	}) // Output: index          => panic: runtime error: index out of range [5] with length 3
	tryRun("nil map", func() {
		var m map[string]int
		m["a"] = 1
	}) // Output: nil map        => panic: assignment to entry in nil map
	tryRun("nil pointer", func() {
		var p *struct{ x int }
		p.x = 1
	}) // Output: nil pointer    => panic: runtime error: invalid memory address or nil pointer dereference
	tryRun("type assert", func() {
		var x any = "s"
		_ = x.(int)
	}) // Output: type assert    => panic: interface conversion: interface {} is string, not int
	tryRun("divide by zero", func() {
		a, b := 1, 0
		_ = a / b
	}) // Output: divide by zero => panic: runtime error: integer divide by zero
	tryRun("closed chan", func() {
		ch := make(chan int)
		close(ch)
		close(ch)
	}) // Output: closed chan    => panic: close of closed channel

	/* ======================= 2. panic do mình gọi ======================= */
	fmt.Println("==== 2. panic do mình gọi ====")
	tryRun("mustPositive", func() { mustPositive(-1) }) // Output: mustPositive   => panic: mustPositive: got -1
	fmt.Println(emailRe.MatchString("a@b.vn"))          // Output: true

	// panic nhận giá trị kiểu any; thường là string hoặc error.
	tryRun("panic(error)", func() { panic(errors.New("boom")) }) // Output: panic(error)   => panic: boom

	/* ======================= 3. Defer vẫn chạy khi panic ======================= */
	fmt.Println("==== 3. Defer vẫn chạy khi panic ====")
	tryRun("with defer", func() {
		defer fmt.Println("cleanup chạy trước khi panic lan ra ngoài")
		panic("oops")
	})
	// Output:
	// cleanup chạy trước khi panic lan ra ngoài
	// with defer     => panic: oops

	/* ======================= 4. Khi nào dùng panic? ======================= */
	fmt.Println("==== 4. Khi nào dùng panic? ====")
	// NÊN panic:
	//   - Lỗi lập trình "không thể xảy ra" (invariant bị vi phạm, switch rơi vào default bất khả).
	//   - Khởi tạo lúc start với dữ liệu hằng (regexp.MustCompile, template.Must).
	// KHÔNG NÊN panic:
	//   - Lỗi có thể dự đoán: file không tồn tại, input người dùng sai, mạng lỗi => trả về error.
	//   - Trong thư viện, để "báo lỗi" cho caller — người dùng thư viện không mong bị crash.
	// TIP: Trong Go, error là cách xử lý lỗi thông thường; panic là ngoại lệ thật sự.

	/* ======================= 5. Panic thật — chương trình kết thúc ======================= */
	fmt.Println("==== 5. Panic thật — chương trình kết thúc ====")
	// Đây là panic duy nhất KHÔNG được recover: in thông điệp + stack trace ra stderr và exit code 2.
	//   panic: a problem
	//
	//   goroutine 1 [running]:
	//   main.main()
	//       .../main.go:NN +0x...
	//   exit status 2
	defer fmt.Println("defer trong main vẫn chạy trước khi chương trình chết")
	if len(os.Args) > 99 { // điều kiện luôn sai — chỉ để vet không cảnh báo code không chạy tới
		return
	}
	panic("a problem")

	// Phần còn lại của ví dụ gốc gobyexample — không bao giờ chạy tới vì panic ở trên.
	// Một cách dùng phổ biến: abort nếu gặp lỗi mà ta không biết (hoặc không muốn) xử lý:
	//   _, err := os.Create("/tmp/file")
	//   if err != nil { panic(err) }
	// GOTCHA: os.Exit thoát ngay KHÔNG chạy defer; panic thì CÓ chạy defer.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Comment dòng panic("a problem") rồi chạy lại: exit code bây giờ là bao nhiêu? (echo $?)
//   2. Thêm tryRun cho slice out of range khi cắt: s[2:1] — đọc thông điệp.
//   3. Gọi panic(fmt.Sprintf(...)) bên trong một goroutine — điều gì xảy ra với toàn chương trình?
