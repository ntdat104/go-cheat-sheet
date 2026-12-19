// Bài 11.02 — Reading Files (đọc file)
// Nguồn: https://gobyexample.com/reading-files (mở rộng thêm)
// Chạy:  go run ./lessons/11_files_io/02_reading_files
//
// Mục tiêu:
//   - Đọc cả file vào bộ nhớ bằng os.ReadFile; biết khi nào KHÔNG nên làm vậy.
//   - Mở file bằng os.Open, đọc từng phần với Read, Seek, ReadAt, io.ReadAtLeast/ReadFull.
//   - Dùng bufio.Reader (Peek) và bufio.Scanner để đọc từng dòng file lớn.
//   - Xử lý lỗi file đúng cách: fs.ErrNotExist, defer Close, os.Stat.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// check gom việc kiểm tra lỗi cho gọn — giống bản gốc gobyexample.
// TIP: chỉ dùng panic kiểu này trong ví dụ/script; code thật nên return error.
func check(e error) {
	if e != nil {
		panic(e)
	}
}

func main() {
	// Bản gốc đọc /tmp/dat được tạo sẵn bằng shell. Ở đây ta tự tạo file trong
	// thư mục tạm riêng để chương trình chạy được ở mọi máy và không để lại rác.
	dir, err := os.MkdirTemp("", "reading-files-*")
	check(err)
	defer os.RemoveAll(dir) // dọn dẹp toàn bộ khi main kết thúc

	path := filepath.Join(dir, "dat")
	check(os.WriteFile(path, []byte("hello\ngo\n"), 0o644))

	/* ======================= 1. Đọc toàn bộ file: os.ReadFile ======================= */
	fmt.Println("==== 1. os.ReadFile ====")
	dat, err := os.ReadFile(path)
	check(err)
	fmt.Print(string(dat))
	// Output:
	// hello
	// go
	// GOTCHA: ReadFile nạp TOÀN BỘ file vào RAM. File log 5GB => tốn 5GB.
	// Với file lớn, hãy stream bằng bufio.Scanner / io.Copy (mục 5).

	/* ======================= 2. os.Open + Read từng phần ======================= */
	fmt.Println("==== 2. Open + Read ====")
	f, err := os.Open(path) // chỉ đọc (O_RDONLY)
	check(err)
	// TIP: defer Close ngay sau khi Open thành công. Với file chỉ đọc, lỗi Close
	// hầu như vô hại nên bỏ qua được (khác với file ghi — xem bài 03).
	defer f.Close()

	b1 := make([]byte, 5)
	n1, err := f.Read(b1) // đọc TỐI ĐA 5 byte
	check(err)
	fmt.Printf("%d bytes: %s\n", n1, string(b1[:n1])) // Output: 5 bytes: hello

	/* ======================= 3. Seek — di chuyển con trỏ đọc ======================= */
	fmt.Println("==== 3. Seek ====")
	o2, err := f.Seek(6, io.SeekStart) // tính từ đầu file
	check(err)
	b2 := make([]byte, 2)
	n2, err := f.Read(b2)
	check(err)
	fmt.Printf("%d bytes @ %d: ", n2, o2)
	fmt.Printf("%v\n", string(b2[:n2])) // Output: 2 bytes @ 6: go

	// Seek tương đối vị trí hiện tại, và tương đối cuối file.
	pos, err := f.Seek(-1, io.SeekCurrent)
	check(err)
	fmt.Println("vị trí sau SeekCurrent(-1):", pos) // Output: vị trí sau SeekCurrent(-1): 7
	pos, err = f.Seek(-4, io.SeekEnd)
	check(err)
	fmt.Println("vị trí sau SeekEnd(-4):", pos) // Output: vị trí sau SeekEnd(-4): 5

	/* ======================= 4. io.ReadAtLeast / io.ReadFull / ReadAt ======================= */
	fmt.Println("==== 4. ReadAtLeast / ReadFull / ReadAt ====")
	// GOTCHA: f.Read(buf) KHÔNG đảm bảo đọc đủ len(buf) byte (nhất là với mạng, pipe).
	// io.ReadAtLeast / io.ReadFull lặp lại Read tới khi đủ.
	o3, err := f.Seek(6, io.SeekStart)
	check(err)
	b3 := make([]byte, 2)
	n3, err := io.ReadAtLeast(f, b3, 2)
	check(err)
	fmt.Printf("%d bytes @ %d: %s\n", n3, o3, string(b3)) // Output: 2 bytes @ 6: go

	// io.ReadFull = ReadAtLeast(r, buf, len(buf)). Thiếu dữ liệu => io.ErrUnexpectedEOF.
	big := make([]byte, 100)
	_, _ = f.Seek(0, io.SeekStart)
	n, err := io.ReadFull(f, big)
	fmt.Println(n, errors.Is(err, io.ErrUnexpectedEOF)) // Output: 9 true

	// ReadAt đọc tại offset cố định, KHÔNG đổi con trỏ Seek, an toàn khi gọi đồng thời
	// từ nhiều goroutine (dùng pread). Hữu ích khi đọc file định dạng nhị phân, zip...
	b5 := make([]byte, 2)
	_, err = f.ReadAt(b5, 6)
	check(err)
	fmt.Println("ReadAt(6):", string(b5)) // Output: ReadAt(6): go

	/* ======================= 5. bufio.Reader + Peek, Scanner theo dòng ======================= */
	fmt.Println("==== 5. bufio ====")
	// Không có hàm "rewind" riêng — Seek(0, io.SeekStart) là cách quay về đầu.
	_, err = f.Seek(0, io.SeekStart)
	check(err)
	r4 := bufio.NewReader(f)
	b4, err := r4.Peek(5) // xem trước 5 byte mà KHÔNG tiêu thụ
	check(err)
	fmt.Printf("5 bytes: %s\n", string(b4)) // Output: 5 bytes: hello

	// Cách đọc file lớn theo dòng phổ biến nhất: bufio.Scanner (bộ nhớ O(1 dòng)).
	_, _ = f.Seek(0, io.SeekStart)
	sc := bufio.NewScanner(f)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		fmt.Printf("dòng %d: %s\n", lineNo, sc.Text())
	}
	check(sc.Err()) // GOTCHA: đừng quên kiểm tra Err sau vòng lặp
	// Output:
	// dòng 1: hello
	// dòng 2: go
	// GOTCHA: sau khi bọc f bằng bufio.Reader/Scanner, đừng Seek/Read trực tiếp trên f
	// rồi tiếp tục dùng bufio cũ — buffer bên trong đã "đọc trước", dữ liệu sẽ lệch.

	/* ======================= 6. os.Stat & lỗi thường gặp ======================= */
	fmt.Println("==== 6. Stat & lỗi ====")
	info, err := f.Stat()
	check(err)
	fmt.Println(info.Name(), info.Size(), info.IsDir(), info.Mode().IsRegular())
	// Output: dat 9 false true

	_, err = os.Open(filepath.Join(dir, "khong-ton-tai.txt"))
	fmt.Println(errors.Is(err, fs.ErrNotExist)) // Output: true
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		fmt.Println("op:", pathErr.Op, "| err:", pathErr.Err) // Output: op: open | err: no such file or directory
	}
	// TIP: dùng errors.Is(err, fs.ErrNotExist) thay vì os.IsNotExist(err) — bản cũ
	// không nhận ra lỗi đã bị wrap bằng %w.

	// Kiểm tra file tồn tại (idiom):
	if _, err := os.Stat(path); err == nil {
		fmt.Println("tồn tại") // Output: tồn tại
	} else if errors.Is(err, fs.ErrNotExist) {
		fmt.Println("không tồn tại")
	}
	// GOTCHA: "kiểm tra rồi mới mở" bị race (TOCTOU). Thường tốt hơn là cứ Open
	// và xử lý lỗi trả về.

	/* ======================= 7. Đọc theo chunk cố định ======================= */
	fmt.Println("==== 7. Đọc theo chunk ====")
	_, _ = f.Seek(0, io.SeekStart)
	chunk := make([]byte, 4)
	for {
		n, err := f.Read(chunk)
		if n > 0 { // xử lý dữ liệu TRƯỚC khi xét err
			fmt.Printf("%q ", chunk[:n])
		}
		if errors.Is(err, io.EOF) {
			break
		}
		check(err)
	}
	fmt.Println()
	// Output: "hell" "o\ngo" "\n"

	// Close tường minh như bản gốc. Lệnh defer f.Close() ở trên vẫn chạy khi main
	// kết thúc và trả lỗi "file already closed" (bị bỏ qua) — Close 2 lần không panic.
	fmt.Println(f.Close() == nil) // Output: true
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Viết hàm tail(path, n) in n dòng cuối file bằng cách Seek từ cuối (SeekEnd).
//   2. Đếm số dòng của một file 100MB bằng Scanner và bằng ReadFile — so sánh RAM.
//   3. Đọc một file nhị phân (ví dụ PNG) và in 8 byte magic number bằng io.ReadFull.
