// Bài 11.06 — Directories (thư mục)
// Nguồn: https://gobyexample.com/directories (mở rộng thêm)
// Chạy:  go run ./lessons/11_files_io/06_directories
//
// Mục tiêu:
//   - Tạo/xoá thư mục: os.Mkdir, os.MkdirAll, os.Remove, os.RemoveAll, os.Rename.
//   - Liệt kê thư mục với os.ReadDir (os.DirEntry) và đổi cwd với os.Chdir.
//   - Duyệt đệ quy bằng filepath.WalkDir, fs.WalkDir + os.DirFS, dùng fs.SkipDir.
//   - Tìm file theo pattern với filepath.Glob / fs.Glob; sao chép cây bằng os.CopyFS.
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func main() {
	// Bản gốc tạo "subdir" ngay trong thư mục hiện tại. Để không làm bẩn repo,
	// ta Chdir vào một thư mục tạm, chạy y hệt bản gốc, rồi quay về.
	base, err := os.MkdirTemp("", "directories-*")
	check(err)
	defer os.RemoveAll(base)
	origWd, err := os.Getwd()
	check(err)
	check(os.Chdir(base))
	defer os.Chdir(origWd) // defer chạy theo LIFO: Chdir về trước, rồi mới RemoveAll

	/* ======================= 1. Mkdir, MkdirAll ======================= */
	fmt.Println("==== 1. Mkdir / MkdirAll ====")
	err = os.Mkdir("subdir", 0o755) // tạo 1 cấp; lỗi nếu cha chưa có hoặc đã tồn tại
	check(err)
	// TIP: thư mục tạm/thử nghiệm nên defer RemoveAll (giống `rm -rf`).
	defer os.RemoveAll("subdir")

	createEmptyFile := func(name string) {
		check(os.WriteFile(name, []byte(""), 0o644))
	}
	createEmptyFile("subdir/file1")

	// MkdirAll = `mkdir -p`: tạo cả cây cha; KHÔNG lỗi nếu đã tồn tại.
	check(os.MkdirAll("subdir/parent/child", 0o755))
	createEmptyFile("subdir/parent/file2")
	createEmptyFile("subdir/parent/file3")
	createEmptyFile("subdir/parent/child/file4")

	err = os.Mkdir("subdir", 0o755)
	fmt.Println("Mkdir lần 2 => ErrExist:", errors.Is(err, fs.ErrExist)) // Output: Mkdir lần 2 => ErrExist: true

	/* ======================= 2. ReadDir ======================= */
	fmt.Println("==== 2. ReadDir ====")
	// ReadDir trả []os.DirEntry, ĐÃ SẮP XẾP theo tên.
	c, err := os.ReadDir("subdir/parent")
	check(err)
	fmt.Println("Listing subdir/parent")
	for _, entry := range c {
		fmt.Println(" ", entry.Name(), entry.IsDir())
	}
	// Output:
	// Listing subdir/parent
	//   child true
	//   file2 false
	//   file3 false

	// TIP: DirEntry rẻ hơn FileInfo (thường không cần stat từng file). Cần kích thước,
	// thời gian sửa... thì gọi entry.Info().
	info, err := c[1].Info()
	check(err)
	fmt.Println(info.Name(), info.Size(), info.Mode().IsRegular()) // Output: file2 0 true

	/* ======================= 3. Chdir ======================= */
	fmt.Println("==== 3. Chdir ====")
	check(os.Chdir("subdir/parent/child")) // giống `cd`
	c, err = os.ReadDir(".")
	check(err)
	fmt.Println("Listing subdir/parent/child")
	for _, entry := range c {
		fmt.Println(" ", entry.Name(), entry.IsDir())
	}
	// Output:
	// Listing subdir/parent/child
	//   file4 false
	check(os.Chdir("../../.."))
	// GOTCHA: Chdir đổi cwd của CẢ tiến trình (mọi goroutine), không an toàn khi chạy
	// song song. Code thư viện/test nên dùng đường dẫn tuyệt đối thay vì Chdir.
	// (Trong test có t.Chdir — Go 1.24+.)

	/* ======================= 4. filepath.WalkDir — duyệt đệ quy ======================= */
	fmt.Println("==== 4. filepath.WalkDir ====")
	fmt.Println("Visiting subdir")
	check(filepath.WalkDir("subdir", visit))
	// Output (thứ tự từ điển, deterministic):
	// Visiting subdir
	//   subdir true
	//   subdir/file1 false
	//   subdir/parent true
	//   subdir/parent/child true
	//   subdir/parent/child/file4 false
	//   subdir/parent/file2 false
	//   subdir/parent/file3 false
	// TIP: WalkDir (Go 1.16+) nhanh hơn Walk cũ vì không os.Lstat từng file.

	// Bỏ qua cả nhánh bằng fs.SkipDir (vd: bỏ .git, node_modules, vendor).
	fmt.Println("Bỏ qua 'child':")
	_ = filepath.WalkDir("subdir", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "child" {
			return fs.SkipDir
		}
		if !d.IsDir() {
			fmt.Println(" ", path)
		}
		return nil
	})
	// Output:
	// Bỏ qua 'child':
	//   subdir/file1
	//   subdir/parent/file2
	//   subdir/parent/file3

	/* ======================= 5. os.DirFS + fs.WalkDir ======================= */
	fmt.Println("==== 5. os.DirFS + fs.WalkDir ====")
	// os.DirFS biến một thư mục thật thành fs.FS (đường dẫn luôn dùng "/", không có "..").
	// Code viết trên fs.FS chạy được với đĩa, embed.FS, zip, fstest.MapFS (bài 09).
	fsys := os.DirFS("subdir")
	var files []string
	check(fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			files = append(files, p)
		}
		return nil
	}))
	fmt.Println(files) // Output: [file1 parent/child/file4 parent/file2 parent/file3]

	/* ======================= 6. Glob ======================= */
	fmt.Println("==== 6. Glob ====")
	matches, err := filepath.Glob("subdir/parent/file*")
	check(err)
	fmt.Println(matches) // Output: [subdir/parent/file2 subdir/parent/file3]
	// GOTCHA: Glob không hỗ trợ "**". Lỗi duy nhất là pattern sai cú pháp (ErrBadPattern);
	// không khớp gì thì trả nil, không lỗi.
	m2, _ := fs.Glob(fsys, "*/*/file?")
	fmt.Println(m2) // Output: [parent/child/file4]

	/* ======================= 7. Rename, Remove, CopyFS ======================= */
	fmt.Println("==== 7. Rename / Remove / CopyFS ====")
	check(os.Rename("subdir/file1", "subdir/renamed"))        // đổi tên hoặc di chuyển
	err = os.Remove("subdir/parent")                          // Remove chỉ xoá thư mục RỖNG
	fmt.Println("Remove thư mục không rỗng lỗi:", err != nil) // Output: Remove thư mục không rỗng lỗi: true

	// os.CopyFS (Go 1.23+): sao chép cả một fs.FS ra thư mục đích.
	check(os.CopyFS("backup", os.DirFS("subdir/parent")))
	entries, _ := os.ReadDir("backup")
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	fmt.Println(strings.Join(names, ",")) // Output: child,file2,file3
}

// visit được gọi cho mọi file/thư mục mà filepath.WalkDir tìm thấy.
// Tham số err khác nil nếu không đọc được path (vd thiếu quyền) — trả err để dừng,
// hoặc trả nil để bỏ qua và đi tiếp.
func visit(path string, d fs.DirEntry, err error) error {
	if err != nil {
		return err
	}
	fmt.Println(" ", path, d.IsDir())
	return nil
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Viết hàm dirSize(root) tính tổng kích thước mọi file bằng WalkDir + d.Info().
//   2. Liệt kê mọi file ".go" trong repo này, bỏ qua thư mục ".git".
//   3. Đổi visit để in thụt lề theo độ sâu (strings.Count(path, "/")).
