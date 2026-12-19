// Bài 11.07 — Temporary Files and Directories (file & thư mục tạm)
// Nguồn: https://gobyexample.com/temporary-files-and-directories (mở rộng thêm)
// Chạy:  go run ./lessons/11_files_io/07_temporary_files_and_directories
//
// Mục tiêu:
//   - Tạo file tạm (os.CreateTemp) và thư mục tạm (os.MkdirTemp) với tên ngẫu nhiên an toàn.
//   - Dùng pattern có "*" để điều khiển vị trí phần ngẫu nhiên (giữ đuôi .json, .txt...).
//   - Dọn dẹp đúng cách (defer, thứ tự Close trước Remove) và biết t.TempDir() trong test.
package main

import (
	"fmt"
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
	/* ======================= 1. os.CreateTemp ======================= */
	fmt.Println("==== 1. os.CreateTemp ====")
	// Tham số 1 = "" => dùng thư mục tạm mặc định của OS (os.TempDir()).
	// CreateTemp vừa TẠO vừa MỞ file (đọc+ghi, quyền 0o600 — chỉ chủ sở hữu đọc được).
	f, err := os.CreateTemp("", "sample")
	check(err)

	// Tên file = prefix + chuỗi số ngẫu nhiên => nhiều goroutine/tiến trình gọi đồng thời
	// không bao giờ trùng nhau (CreateTemp dùng O_EXCL và thử lại nếu trùng).
	fmt.Println("Temp file name:", f.Name()) // Output (ví dụ): Temp file name: /tmp/sample610887201
	// Trên macOS, thư mục tạm là $TMPDIR, dạng /var/folders/xx/.../T/

	// Dọn dẹp: OS có thể tự xoá /tmp sau một thời gian, nhưng hãy chủ động xoá.
	// defer chạy LIFO => f.Close() chạy TRƯỚC os.Remove (cần trên Windows).
	defer os.Remove(f.Name())
	defer f.Close()

	_, err = f.Write([]byte{1, 2, 3, 4})
	check(err)

	/* ======================= 2. Pattern với "*" ======================= */
	fmt.Println("==== 2. Pattern có * ====")
	// Nếu pattern chứa "*", phần ngẫu nhiên thay vào vị trí "*" CUỐI CÙNG.
	// => giữ được đuôi file (hữu ích khi công cụ khác dựa vào đuôi .json/.png).
	j, err := os.CreateTemp("", "report-*.json")
	check(err)
	defer os.Remove(j.Name())
	defer j.Close()
	base := filepath.Base(j.Name())
	fmt.Println(strings.HasPrefix(base, "report-"), filepath.Ext(base)) // Output: true .json

	// GOTCHA: pattern KHÔNG được chứa "/" — muốn đặt trong thư mục con thì truyền dir.

	/* ======================= 3. os.MkdirTemp ======================= */
	fmt.Println("==== 3. os.MkdirTemp ====")
	// Cần nhiều file tạm? Tạo hẳn một thư mục tạm, cuối cùng RemoveAll một phát.
	dname, err := os.MkdirTemp("", "sampledir")
	check(err)
	fmt.Println("Temp dir name:", dname) // Output (ví dụ): Temp dir name: /tmp/sampledir2225615141
	defer os.RemoveAll(dname)

	// Tự "chế" tên file trong thư mục tạm bằng filepath.Join.
	fname := filepath.Join(dname, "file1")
	err = os.WriteFile(fname, []byte{1, 2}, 0o666)
	check(err)

	// Hoặc tạo file tạm NẰM TRONG thư mục tạm đó (dir != "").
	inner, err := os.CreateTemp(dname, "inner-*.txt")
	check(err)
	check(inner.Close())
	entries, _ := os.ReadDir(dname)
	fmt.Println("số file trong dir tạm:", len(entries)) // Output: số file trong dir tạm: 2

	/* ======================= 4. Ghi chú thực tế ======================= */
	fmt.Println("==== 4. Ghi chú ====")
	fmt.Println("os.TempDir() khác rỗng:", os.TempDir() != "") // Output: os.TempDir() khác rỗng: true
	// TIP: Trong test, dùng t.TempDir(): tạo thư mục riêng cho mỗi test và TỰ XOÁ khi
	//      test kết thúc — không cần defer gì cả (xem exercises_test.go của chặng này).
	// TIP: Ghi file "nguyên tử": CreateTemp trong CÙNG thư mục với file đích, ghi xong
	//      thì os.Rename đè lên (xem bài 03).
	// GOTCHA: defer KHÔNG chạy khi gọi os.Exit hoặc log.Fatal => file tạm bị bỏ lại.
	// GOTCHA: Đừng hard-code "/tmp/..." — không tồn tại trên Windows, và nhiều tiến trình
	//         dùng chung một tên cố định sẽ ghi đè nhau (lỗi bảo mật symlink attack).
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Bỏ các defer Remove rồi chạy, sau đó `ls $TMPDIR | grep sample` để thấy rác.
//   2. Viết hàm withTempDir(fn func(dir string) error) error tự tạo & dọn thư mục tạm.
//   3. In quyền của file tạo bởi CreateTemp (Stat().Mode().Perm()) — vì sao là 0o600?
