// Bài 12.08 — Signals (tín hiệu hệ điều hành)
// Nguồn: https://gobyexample.com/signals (mở rộng thêm)
// Chạy:  go run ./lessons/12_cli_os/08_signals
//
// Mục tiêu:
//   - Nhận tín hiệu Unix (SIGINT từ Ctrl+C, SIGTERM từ `kill`/Docker/Kubernetes) qua signal.Notify.
//   - Bài tự gửi tín hiệu cho CHÍNH NÓ (syscall.Kill(os.Getpid(), ...)) để tự kết thúc,
//     thay vì chờ bạn bấm Ctrl+C như bản gốc.
//   - Dùng signal.NotifyContext (Go 1.16+) để biến tín hiệu thành context bị huỷ.
//   - Viết graceful shutdown cho HTTP server: ngừng nhận request mới, chờ request đang chạy xong.
//
// Yêu cầu: macOS/Linux (syscall.Kill).
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// sendSelf gửi tín hiệu sig cho chính tiến trình này sau một khoảng trễ —
// mô phỏng người dùng bấm Ctrl+C (SIGINT) hoặc orchestrator gửi SIGTERM.
func sendSelf(sig syscall.Signal, after time.Duration) {
	go func() {
		time.Sleep(after)
		_ = syscall.Kill(os.Getpid(), sig)
	}()
}

func main() {
	/* ======================= 1. signal.Notify (bản gốc) ======================= */
	fmt.Println("==== 1. signal.Notify ====")
	// Go nhận tín hiệu bằng cách gửi giá trị os.Signal vào channel.
	// GOTCHA: channel PHẢI có buffer (ít nhất 1): package signal gửi không chặn,
	// nếu không ai sẵn sàng nhận thì tín hiệu bị BỎ.
	sigs := make(chan os.Signal, 1)
	// Đăng ký nhận các tín hiệu cụ thể. Không liệt kê gì = nhận MỌI tín hiệu (hiếm khi muốn).
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	// (Ví dụ này chỉ minh hoạ trên kênh chính; thực tế còn có thể select cùng các channel khác.)
	done := make(chan bool, 1)
	// Goroutine chặn chờ tín hiệu; nhận được thì in ra và báo cho main kết thúc.
	go func() {
		sig := <-sigs
		fmt.Println()
		fmt.Println(sig)
		done <- true
	}()

	// Bản gốc chờ bạn bấm Ctrl+C. Ở đây tự gửi SIGINT sau 100ms.
	sendSelf(syscall.SIGINT, 100*time.Millisecond)
	fmt.Println("awaiting signal")
	<-done
	fmt.Println("exiting")
	// Output:
	// awaiting signal
	//
	// interrupt
	// exiting

	// Huỷ đăng ký: từ giờ SIGINT/SIGTERM quay về hành vi mặc định (kết thúc chương trình)
	// cho tới khi có Notify mới.
	signal.Stop(sigs)

	// GOTCHA: SIGKILL (kill -9) và SIGSTOP KHÔNG bắt được — OS giết thẳng. Vì vậy
	// Kubernetes gửi SIGTERM trước, đợi terminationGracePeriodSeconds rồi mới SIGKILL.

	/* ======================= 2. NotifyContext ======================= */
	fmt.Println("==== 2. signal.NotifyContext ====")
	// ctx bị huỷ khi nhận SIGINT/SIGTERM — truyền ctx này xuống worker, DB query, HTTP...
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	sendSelf(syscall.SIGTERM, 100*time.Millisecond)
	ticks := 0
	ticker := time.NewTicker(30 * time.Millisecond)
loop:
	for {
		select {
		case <-ticker.C:
			ticks++ // "làm việc" cho tới khi bị yêu cầu dừng
		case <-ctx.Done():
			break loop
		}
	}
	ticker.Stop()
	fmt.Println("worker dừng, đã chạy được vài tick:", ticks > 0) // Output: worker dừng, đã chạy được vài tick: true
	fmt.Println("lý do:", context.Cause(ctx))                     // Output: lý do: terminated signal received (Go 1.26+; bản cũ hơn: context canceled)
	// stop() huỷ đăng ký => Ctrl+C lần 2 sẽ giết chương trình ngay (hành vi mặc định).
	// TIP: idiom "Ctrl+C lần 1 = dừng êm, lần 2 = thoát cứng" chính là gọi stop() ngay sau <-ctx.Done().
	stop()

	/* ======================= 3. Graceful shutdown HTTP server ======================= */
	fmt.Println("==== 3. Graceful shutdown ====")
	gracefulShutdownDemo()
	// Output:
	// server đang chạy
	// request chậm: bắt đầu
	// nhận tín hiệu => bắt đầu shutdown
	// request chậm: xong
	// client nhận: "xong việc"
	// shutdown hoàn tất: <nil>
	// Serve trả về: http: Server closed
}

func gracefulShutdownDemo() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	started := make(chan struct{})
	mux := http.NewServeMux()
	mux.HandleFunc("GET /slow", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("request chậm: bắt đầu")
		close(started)
		time.Sleep(300 * time.Millisecond) // giả lập việc nặng (ghi DB, gọi API...)
		fmt.Println("request chậm: xong")
		fmt.Fprint(w, "xong việc")
	})

	// Lắng nghe trên cổng ngẫu nhiên của localhost (không ra Internet).
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	srv := &http.Server{Handler: mux}
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(ln) }()
	fmt.Println("server đang chạy")

	// Một client gửi request chậm.
	clientDone := make(chan struct{})
	go func() {
		defer close(clientDone)
		resp, err := http.Get("http://" + ln.Addr().String() + "/slow")
		if err != nil {
			fmt.Println("client lỗi:", err)
			return
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		fmt.Printf("client nhận: %q\n", b)
	}()

	// Đợi request bắt đầu rồi mới "bấm Ctrl+C" — để thấy request đang dở vẫn được hoàn tất.
	<-started
	_ = syscall.Kill(os.Getpid(), syscall.SIGTERM)

	<-ctx.Done() // main goroutine chặn ở đây trong suốt vòng đời server
	fmt.Println("nhận tín hiệu => bắt đầu shutdown")
	stop()

	// Shutdown: đóng listener (ngừng nhận kết nối mới), chờ request đang xử lý xong,
	// nhưng tối đa 5s — quá hạn thì trả lỗi và ta có thể srv.Close() để cắt cứng.
	shCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err = srv.Shutdown(shCtx)
	<-clientDone // chờ client in kết quả để output có thứ tự ổn định
	fmt.Println("shutdown hoàn tất:", err)

	// Serve trả về http.ErrServerClosed ngay khi Shutdown bắt đầu — đây KHÔNG phải lỗi thật.
	if err := <-serveErr; errors.Is(err, http.ErrServerClosed) {
		fmt.Println("Serve trả về:", err)
	}
	// TIP: thứ tự dọn dẹp chuẩn: ngừng nhận việc mới -> chờ việc đang làm -> flush log/metrics
	//      -> đóng DB/queue -> thoát. Tổng thời gian < grace period của orchestrator.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Thêm syscall.SIGHUP vào Notify và dùng nó để "reload cấu hình" thay vì thoát.
//   2. Giảm timeout Shutdown xuống 100ms — Shutdown trả lỗi gì? Request chậm ra sao?
//   3. Build binary, chạy mục 1 bản gốc (bỏ sendSelf) rồi thử Ctrl+C và `kill -TERM <pid>`.
