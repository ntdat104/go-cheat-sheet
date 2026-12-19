// Bài 11.08 — Embed Directive (//go:embed)
// Nguồn: https://gobyexample.com/embed-directive (mở rộng thêm)
// Chạy:  go run ./lessons/11_files_io/08_embed_directive
//
// Mục tiêu:
//   - Nhúng file/thư mục vào binary lúc build bằng //go:embed vào string, []byte, embed.FS.
//   - Duyệt embed.FS bằng fs.WalkDir, lấy thư mục con bằng fs.Sub.
//   - Ứng dụng thực tế: đóng gói static assets (HTML/CSS/JS), template, migration SQL
//     vào MỘT file binary duy nhất, phục vụ qua http.FileServerFS.
//   - Nắm các luật & bẫy: đường dẫn tương đối, file ẩn, không "..", read-only.
//
// Cấu trúc thư mục bài này (bắt buộc có để build):
//
//	08_embed_directive/
//	├── main.go
//	├── folder/single_file.txt, file1.hash, file2.hash   (giống bản gốc)
//	└── static/index.html, css/app.css, .hidden.txt      (demo web server)
package main

// Import "embed" để dùng embed.FS. Nếu chỉ nhúng vào string/[]byte mà không dùng
// identifier nào của package, vẫn PHẢI import trống: import _ "embed".
import (
	"embed"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
)

// Đường dẫn trong //go:embed tính TƯƠNG ĐỐI với thư mục chứa file .go này.
// Directive nhúng nội dung file vào biến ngay bên dưới — phải là biến cấp package.
//
//go:embed folder/single_file.txt
var fileString string

// Hoặc nhúng vào []byte.
//
//go:embed folder/single_file.txt
var fileByte []byte

// Nhúng nhiều file, hoặc cả thư mục, hoặc dùng wildcard vào embed.FS — một
// hệ thống file ảo chỉ đọc (read-only), implement fs.FS.
//
//go:embed folder/single_file.txt
//go:embed folder/*.hash
var folder embed.FS

// Nhúng cả thư mục static. Mặc định file bắt đầu bằng "." hoặc "_" bị BỎ QUA
// khi nhúng thư mục — trừ khi dùng tiền tố "all:".
//
//go:embed static
var staticFS embed.FS

//go:embed all:static
var staticAllFS embed.FS

func main() {
	/* ======================= 1. string & []byte ======================= */
	fmt.Println("==== 1. string & []byte ====")
	// Bản gốc dùng print() (builtin, ghi ra STDERR). Ta dùng fmt.Print để ra stdout.
	fmt.Print(fileString)       // Output: hello go
	fmt.Print(string(fileByte)) // Output: hello go
	fmt.Println(len(fileByte))  // Output: 9
	// GOTCHA: biến []byte nhúng vẫn sửa được ở runtime (nó là bản sao trong binary),
	// nhưng sửa nó là ý tưởng tồi — coi như hằng số.

	/* ======================= 2. embed.FS ======================= */
	fmt.Println("==== 2. embed.FS ====")
	// Đường dẫn trong FS giữ nguyên tiền tố "folder/" và luôn dùng "/" (kể cả Windows).
	content1, _ := folder.ReadFile("folder/file1.hash")
	fmt.Print(string(content1)) // Output: 123
	content2, _ := folder.ReadFile("folder/file2.hash")
	fmt.Print(string(content2)) // Output: 456

	_, err := folder.ReadFile("file1.hash") // thiếu tiền tố => không tìm thấy
	fmt.Println("thiếu tiền tố:", err)      // Output: thiếu tiền tố: open file1.hash: file does not exist

	entries, _ := folder.ReadDir("folder")
	for _, e := range entries {
		fmt.Println(" ", e.Name())
	}
	// Output:
	//   file1.hash
	//   file2.hash
	//   single_file.txt

	/* ======================= 3. fs.WalkDir trên embed.FS ======================= */
	fmt.Println("==== 3. fs.WalkDir ====")
	walk := func(fsys fs.FS) []string {
		var out []string
		_ = fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() {
				out = append(out, p)
			}
			return nil
		})
		return out
	}
	fmt.Println(walk(staticFS))    // Output: [static/css/app.css static/index.html]
	fmt.Println(walk(staticAllFS)) // Output: [static/.hidden.txt static/css/app.css static/index.html]
	// GOTCHA: quên "all:" => file .env, _partial.html... âm thầm không được nhúng.

	/* ======================= 4. Phục vụ static assets qua HTTP ======================= */
	fmt.Println("==== 4. Web server với embed.FS ====")
	// fs.Sub bỏ tiền tố "static/" để URL /css/app.css map tới static/css/app.css.
	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		panic(err)
	}
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(sub)) // Go 1.22+: FileServerFS nhận thẳng fs.FS
	// Bản cũ hơn: http.FileServer(http.FS(sub)).

	// Dùng httptest server local thay vì ListenAndServe để bài tự kết thúc.
	srv := httptest.NewServer(mux)
	defer srv.Close()
	for _, path := range []string{"/", "/css/app.css", "/khong-co.js"} {
		resp, err := http.Get(srv.URL + path)
		if err != nil {
			panic(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		firstLine, _, _ := strings.Cut(string(body), "\n")
		fmt.Printf("%-14s %d %q\n", path, resp.StatusCode, firstLine)
	}
	// Output:
	// /              200 "<!doctype html>"
	// /css/app.css   200 "body { font-family: sans-serif; }"
	// /khong-co.js   404 "404 page not found"

	/* ======================= 5. Luật & bẫy ======================= */
	fmt.Println("==== 5. Luật & bẫy ====")
	// - Không nhúng được đường dẫn chứa "..", đường dẫn tuyệt đối, hay file ngoài module.
	// - Pattern không khớp file nào => LỖI BIÊN DỊCH (an toàn: không lặng lẽ thiếu file).
	// - //go:embed chỉ đặt trước biến cấp package, kiểu string, []byte hoặc embed.FS.
	// - Không có dòng trống giữa directive và biến; không khoảng trắng sau "//".
	// - Nội dung cố định lúc BUILD: sửa file HTML phải build lại mới thấy.
	//   TIP: lúc dev dùng os.DirFS("static") (live reload), lúc release dùng embed.FS —
	//   cả hai đều là fs.FS nên code phục vụ giữ nguyên.
	// - embed.FS an toàn khi dùng từ nhiều goroutine.
	var _ fs.ReadDirFS = staticFS // embed.FS implement fs.FS, fs.ReadDirFS, fs.ReadFileFS
	fmt.Println("ok")             // Output: ok
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Thêm static/js/app.js rồi kiểm tra GET /js/app.js trả 200.
//   2. Nhúng một file template .tmpl và render bằng html/template.ParseFS.
//   3. Đổi //go:embed folder/*.hash thành folder/*.xyz — đọc thông báo lỗi biên dịch.
