// Bài 12.06 — Spawning Processes (chạy tiến trình con)
// Nguồn: https://gobyexample.com/spawning-processes (mở rộng thêm)
// Chạy:  go run ./lessons/12_cli_os/06_spawning_processes
//
// Mục tiêu:
//   - Chạy lệnh ngoài với os/exec: Output, CombinedOutput, Run, Start/Wait.
//   - Phân biệt lỗi: không tìm thấy lệnh (*exec.Error) vs lệnh chạy nhưng exit != 0 (*exec.ExitError).
//   - Nối stdin/stdout với tiến trình con qua pipe (StdinPipe/StdoutPipe) hoặc gán cmd.Stdin.
//   - Giới hạn thời gian bằng exec.CommandContext + context.WithTimeout.
//   - Tránh shell injection: truyền tham số dạng slice, chỉ dùng "bash -c" khi thật cần.
//
// Yêu cầu: macOS/Linux có sẵn date, grep, bash, ls, sleep, sh.
package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	/* ======================= 1. Output — chạy & lấy stdout ======================= */
	fmt.Println("==== 1. date ====")
	// exec.Command tạo *Cmd mô tả tiến trình; CHƯA chạy.
	dateCmd := exec.Command("date")
	// Output chạy lệnh, chờ xong, trả stdout. Lỗi nếu không chạy được hoặc exit != 0.
	dateOut, err := dateCmd.Output()
	if err != nil {
		panic(err)
	}
	fmt.Println("> date")
	fmt.Println(string(dateOut)) // Output (ví dụ): Thu Aug 21 10:45:16 +07 2025

	/* ======================= 2. Phân loại lỗi ======================= */
	fmt.Println("==== 2. Lỗi khi chạy lệnh ====")
	// `date -x`: cờ không hợp lệ => lệnh CHẠY được nhưng thoát với mã khác 0.
	_, err = exec.Command("date", "-x").Output()
	if err != nil {
		var execErr *exec.Error
		var exitErr *exec.ExitError
		switch {
		case errors.As(err, &execErr): // không tìm thấy / không thực thi được
			fmt.Println("failed executing:", err)
		case errors.As(err, &exitErr):
			fmt.Println("command exit rc =", exitErr.ExitCode()) // Output (macOS/Linux): command exit rc = 1
			// Khi dùng Output(), stderr của lệnh được lưu trong exitErr.Stderr.
			fmt.Println("có stderr:", len(exitErr.Stderr) > 0) // Output: có stderr: true
		default:
			panic(err)
		}
	}
	// Lệnh không tồn tại => *exec.Error bọc exec.ErrNotFound.
	_, err = exec.Command("lenh-khong-ton-tai-xyz").Output()
	fmt.Println(errors.Is(err, exec.ErrNotFound)) // Output: true
	// TIP: exec.LookPath("git") để kiểm tra lệnh có trong PATH trước khi dùng.

	/* ======================= 3. Pipe stdin/stdout (bản gốc) ======================= */
	fmt.Println("==== 3. grep qua pipe ====")
	grepCmd := exec.Command("grep", "hello")
	// Lấy pipe TRƯỚC khi Start.
	grepIn, _ := grepCmd.StdinPipe()
	grepOut, _ := grepCmd.StdoutPipe()
	if err := grepCmd.Start(); err != nil { // Start: chạy nhưng KHÔNG chờ
		panic(err)
	}
	grepIn.Write([]byte("hello grep\ngoodbye grep"))
	grepIn.Close() // đóng stdin => grep nhận EOF và kết thúc
	grepBytes, _ := io.ReadAll(grepOut)
	grepCmd.Wait() // GOTCHA: đọc hết StdoutPipe TRƯỚC rồi mới Wait (Wait đóng pipe)
	fmt.Println("> grep hello")
	fmt.Println(string(grepBytes)) // Output: hello grep

	// Cách gọn hơn cho trường hợp đơn giản: gán cmd.Stdin, cmd.Stdout trực tiếp.
	var out bytes.Buffer
	cmd := exec.Command("grep", "-c", "grep")
	cmd.Stdin = strings.NewReader("hello grep\ngoodbye grep\nbye\n")
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil { // Run = Start + Wait
		panic(err)
	}
	fmt.Print("số dòng chứa grep: ", out.String()) // Output: số dòng chứa grep: 2

	/* ======================= 4. bash -c (bản gốc) ======================= */
	fmt.Println("==== 4. bash -c ====")
	// Lệnh trong exec.Command KHÔNG qua shell: không có glob, pipe, biến $X...
	// Muốn dùng tính năng shell thì gọi bash -c "chuỗi lệnh".
	dir, err := os.MkdirTemp("", "spawn-*")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(dir, "b.go"), []byte("y"), 0o644)

	lsCmd := exec.Command("bash", "-c", "ls -a -l -h")
	lsCmd.Dir = dir // chạy trong thư mục tạm cho output ngắn gọn
	lsOut, err := lsCmd.Output()
	if err != nil {
		panic(err)
	}
	fmt.Println("> ls -a -l -h")
	fmt.Println(string(lsOut))
	// Output (ví dụ):
	// total 16
	// drwx------  4 me  staff  128B Aug 21 10:45 .
	// ...
	// -rw-r--r--  1 me  staff    1B Aug 21 10:45 a.txt

	// Tính năng shell: glob (*.txt), pipe (|) — chỉ có khi đi qua bash -c.
	globCmd := exec.Command("bash", "-c", "ls *.txt *.go | wc -l | tr -d ' '")
	globCmd.Dir = dir
	globOut, _ := globCmd.Output()
	fmt.Print("số file khớp glob: ", string(globOut)) // Output: số file khớp glob: 2

	// GOTCHA: shell injection! Đừng bao giờ ghép input người dùng vào chuỗi bash -c:
	//   exec.Command("bash", "-c", "ls "+userInput)   // userInput = "; rm -rf ~" => thảm hoạ
	// Hãy truyền tham số tách rời: exec.Command("ls", "--", userInput).

	/* ======================= 5. CombinedOutput & Stderr riêng ======================= */
	fmt.Println("==== 5. CombinedOutput ====")
	both, err := exec.Command("sh", "-c", "echo out; echo err 1>&2; exit 3").CombinedOutput()
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		fmt.Printf("%q exit=%d\n", both, exitErr.ExitCode()) // Output: "out\nerr\n" exit=3
	}
	var stdout, stderr bytes.Buffer
	cmd = exec.Command("sh", "-c", "echo out; echo err 1>&2")
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	_ = cmd.Run()
	fmt.Printf("stdout=%q stderr=%q\n", stdout.String(), stderr.String()) // Output: stdout="out\n" stderr="err\n"

	/* ======================= 6. Timeout với CommandContext ======================= */
	fmt.Println("==== 6. CommandContext timeout ====")
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	start := time.Now()
	err = exec.CommandContext(ctx, "sleep", "5").Run()
	fmt.Println("lỗi:", err)                                    // Output: lỗi: signal: killed
	fmt.Println("ctx:", ctx.Err())                              // Output: ctx: context deadline exceeded
	fmt.Println("dừng sớm:", time.Since(start) < 2*time.Second) // Output: dừng sớm: true
	// Khi ctx hết hạn, Go gửi SIGKILL cho tiến trình con (tuỳ chỉnh bằng cmd.Cancel,
	// ví dụ gửi SIGTERM để nó dọn dẹp; cmd.WaitDelay giới hạn thời gian chờ I/O sau đó).
	// GOTCHA: chỉ tiến trình con trực tiếp bị kill; "cháu" (vd bash -c "sleep 100 &")
	// vẫn có thể sống tiếp. Cần kill cả process group: SysProcAttr{Setpgid: true}.

	/* ======================= 7. Cmd.String & env ======================= */
	fmt.Println("==== 7. Tiện ích ====")
	c := exec.Command("echo", "xin", "chào")
	fmt.Println(filepath.Base(strings.Fields(c.String())[0]), strings.Fields(c.String())[1:]) // Output: echo [xin chào]
	// TIP: cmd.Env (xem bài 04), cmd.Dir (thư mục làm việc), cmd.Process.Pid sau Start.
	// TIP: Mỗi *exec.Cmd chỉ chạy được MỘT lần — muốn chạy lại phải tạo Cmd mới.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Chạy `git rev-parse --short HEAD` và in commit hiện tại (xử lý khi không có git).
//   2. Nối hai lệnh `echo -e "b\na"` | `sort` bằng cách gán cmd2.Stdin, _ = cmd1.StdoutPipe().
//   3. Đổi timeout ở mục 6 thành 3s và lệnh thành `sleep 1` — kết quả ra sao?
