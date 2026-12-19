// Bài 06.03 — Defer
// Nguồn: https://gobyexample.com/defer (mở rộng thêm)
// Chạy:  go run ./lessons/06_errors/03_defer
//
// Mục tiêu:
//   - Dùng defer để dọn dẹp tài nguyên (giống finally/ensure ở ngôn ngữ khác).
//   - Nắm thứ tự LIFO và việc đối số được đánh giá NGAY lúc gặp defer.
//   - Tránh bẫy defer trong vòng lặp.
//   - Dùng defer để sửa named return (bắt lỗi Close, ghi log, đo thời gian).
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Phần gốc gobyexample: tạo file, ghi, rồi đóng bằng defer.
// Thay vì /tmp cố định, ta dùng os.MkdirTemp để an toàn và tự dọn dẹp.
func createFile(p string) *os.File {
	fmt.Println("creating")
	f, err := os.Create(p)
	if err != nil {
		panic(err)
	}
	return f
}

func writeFile(f *os.File) {
	fmt.Println("writing")
	fmt.Fprintln(f, "data")
}

func closeFile(f *os.File) {
	fmt.Println("closing")
	err := f.Close()
	// Quan trọng: kiểm tra lỗi khi Close, kể cả trong hàm defer.
	if err != nil {
		panic(err)
	}
}

func demoFile(dir string) {
	f := createFile(filepath.Join(dir, "defer.txt"))
	// Ngay sau khi mở file thành công, defer việc đóng file.
	// closeFile chạy khi demoFile kết thúc, SAU writeFile.
	defer closeFile(f)
	writeFile(f)
}

// counter trả về giá trị đã được sửa trong defer — nhờ named return (kết quả có tên).
func counter() (n int) {
	defer func() { n *= 2 }() // chạy SAU khi `return 5` gán n = 5
	return 5
}

// writeAll: idiom bắt lỗi Close khi GHI file. Với file ghi, Close có thể trả lỗi
// (dữ liệu chưa flush xuống đĩa) — bỏ qua là mất dữ liệu âm thầm.
func writeAll(path string, data []byte) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		// errors.Join gộp lỗi Close vào lỗi hiện có (nil được bỏ qua).
		err = errors.Join(err, f.Close())
	}()
	_, err = f.Write(data)
	return err
}

// processFiles: GOTCHA defer trong vòng lặp — defer chỉ chạy khi HÀM kết thúc,
// không phải khi mỗi vòng lặp kết thúc. Mở 10.000 file => 10.000 file mở cùng lúc!
// Cách sửa: tách thân vòng lặp ra hàm riêng (hoặc closure) để defer chạy mỗi vòng.
func processFiles(paths []string) error {
	for _, p := range paths {
		if err := processOne(p); err != nil {
			return err
		}
	}
	return nil
}

func processOne(p string) error {
	f, err := os.Open(p)
	if err != nil {
		return err
	}
	defer f.Close() // đóng ngay khi processOne kết thúc. Với file chỉ ĐỌC, bỏ qua lỗi Close là chấp nhận được.
	fmt.Println("processing", filepath.Base(p))
	return nil
}

// safeIncrement: defer Unlock là idiom chuẩn — mở khoá kể cả khi panic hoặc return sớm.
var (
	mu    sync.Mutex
	total int
)

func safeIncrement(n int) {
	mu.Lock()
	defer mu.Unlock()
	if n < 0 {
		return // vẫn Unlock nhờ defer
	}
	total += n
}

func trace(name string) func() {
	fmt.Println("enter", name)
	return func() { fmt.Println("exit", name) }
}

func traced() {
	// defer trace("traced")() — trace("traced") chạy NGAY, hàm nó trả về chạy khi kết thúc.
	defer trace("traced")()
	fmt.Println("doing work")
}

func main() {
	dir, err := os.MkdirTemp("", "defer-demo")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir) // dọn thư mục tạm khi main kết thúc

	/* ======================= 1. Defer cơ bản ======================= */
	fmt.Println("==== 1. Defer cơ bản ====")
	demoFile(dir)
	// Output:
	// creating
	// writing
	// closing

	/* ======================= 2. Thứ tự LIFO ======================= */
	fmt.Println("==== 2. Thứ tự LIFO ====")
	func() {
		for i := range 3 {
			defer fmt.Print(i, " ") // vào sau ra trước (stack)
		}
	}()
	fmt.Println() // Output: 2 1 0

	/* ======================= 3. Đối số được đánh giá ngay ======================= */
	fmt.Println("==== 3. Đối số được đánh giá ngay ====")
	func() {
		x := 1
		defer fmt.Println("defer với đối số:", x)               // x = 1 được "chụp" ngay
		defer func() { fmt.Println("defer với closure:", x) }() // closure đọc x lúc chạy
		x = 2
	}()
	// Output:
	// defer với closure: 2
	// defer với đối số: 1
	traced()
	// Output:
	// enter traced
	// doing work
	// exit traced

	/* ======================= 4. Defer trong vòng lặp ======================= */
	fmt.Println("==== 4. Defer trong vòng lặp ====")
	var paths []string
	for i := range 3 {
		p := filepath.Join(dir, fmt.Sprintf("f%d.txt", i))
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			panic(err)
		}
		paths = append(paths, p)
	}
	fmt.Println(processFiles(paths))
	// Output:
	// processing f0.txt
	// processing f1.txt
	// processing f2.txt
	// <nil>

	/* ======================= 5. Sửa named return trong defer ======================= */
	fmt.Println("==== 5. Sửa named return trong defer ====")
	fmt.Println(counter())                                                   // Output: 10
	fmt.Println(writeAll(filepath.Join(dir, "out.txt"), []byte("hello")))    // Output: <nil>
	fmt.Println(writeAll(filepath.Join(dir, "no-dir", "x.txt"), nil) != nil) // Output: true

	// GOTCHA: defer chỉ sửa được kết quả nếu kết quả CÓ TÊN. Với `func g() int`, defer
	// thay đổi biến cục bộ không ảnh hưởng giá trị đã return.

	/* ======================= 6. Defer + mutex ======================= */
	fmt.Println("==== 6. Defer + mutex ====")
	safeIncrement(5)
	safeIncrement(-1)
	safeIncrement(3)
	fmt.Println(total) // Output: 8

	// GOTCHA: os.Exit KHÔNG chạy các defer! log.Fatal cũng gọi os.Exit.
	// Vì vậy với `defer os.RemoveAll(dir)` ở đầu main, đừng gọi os.Exit trong main.
	// GOTCHA: defer f.Close() phải đặt SAU khi kiểm tra err của Open; nếu f == nil
	// thì Close sẽ trả lỗi/panic tuỳ kiểu.
	// TIP: chi phí defer gần như bằng 0 từ Go 1.14 (open-coded defers) — đừng ngại dùng.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Viết hàm timeIt(name string) func() dùng time.Since để đo thời gian chạy: defer timeIt("x")().
//   2. Đặt defer trực tiếp trong vòng for ở processFiles (không tách hàm) và in thời điểm đóng file.
//   3. Đổi counter thành `func counter() int` (không tên) và quan sát kết quả.
