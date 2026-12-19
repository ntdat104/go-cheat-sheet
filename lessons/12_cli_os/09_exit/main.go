// Bài 12.09 — Exit (thoát chương trình với mã trạng thái)
// Nguồn: https://gobyexample.com/exit (mở rộng thêm)
// Chạy:  go run ./lessons/12_cli_os/09_exit          (go run in "exit status 3")
// Build: go build -o exitdemo ./lessons/12_cli_os/09_exit && ./exitdemo; echo $?   (in 3)
//
// LƯU Ý: bài này CỐ Ý thoát với mã 3 (giống bản gốc) — không phải lỗi.
//
// Mục tiêu:
//   - Dùng os.Exit(code) để trả exit status cho shell/CI/orchestrator.
//   - Hiểu os.Exit thoát NGAY LẬP TỨC: defer KHÔNG chạy, buffer không được flush.
//   - Biết pattern `func main() { os.Exit(run()) }` để vừa có exit code vừa giữ được defer.
//   - Nắm quy ước mã thoát: 0 = OK, 1 = lỗi chung, 2 = sai cú pháp, panic = 2, 128+N = chết bởi tín hiệu N.
package main

import (
	"bufio"
	"fmt"
	"os"
)

// run chứa toàn bộ logic và TRẢ VỀ exit code. Vì run kết thúc bình thường (return),
// mọi defer bên trong run đều chạy trước khi main gọi os.Exit.
func run() int {
	defer fmt.Println("[run] defer trong run() CÓ chạy (dọn dẹp xong)")

	/* ======================= 1. Exit code ======================= */
	fmt.Println("==== 1. Exit code ====")
	// Khác C, giá trị return của main KHÔNG phải exit code: main trả về (kết thúc bình thường)
	// => exit 0. Muốn mã khác 0 phải gọi os.Exit.
	// Quy ước:
	//   0       thành công
	//   1       lỗi chung (log.Fatal dùng 1)
	//   2       dùng sai cú pháp/cờ (package flag dùng 2); panic không recover cũng exit 2
	//   3..125  tuỳ ứng dụng định nghĩa (bản gốc dùng 3)
	//   126/127 shell: không thực thi được / không tìm thấy lệnh
	//   128+N   tiến trình bị tín hiệu N giết (vd 130 = Ctrl+C/SIGINT, 137 = SIGKILL)
	fmt.Println("chuẩn bị thoát với mã 3") // Output: chuẩn bị thoát với mã 3

	/* ======================= 2. Bẫy: buffer chưa Flush ======================= */
	fmt.Println("==== 2. Flush trước khi thoát ====")
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush() // defer trong run => CHẠY, dòng dưới được in ra
	fmt.Fprintln(w, "dòng ghi qua bufio — được Flush nhờ defer trong run()")
	// Nếu gọi os.Exit ngay tại đây thay vì return, dòng trên sẽ MẤT.

	return 3
}

func main() {
	// Bản gốc: defer này sẽ KHÔNG BAO GIỜ chạy, vì os.Exit thoát ngay lập tức,
	// không unwind stack. Ký tự "!" không bao giờ được in.
	defer fmt.Println("!")

	code := run()

	/* ======================= 3. os.Exit ======================= */
	fmt.Println("==== 3. os.Exit(3) — defer \"!\" trong main sẽ KHÔNG chạy ====")
	// GOTCHA: các thứ cũng "thoát mà không chạy defer": os.Exit, log.Fatal*, flag.ExitOnError,
	//         syscall.Exec. Ngược lại panic VẪN chạy defer (rồi exit 2).
	// GOTCHA: os.Exit trong goroutine bất kỳ cũng giết cả chương trình.
	// TIP: Chỉ gọi os.Exit ở MỘT chỗ — cuối main — theo pattern os.Exit(run()).
	//      Thư viện không bao giờ nên gọi os.Exit; hãy trả error.
	os.Exit(code)
	// Output:
	// ==== 1. Exit code ====
	// chuẩn bị thoát với mã 3
	// ==== 2. Flush trước khi thoát ====
	// dòng ghi qua bufio — được Flush nhờ defer trong run()
	// [run] defer trong run() CÓ chạy (dọn dẹp xong)
	// ==== 3. os.Exit(3) — defer "!" trong main sẽ KHÔNG chạy ====
	// exit status 3          <- dòng này do `go run` in ra (stderr), không phải chương trình
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Build binary, chạy rồi `echo $?` — so với output của `go run`.
//   2. Thay os.Exit(code) bằng panic("x") — "!" có được in không? Exit code là bao nhiêu?
//   3. Trong run(), gọi os.Exit(4) thay cho return 3 — dòng bufio và defer nào bị mất?
