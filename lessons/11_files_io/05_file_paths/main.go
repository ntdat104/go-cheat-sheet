// Bài 11.05 — File Paths (đường dẫn file)
// Nguồn: https://gobyexample.com/file-paths (mở rộng thêm)
// Chạy:  go run ./lessons/11_files_io/05_file_paths
//
// Mục tiêu:
//   - Dựng & phân tách đường dẫn một cách portable (Linux "/" vs Windows "\")
//     bằng path/filepath: Join, Dir, Base, Split, Ext, Rel, Abs, Clean.
//   - Phân biệt package `path` (luôn dùng "/", cho URL, embed.FS, io/fs)
//     với `path/filepath` (theo hệ điều hành, cho file trên đĩa).
//   - Phòng chống path traversal ("../../etc/passwd") với filepath.IsLocal và os.Root.
package main

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
)

func main() {
	/* ======================= 1. Join — dựng đường dẫn ======================= */
	fmt.Println("==== 1. Join ====")
	// Join nhận số lượng tham số bất kỳ và nối bằng separator của OS.
	p := filepath.Join("dir1", "dir2", "filename")
	fmt.Println("p:", p) // Output: p: dir1/dir2/filename   (trên Windows: dir1\dir2\filename)

	// Luôn dùng Join thay vì tự cộng chuỗi "/" — Join còn chuẩn hoá (Clean) đường dẫn:
	// bỏ separator thừa và các đoạn "..".
	fmt.Println(filepath.Join("dir1//", "filename"))       // Output: dir1/filename
	fmt.Println(filepath.Join("dir1/../dir1", "filename")) // Output: dir1/filename
	fmt.Println(filepath.Join("a", "", "b"))               // Output: a/b   (bỏ phần rỗng)

	// GOTCHA: Join KHÔNG chống path traversal: phần tử chứa ".." vẫn thoát ra ngoài.
	fmt.Println(filepath.Join("/srv/uploads", "../../etc/passwd")) // Output: /etc/passwd

	/* ======================= 2. Dir, Base, Split ======================= */
	fmt.Println("==== 2. Dir / Base / Split ====")
	fmt.Println("Dir(p):", filepath.Dir(p))   // Output: Dir(p): dir1/dir2
	fmt.Println("Base(p):", filepath.Base(p)) // Output: Base(p): filename
	dir, file := filepath.Split(p)            // Split giữ dấu "/" cuối của dir
	fmt.Printf("Split: %q %q\n", dir, file)   // Output: Split: "dir1/dir2/" "filename"

	// Các trường hợp biên đáng nhớ:
	fmt.Println(filepath.Base(""), filepath.Base("/"), filepath.Base("a/b/")) // Output: . / b
	fmt.Println(filepath.Dir("file.txt"))                                     // Output: .

	/* ======================= 3. IsAbs, Abs, Clean ======================= */
	fmt.Println("==== 3. IsAbs / Abs / Clean ====")
	fmt.Println(filepath.IsAbs("dir/file"))  // Output: false
	fmt.Println(filepath.IsAbs("/dir/file")) // Output: true

	abs, err := filepath.Abs("dir/file") // ghép với thư mục làm việc hiện tại (cwd)
	if err == nil {
		fmt.Println("Abs:", abs) // Output (ví dụ): Abs: /home/me/project/dir/file
	}
	fmt.Println(filepath.Clean("a/./b/../c//d/")) // Output: a/c/d

	/* ======================= 4. Ext — phần mở rộng ======================= */
	fmt.Println("==== 4. Ext ====")
	filename := "config.json"
	ext := filepath.Ext(filename)
	fmt.Println(ext) // Output: .json
	// Bỏ đuôi mở rộng: strings.TrimSuffix.
	fmt.Println(strings.TrimSuffix(filename, ext)) // Output: config

	// GOTCHA: Ext chỉ lấy đoạn sau dấu chấm CUỐI CÙNG.
	fmt.Printf("%q %q %q\n", filepath.Ext("archive.tar.gz"), filepath.Ext(".bashrc"), filepath.Ext("Makefile"))
	// Output: ".gz" ".bashrc" ""

	/* ======================= 5. Rel — đường dẫn tương đối ======================= */
	fmt.Println("==== 5. Rel ====")
	rel, err := filepath.Rel("a/b", "a/b/t/file")
	if err != nil {
		panic(err)
	}
	fmt.Println(rel) // Output: t/file

	rel, err = filepath.Rel("a/b", "a/c/t/file")
	if err != nil {
		panic(err)
	}
	fmt.Println(rel) // Output: ../c/t/file

	// Rel lỗi khi không thể tính (một bên tuyệt đối, một bên tương đối).
	_, err = filepath.Rel("/a", "b")
	fmt.Println(err != nil) // Output: true

	/* ======================= 6. Match & Glob pattern ======================= */
	fmt.Println("==== 6. Match ====")
	ok, _ := filepath.Match("*.go", "main.go")
	fmt.Println(ok)                               // Output: true
	ok, _ = filepath.Match("*.go", "cmd/main.go") // "*" KHÔNG khớp qua "/"
	fmt.Println(ok)                               // Output: false
	// Glob trên đĩa: xem bài 06. Không có "**" đệ quy — dùng WalkDir.

	/* ======================= 7. path vs path/filepath ======================= */
	fmt.Println("==== 7. path vs filepath ====")
	// `path`: luôn dùng "/" — cho URL, đường dẫn trong embed.FS / io/fs / zip.
	// `path/filepath`: dùng separator của OS — cho file thật trên đĩa.
	fmt.Println(path.Join("static", "css", "app.css"))                      // Output: static/css/app.css
	fmt.Println(filepath.ToSlash(filepath.Join("a", "b")))                  // Output: a/b
	fmt.Println(string(filepath.Separator), string(filepath.ListSeparator)) // Output: / :
	fmt.Println(filepath.SplitList("/usr/bin:/bin"))                        // Output: [/usr/bin /bin]
	// GOTCHA: dùng filepath.Join cho fs.FS trên Windows sẽ tạo "\" => fs.FS báo lỗi
	// invalid path. Với fs.FS/embed luôn dùng path.Join.

	/* ======================= 8. Chống path traversal ======================= */
	fmt.Println("==== 8. Path traversal ====")
	// Tình huống: người dùng gửi tên file, ta ghép vào thư mục uploads.
	// filepath.IsLocal (Go 1.20+) kiểm tra (thuần từ vựng) rằng đường dẫn nằm "bên trong".
	for _, name := range []string{"avatar.png", "sub/x.txt", "../secret", "/etc/passwd", ""} {
		fmt.Printf("%-12q local=%v\n", name, filepath.IsLocal(name))
	}
	// Output:
	// "avatar.png" local=true
	// "sub/x.txt"  local=true
	// "../secret"  local=false
	// "/etc/passwd" local=false
	// ""           local=false

	// os.Root (Go 1.24+): mọi thao tác bị "nhốt" trong một thư mục, kể cả khi có symlink.
	base, err := os.MkdirTemp("", "paths-*")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(base)
	root, err := os.OpenRoot(base)
	if err != nil {
		panic(err)
	}
	defer root.Close()
	_ = root.WriteFile("ok.txt", []byte("hi"), 0o644)
	_, err = root.Open("ok.txt")
	fmt.Println("open ok.txt:", err) // Output: open ok.txt: <nil>
	_, err = root.Open("../../etc/passwd")
	fmt.Println("open ../../etc/passwd bị chặn:", err != nil) // Output: open ../../etc/passwd bị chặn: true
	// TIP: phục vụ file theo input người dùng => dùng os.Root hoặc http.FileServerFS,
	// đừng tự Join rồi os.Open.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Viết hàm changeExt("report.txt", ".md") => "report.md".
//   2. In filepath.Rel từ cwd tới file của bạn (dùng os.Getwd).
//   3. Thử filepath.Match với "[a-c]?.txt" và vài tên file khác nhau.
