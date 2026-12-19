// Bài 12.07 — Exec'ing Processes (thay thế tiến trình hiện tại)
// Nguồn: https://gobyexample.com/execing-processes (mở rộng thêm)
// Chạy:  go run ./lessons/12_cli_os/07_execing_processes
//
// Mục tiêu:
//   - Hiểu syscall.Exec (execve): THAY THẾ hoàn toàn tiến trình Go hiện tại bằng chương trình khác.
//   - Phân biệt với bài 06 (os/exec: sinh tiến trình CON, cha vẫn sống và chờ kết quả).
//   - Chuẩn bị đúng 3 thứ cho Exec: đường dẫn tuyệt đối (exec.LookPath), argv (gồm argv[0]), env.
//   - Biết hệ quả: code sau Exec không chạy, defer không chạy, PID giữ nguyên.
//
// Yêu cầu: macOS/Linux (syscall.Exec không có trên Windows).
package main

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

func main() {
	/* ======================= 1. Khi nào dùng exec? ======================= */
	fmt.Println("==== 1. Exec là gì ====")
	// Go không có "fork" cổ điển kiểu C (fork trong chương trình đa luồng rất nguy hiểm),
	// nhưng có exec: nạp chương trình mới vào CHÍNH tiến trình này.
	// Dùng khi Go chỉ là "launcher": chuẩn bị env/cấu hình rồi nhường chỗ cho chương trình
	// thật (giống `exec "$@"` trong entrypoint.sh của Docker). Tín hiệu, exit code,
	// stdin/stdout... đi thẳng tới chương trình mới, không qua lớp trung gian.
	fmt.Println("PID trước exec:", os.Getpid() > 0) // Output: PID trước exec: true

	/* ======================= 2. Tìm đường dẫn tuyệt đối ======================= */
	fmt.Println("==== 2. LookPath ====")
	// syscall.Exec cần đường dẫn TUYỆT ĐỐI tới binary — nó không tự tìm trong PATH.
	binary, lookErr := exec.LookPath("ls")
	if lookErr != nil {
		panic(lookErr)
	}
	fmt.Println("ls nằm ở:", binary) // Output (ví dụ): ls nằm ở: /bin/ls

	/* ======================= 3. argv & env ======================= */
	fmt.Println("==== 3. argv & env ====")
	// argv dạng slice; phần tử ĐẦU là tên chương trình (argv[0]) theo quy ước Unix.
	// GOTCHA: quên argv[0] => "-a" bị coi là tên chương trình và mất tác dụng.
	args := []string{"ls", "-a", "-l", "-h"}
	// Chương trình mới cần env; ở đây truyền nguyên env hiện tại (có thể thêm/bớt).
	env := os.Environ()
	fmt.Println("argv:", args) // Output: argv: [ls -a -l -h]

	/* ======================= 4. Exec ======================= */
	fmt.Println("==== 4. syscall.Exec => từ đây trở đi là output của ls ====")
	// GOTCHA: defer KHÔNG chạy, buffer chưa Flush (bufio.Writer) bị MẤT, file tạm không
	// được dọn — giống os.Exit. Hãy dọn dẹp/flush TRƯỚC khi Exec.
	defer fmt.Println("dòng này không bao giờ được in")

	// Nếu thành công, Exec KHÔNG BAO GIỜ trả về: tiến trình đã thành `ls`.
	// PID giữ nguyên; exit code của chương trình = exit code của ls.
	execErr := syscall.Exec(binary, args, env)
	if execErr != nil {
		// Chỉ tới được đây khi Exec thất bại (vd đường dẫn sai, không có quyền thực thi).
		panic(execErr)
	}
	// Output (ví dụ — danh sách file trong thư mục hiện tại):
	// total 16
	// drwxr-xr-x  4 me  staff  128B Aug 21 10:45 .
	// drwxr-xr-x 91 me  staff  2.9K Aug 21 10:45 ..
	// ...
}

// TIP: Muốn CHẠY lệnh rồi tiếp tục làm việc => os/exec (bài 06). Exec chỉ khi muốn nhường chỗ.
// TIP: Go 1.x không cung cấp fork() thuần; os.StartProcess / exec.Cmd dùng fork+exec an toàn
//      bên trong runtime.
//
// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Exec `env` với env chỉ gồm []string{"HELLO=world"} — kết quả in ra gì?
//   2. Đổi args thành []string{"-a", "-l"} (quên argv[0]) và quan sát khác biệt.
//   3. Exec `sh -c 'echo PID=$$'` và so sánh với os.Getpid() in trước đó.
