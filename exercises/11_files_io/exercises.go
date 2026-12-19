//go:build !solution

// Package fileio chứa bài tập chặng 11 — Files & I/O.
//
// Mọi hàm nhận io.Reader / io.Writer / fs.FS thay vì tên file để test được
// bằng strings.Reader, bytes.Buffer, fstest.MapFS và t.TempDir().
//
// Chấm bài:  go test ./exercises/11_files_io/
// Lời giải:  go test -tags solution ./exercises/11_files_io/
package fileio

import (
	"io"
	"io/fs"
)

// Bài 1 (dễ) — CountLines đếm số dòng đọc được từ r.
// Dòng cuối không có '\n' vẫn được tính. Input rỗng => 0.
//
//	CountLines(strings.NewReader("a\nb\nc"))   == 3, nil
//	CountLines(strings.NewReader("a\nb\n"))    == 2, nil
func CountLines(r io.Reader) (int, error) {
	// TODO: viết code ở đây (gợi ý: bufio.Scanner)
	return 0, nil
}

// Bài 2 (dễ) — WordFrequency đếm tần suất từ (tách theo khoảng trắng),
// không phân biệt hoa thường (chuyển về chữ thường). Input rỗng => map rỗng (không nil).
//
//	WordFrequency(strings.NewReader("Go go GOPHER")) == map[go:2 gopher:1]
func WordFrequency(r io.Reader) (map[string]int, error) {
	// TODO: viết code ở đây (gợi ý: bufio.ScanWords, strings.ToLower)
	return nil, nil
}

// Bài 3 (trung bình) — GrepLines ghi ra w các dòng của r có chứa pattern,
// mỗi dòng có dạng "<số dòng>:<nội dung>\n" (số dòng bắt đầu từ 1), giống `grep -n`.
// Trả về số dòng khớp.
//
//	input "a\nerror x\nb\nerror y" , pattern "error"
//	=> w nhận "2:error x\n4:error y\n", trả 2
func GrepLines(r io.Reader, w io.Writer, pattern string) (int, error) {
	// TODO: viết code ở đây
	return 0, nil
}

// Bài 4 (trung bình) — NewCountingWriter bọc w, đếm tổng số byte ĐÃ GHI THÀNH CÔNG.
// Trả về writer bọc và một hàm count() trả về tổng hiện tại.
//
//	cw, count := NewCountingWriter(&buf)
//	fmt.Fprint(cw, "hello")   // buf == "hello", count() == 5
func NewCountingWriter(w io.Writer) (io.Writer, func() int64) {
	// TODO: viết code ở đây (gợi ý: định nghĩa struct có method Write)
	return nil, nil
}

// Bài 5 (trung bình) — WriteFileAtomic ghi data vào path theo kiểu "nguyên tử":
// ghi vào file tạm CÙNG thư mục (os.CreateTemp), Sync, Close (kiểm tra lỗi!),
// rồi os.Rename đè lên path. Lỗi giữa chừng => xoá file tạm và trả lỗi.
// Sau khi thành công, thư mục KHÔNG còn file tạm nào sót lại.
func WriteFileAtomic(path string, data []byte) error {
	// TODO: viết code ở đây
	return nil
}

// Bài 6 (khá) — FindFiles trả về đường dẫn (dạng "/" của fs.FS) của mọi file có
// đuôi ext (vd ".go") trong fsys, đã sắp xếp tăng dần. Bỏ qua TOÀN BỘ thư mục có tên
// bắt đầu bằng "." (vd ".git") — dùng fs.SkipDir. Không có file nào => slice rỗng hoặc nil.
//
//	{"a.go", "b.txt", "x/c.go", ".git/d.go"} , ".go" => ["a.go", "x/c.go"]
func FindFiles(fsys fs.FS, ext string) ([]string, error) {
	// TODO: viết code ở đây (gợi ý: fs.WalkDir, path.Ext)
	return nil, nil
}

// Bài 7 (khá) — Tail trả về tối đa n dòng CUỐI của r (không kèm '\n'), theo thứ tự xuất hiện.
// Chỉ được giữ tối đa n dòng trong bộ nhớ (ring buffer / cắt slice) — r có thể rất lớn.
// n <= 0 => slice rỗng hoặc nil.
//
//	Tail(strings.NewReader("1\n2\n3\n4\n"), 2) == ["3", "4"]
func Tail(r io.Reader, n int) ([]string, error) {
	// TODO: viết code ở đây
	return nil, nil
}

// Bài 8 (tổng hợp) — BuildIndex xây chỉ mục đảo (inverted index) cho mọi file ".txt"
// trong fsys: map từ (chữ thường, tách theo khoảng trắng) -> danh sách file chứa từ đó,
// danh sách đã sắp xếp và KHÔNG trùng lặp. Lỗi đọc file thì trả lỗi.
//
//	{"a.txt": "Go is fun", "d/b.txt": "go GO"} =>
//	{"go": ["a.txt", "d/b.txt"], "is": ["a.txt"], "fun": ["a.txt"]}
func BuildIndex(fsys fs.FS) (map[string][]string, error) {
	// TODO: viết code ở đây (gợi ý: kết hợp bài 2 và bài 6)
	return nil, nil
}
