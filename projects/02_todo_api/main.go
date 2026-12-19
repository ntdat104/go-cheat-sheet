// Project 02 — todo_api: REST API quản lý todo bằng thư viện chuẩn.
//
// Chạy:
//
//	go run ./projects/02_todo_api                 # server thật ở :8080, Ctrl+C để tắt (graceful)
//	go run ./projects/02_todo_api -addr :9000
//	go run ./projects/02_todo_api -demo           # tự gọi vài request rồi tắt
//	go test -race ./projects/02_todo_api
//
// Xem README.md cùng thư mục để biết các lệnh curl.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

func main() {
	addr := flag.String("addr", ":8080", "địa chỉ lắng nghe")
	demo := flag.Bool("demo", false, "chạy demo: khởi động server ở cổng ngẫu nhiên, gửi vài request rồi tắt")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))

	// Ctrl+C (SIGINT) hoặc SIGTERM (docker stop, kubernetes) → ctx bị hủy.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	listenAddr := *addr
	if *demo {
		listenAddr = "127.0.0.1:0" // cổng 0 = hệ điều hành chọn cổng trống
	}
	ln, err := net.Listen("tcp", listenAddr)
	if err != nil {
		logger.Error("listen", "err", err)
		os.Exit(1)
	}

	if *demo {
		// Demo: hủy ctx sau khi chạy xong các request → server tự shutdown.
		demoCtx, cancel := context.WithCancel(ctx)
		go func() {
			defer cancel()
			runDemo("http://"+ln.Addr().String(), os.Stdout)
		}()
		ctx = demoCtx
	}

	if err := serve(ctx, ln, NewAPI(NewMemoryStore(), logger).Handler(), logger); err != nil {
		logger.Error("server", "err", err)
		os.Exit(1)
	}
}

// serve chạy HTTP server trên ln cho tới khi ctx bị hủy, rồi shutdown nhẹ nhàng:
// ngừng nhận kết nối mới, chờ request đang xử lý xong (tối đa 10s).
func serve(ctx context.Context, ln net.Listener, h http.Handler, logger *slog.Logger) error {
	srv := &http.Server{
		Handler: h,
		// Luôn đặt timeout cho server public — mặc định là KHÔNG giới hạn
		// (dễ bị tấn công Slowloris).
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("server started", "addr", ln.Addr().String())
		// Serve luôn trả lỗi khác nil; ErrServerClosed nghĩa là do Shutdown → bình thường.
		if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh: // server chết sớm (vd lỗi listener)
		return err
	case <-ctx.Done():
	}

	logger.Info("shutting down...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	logger.Info("server stopped")
	return <-errCh // nil nếu Serve kết thúc bình thường
}

// runDemo gửi một loạt request mẫu và in kết quả ra out.
func runDemo(base string, out io.Writer) {
	client := &http.Client{Timeout: 5 * time.Second}
	steps := []struct{ method, path, body string }{
		{"GET", "/healthz", ""},
		{"POST", "/todos", `{"title":"Học Go"}`},
		{"POST", "/todos", `{"title":"Viết test","done":true}`},
		{"POST", "/todos", `{"title":"   "}`},
		{"GET", "/todos", ""},
		{"PATCH", "/todos/1", `{"done":true}`},
		{"GET", "/todos?done=true", ""},
		{"DELETE", "/todos/2", ""},
		{"GET", "/todos/2", ""},
		{"POST", "/todos/1", ""}, // sai method → 405
	}
	for _, s := range steps {
		var body io.Reader
		if s.body != "" {
			body = strings.NewReader(s.body)
		}
		req, _ := http.NewRequest(s.method, base+s.path, body)
		if s.body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := client.Do(req)
		if err != nil {
			fmt.Fprintf(out, "%s %s → lỗi: %v\n", s.method, s.path, err)
			continue
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		fmt.Fprintf(out, "%-6s %-18s %s\n", s.method, s.path, resp.Status)
		if t := strings.TrimSpace(string(b)); t != "" {
			fmt.Fprintf(out, "       %s\n", t)
		}
	}
}
