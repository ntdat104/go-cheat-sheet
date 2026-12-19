// Bài 11.09 — io/fs: trừu tượng hoá hệ thống file
// Nguồn: bổ sung (io/fs từ Go 1.16, testing/fstest)
// Chạy:  go run ./lessons/11_files_io/09_fs_abstraction
//
// Mục tiêu:
//   - Hiểu fs.FS — interface "hệ thống file chỉ đọc" chỉ có 1 method Open.
//   - Viết code nhận fs.FS để chạy được với: đĩa thật (os.DirFS), embed.FS, zip,
//     và fstest.MapFS (trong bộ nhớ) — test KHÔNG cần đụng đĩa.
//   - Dùng các helper fs.ReadFile, fs.ReadDir, fs.Stat, fs.Glob, fs.Sub, fs.WalkDir.
//   - Kiểm tra một FS tự viết bằng fstest.TestFS.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"sort"
	"strings"
	"testing/fstest"
	"time"
)

// Interface gốc cực nhỏ:
//
//	type FS interface { Open(name string) (fs.File, error) }
//
// Các interface "nâng cấp" tuỳ chọn: ReadFileFS, ReadDirFS, StatFS, GlobFS, SubFS,
// ReadLinkFS (Go 1.25). Helper như fs.ReadFile sẽ dùng đường tắt nếu FS có hỗ trợ,
// ngược lại tự xoay xở bằng Open + Read.
//
// Luật đường dẫn trong fs.FS (fs.ValidPath):
//   - luôn dùng "/" (kể cả Windows), không bắt đầu bằng "/", không có "." hay ".."
//     ở giữa, không kết thúc bằng "/". Gốc của FS là ".".

/* ---------- Logic nghiệp vụ: chỉ phụ thuộc fs.FS ---------- */

// countTODOs đếm số dòng chứa "TODO" trong mọi file khớp pattern (vd "*.go").
// Vì nhận fs.FS, nó chạy với đĩa, embed, zip, hay MapFS trong test.
func countTODOs(fsys fs.FS, pattern string) (map[string]int, error) {
	result := map[string]int{}
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		// path.Match (không phải filepath.Match) vì đường dẫn fs.FS luôn dùng "/".
		if ok, _ := path.Match(pattern, path.Base(p)); !ok {
			return nil
		}
		f, err := fsys.Open(p)
		if err != nil {
			return err
		}
		defer f.Close()
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			if strings.Contains(sc.Text(), "TODO") {
				result[p]++
			}
		}
		return sc.Err()
	})
	return result, err
}

func printSorted(m map[string]int) {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("  %s: %d\n", k, m[k])
	}
}

/* ---------- Một FS tự viết: readmeOnlyFS bọc FS khác ---------- */

// readmeOnlyFS chỉ cho thấy các file README* ở thư mục gốc.
// Minh hoạ: viết FS rất dễ vì chỉ cần Open. (Thực tế: lọc, mã hoá, overlay, cache...)
type readmeOnlyFS struct{ inner fstest.MapFS }

func (r readmeOnlyFS) Open(name string) (fs.File, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
	}
	if name != "." && !strings.HasPrefix(name, "README") {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	if name == "." {
		// Trả về một MapFS con chỉ chứa README* để ReadDir của "." nhất quán với Open.
		only := fstest.MapFS{}
		for k, v := range r.inner {
			if strings.HasPrefix(k, "README") {
				only[k] = v
			}
		}
		return only.Open(".")
	}
	return r.inner.Open(name)
}

func main() {
	/* ======================= 1. fstest.MapFS — FS trong bộ nhớ ======================= */
	fmt.Println("==== 1. fstest.MapFS ====")
	// MapFS là map[đường dẫn]*MapFile. Thư mục cha được tự suy ra.
	mem := fstest.MapFS{
		"main.go":          {Data: []byte("package main\n// TODO: refactor\n")},
		"util/strings.go":  {Data: []byte("// TODO a\n// TODO b\nfunc x() {}\n")},
		"util/README.md":   {Data: []byte("TODO trong markdown không tính\n")},
		"docs/guide.txt":   {Data: []byte("hướng dẫn\n"), Mode: 0o644, ModTime: time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC)},
		"empty/.gitkeep":   {Data: nil},
		"vendor/lib/x.go":  {Data: []byte("// TODO vendor\n")},
		"README.md":        {Data: []byte("# Dự án\n")},
		"README.vi.md":     {Data: []byte("# Dự án (tiếng Việt)\n")},
		"scripts/build.sh": {Data: []byte("#!/bin/sh\n"), Mode: 0o755},
	}
	counts, err := countTODOs(mem, "*.go")
	if err != nil {
		panic(err)
	}
	printSorted(counts)
	// Output:
	//   main.go: 1
	//   util/strings.go: 2
	//   vendor/lib/x.go: 1
	// TIP: Đây chính là cách viết unit test cho code đọc file: dựng MapFS trong test,
	// không cần t.TempDir, không I/O đĩa, chạy cực nhanh và song song an toàn.

	/* ======================= 2. Helper của io/fs ======================= */
	fmt.Println("==== 2. Helper io/fs ====")
	data, _ := fs.ReadFile(mem, "docs/guide.txt")
	fmt.Print(string(data)) // Output: hướng dẫn

	info, _ := fs.Stat(mem, "docs/guide.txt")
	fmt.Println(info.Size(), info.Mode(), info.ModTime().Format(time.DateOnly)) // Output: 15 -rw-r--r-- 2025-01-02

	ents, _ := fs.ReadDir(mem, "util") // thư mục "util" được suy ra tự động
	for _, e := range ents {
		fmt.Println(" ", e.Name())
	}
	// Output:
	//   README.md
	//   strings.go

	matches, _ := fs.Glob(mem, "*/*.go")
	fmt.Println(matches) // Output: [util/strings.go]

	sub, _ := fs.Sub(mem, "util") // FS con có gốc là "util"
	b, _ := fs.ReadFile(sub, "strings.go")
	fmt.Println(strings.Count(string(b), "TODO")) // Output: 2

	// Lỗi theo chuẩn: luôn so bằng errors.Is với fs.ErrNotExist / fs.ErrInvalid.
	_, err = fs.ReadFile(mem, "khong-co.txt")
	fmt.Println(errors.Is(err, fs.ErrNotExist))       // Output: true
	_, err = fs.ReadFile(mem, "/main.go")             // đường dẫn tuyệt đối KHÔNG hợp lệ trong fs.FS
	fmt.Println(fs.ValidPath("/main.go"), err != nil) // Output: false true

	/* ======================= 3. Cùng code, chạy trên đĩa thật với os.DirFS ======================= */
	fmt.Println("==== 3. os.DirFS ====")
	dir, err := os.MkdirTemp("", "fsabs-*")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	// os.CopyFS (Go 1.23+) chép MapFS xuống đĩa — tiện để tạo fixture.
	if err := os.CopyFS(dir, mem); err != nil {
		panic(err)
	}
	counts, _ = countTODOs(os.DirFS(dir), "*.go")
	printSorted(counts) // cùng kết quả như mục 1
	// Output:
	//   main.go: 1
	//   util/strings.go: 2
	//   vendor/lib/x.go: 1
	// GOTCHA: filepath.* chỉ dùng cho đĩa thật; bên trong fs.FS luôn dùng package path.

	/* ======================= 4. FS tự viết + fstest.TestFS ======================= */
	fmt.Println("==== 4. FS tự viết ====")
	rfs := readmeOnlyFS{inner: mem}
	names, _ := fs.Glob(rfs, "*")
	fmt.Println(names) // Output: [README.md README.vi.md]
	_, err = rfs.Open("main.go")
	fmt.Println(errors.Is(err, fs.ErrNotExist)) // Output: true

	// fstest.TestFS kiểm tra FS tuân thủ đủ hợp đồng (Open, ReadDir, Stat, Seek...),
	// và các file liệt kê phải tồn tại. Dùng trong test của FS tự viết.
	fmt.Println("TestFS:", fstest.TestFS(rfs, "README.md", "README.vi.md")) // Output: TestFS: <nil>

	/* ======================= 5. Ghi chú ======================= */
	fmt.Println("==== 5. Ghi chú ====")
	// GOTCHA: fs.FS là CHỈ ĐỌC. Stdlib không có interface ghi file chung; muốn trừu tượng
	//         hoá việc ghi, tự định nghĩa interface nhỏ (vd interface{ WriteFile(...) error }).
	// GOTCHA: os.DirFS không chặn symlink trỏ ra ngoài; cần cách ly thật thì dùng os.Root
	//         (Go 1.24+, có method FS()).
	// TIP: Thư viện nhận fs.FS thay vì string dir => người dùng tự chọn nguồn
	//      (html/template.ParseFS, http.FileServerFS, ...).
	fmt.Println("done") // Output: done
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Sửa countTODOs để bỏ qua thư mục "vendor" bằng fs.SkipDir.
//   2. Viết hàm totalSize(fsys fs.FS) int64 rồi test với MapFS.
//   3. Viết overlayFS{top, bottom fs.FS}: Open thử top trước, không có thì lấy bottom.
