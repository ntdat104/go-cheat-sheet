// Bài 11.03 — Writing Files (ghi file)
// Nguồn: https://gobyexample.com/writing-files (mở rộng thêm)
// Chạy:  go run ./lessons/11_files_io/03_writing_files
//
// Mục tiêu:
//   - Ghi nhanh cả nội dung bằng os.WriteFile; ghi chi tiết bằng os.Create + Write/WriteString.
//   - Dùng os.OpenFile với cờ (O_APPEND, O_CREATE, O_EXCL, O_TRUNC) và quyền (permission).
//   - Hiểu bufio.Writer + Flush, f.Sync (fsync) và vì sao PHẢI kiểm tra lỗi Close khi ghi.
//   - Biết pattern ghi file "nguyên tử" (atomic write): ghi file tạm rồi os.Rename.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func main() {
	// Bản gốc ghi vào /tmp/dat1, /tmp/dat2. Ta dùng thư mục tạm riêng.
	dir, err := os.MkdirTemp("", "writing-files-*")
	check(err)
	defer os.RemoveAll(dir)

	/* ======================= 1. os.WriteFile — ghi một phát ======================= */
	fmt.Println("==== 1. os.WriteFile ====")
	d1 := []byte("hello\ngo\n")
	p1 := filepath.Join(dir, "dat1")
	err = os.WriteFile(p1, d1, 0o644) // tạo mới hoặc GHI ĐÈ (truncate) file cũ
	check(err)
	got, _ := os.ReadFile(p1)
	fmt.Printf("%q\n", got) // Output: "hello\ngo\n"

	// Quyền 0o644 = rw-r--r-- (chủ: đọc+ghi; nhóm & người khác: chỉ đọc).
	// GOTCHA: quyền thực tế = perm &^ umask của tiến trình (thường umask 022),
	// nên ghi 0o666 vẫn ra 0o644. Và perm CHỈ áp dụng khi file được TẠO MỚI.
	info, _ := os.Stat(p1)
	fmt.Println(info.Mode().Perm()) // Output (ví dụ, umask 022): -rw-r--r--

	/* ======================= 2. os.Create + Write / WriteString ======================= */
	fmt.Println("==== 2. os.Create + Write ====")
	p2 := filepath.Join(dir, "dat2")
	f, err := os.Create(p2) // = OpenFile(name, O_RDWR|O_CREATE|O_TRUNC, 0o666)
	check(err)
	// Thành ngữ: defer Close ngay sau khi mở. (Mục 5 chỉ cách bắt lỗi Close đúng hơn.)
	defer f.Close()

	d2 := []byte{115, 111, 109, 101, 10} // "some\n"
	n2, err := f.Write(d2)
	check(err)
	fmt.Printf("wrote %d bytes\n", n2) // Output: wrote 5 bytes

	n3, err := f.WriteString("writes\n")
	check(err)
	fmt.Printf("wrote %d bytes\n", n3) // Output: wrote 7 bytes

	// Sync = fsync: ép dữ liệu từ page cache của OS xuống đĩa thật.
	// Không Sync, dữ liệu vẫn được đọc lại bình thường, nhưng có thể mất nếu MẤT ĐIỆN.
	check(f.Sync())

	/* ======================= 3. bufio.Writer + Flush ======================= */
	fmt.Println("==== 3. bufio.Writer ====")
	w := bufio.NewWriter(f) // buffer mặc định 4096 byte => ít syscall hơn
	n4, err := w.WriteString("buffered\n")
	check(err)
	fmt.Printf("wrote %d bytes\n", n4)          // Output: wrote 9 bytes
	fmt.Println("đang ở buffer:", w.Buffered()) // Output: đang ở buffer: 9
	// Flush đẩy buffer xuống writer bên dưới (file).
	// GOTCHA: quên Flush là lỗi kinh điển — file thiếu phần cuối mà không báo lỗi gì.
	check(w.Flush())

	got, _ = os.ReadFile(p2)
	fmt.Printf("%q\n", got) // Output: "some\nwrites\nbuffered\n"

	/* ======================= 4. os.OpenFile với cờ ======================= */
	fmt.Println("==== 4. os.OpenFile ====")
	// Ghi nối thêm (append) — kiểu file log:
	logPath := filepath.Join(dir, "app.log")
	for i := 1; i <= 2; i++ {
		lf, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		check(err)
		fmt.Fprintf(lf, "lần chạy %d\n", i)
		check(lf.Close())
	}
	got, _ = os.ReadFile(logPath)
	fmt.Printf("%q\n", got) // Output: "lần chạy 1\nlần chạy 2\n"

	// O_EXCL + O_CREATE: chỉ tạo nếu CHƯA tồn tại (an toàn, không race) — dùng cho lock file.
	_, err = os.OpenFile(logPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	fmt.Println(errors.Is(err, fs.ErrExist)) // Output: true

	// Bảng cờ hay dùng:
	//   O_RDONLY / O_WRONLY / O_RDWR  — chọn đúng 1
	//   O_CREATE  — tạo nếu chưa có     O_TRUNC — xoá nội dung cũ
	//   O_APPEND  — luôn ghi cuối file  O_EXCL  — lỗi nếu đã tồn tại (đi với O_CREATE)
	// GOTCHA: quên O_TRUNC khi ghi đè file dài hơn => phần đuôi cũ còn sót lại.

	/* ======================= 5. Bắt lỗi Close khi ghi ======================= */
	fmt.Println("==== 5. Kiểm tra lỗi Close ====")
	// Với file GHI, nhiều filesystem (NFS, đĩa đầy...) chỉ báo lỗi lúc Close.
	// `defer f.Close()` trần sẽ NUỐT lỗi đó => mất dữ liệu âm thầm.
	err = writeLines(filepath.Join(dir, "lines.txt"), []string{"a", "b", "c"})
	fmt.Println("writeLines:", err) // Output: writeLines: <nil>
	err = writeLines(filepath.Join(dir, "khong", "co", "thu-muc.txt"), nil)
	fmt.Println(errors.Is(err, fs.ErrNotExist)) // Output: true

	/* ======================= 6. Ghi nguyên tử: temp + rename ======================= */
	fmt.Println("==== 6. Atomic write ====")
	cfg := filepath.Join(dir, "config.json")
	check(atomicWriteFile(cfg, []byte(`{"v":1}`), 0o600))
	check(atomicWriteFile(cfg, []byte(`{"v":2}`), 0o600))
	got, _ = os.ReadFile(cfg)
	fmt.Println(string(got)) // Output: {"v":2}
	// Người đọc file chỉ thấy bản cũ HOẶC bản mới, không bao giờ thấy file ghi dở.

	/* ======================= 7. Quyền file: Chmod ======================= */
	fmt.Println("==== 7. Chmod ====")
	check(os.Chmod(cfg, 0o400)) // chỉ chủ được đọc
	info, _ = os.Stat(cfg)
	fmt.Println(info.Mode().Perm()) // Output: -r--------
	// TIP: file chứa secret (token, key) nên tạo với 0o600.
}

// writeLines ghi từng dòng và trả về lỗi Close nếu có — pattern "named return + defer".
func writeLines(path string, lines []string) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		// Chỉ ghi đè err nếu trước đó chưa có lỗi (lỗi đầu tiên quan trọng hơn).
		if cerr := f.Close(); cerr != nil && err == nil {
			err = cerr
		}
		// Go 1.20+: có thể gộp cả hai bằng err = errors.Join(err, cerr).
	}()
	w := bufio.NewWriter(f)
	for _, l := range lines {
		if _, err := fmt.Fprintln(w, l); err != nil {
			return err
		}
	}
	return w.Flush() // đừng quên!
}

// atomicWriteFile ghi data vào file tạm cùng thư mục, Sync, Close rồi Rename đè lên đích.
// os.Rename trong cùng filesystem là nguyên tử trên POSIX.
func atomicWriteFile(path string, data []byte, perm os.FileMode) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*") // CÙNG thư mục => cùng filesystem
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			os.Remove(tmp.Name()) // lỗi giữa chừng thì dọn file tạm
		}
	}()
	if _, err = tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	if err = os.Chmod(tmp.Name(), perm); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Bỏ dòng w.Flush() ở mục 3 rồi chạy lại: file dat2 còn chữ "buffered" không?
//   2. Viết hàm appendLog(path, msg) thêm timestamp vào đầu mỗi dòng.
//   3. Ghi file bằng 0o777 rồi in Mode().Perm() — giải thích kết quả theo umask.
