// Bài 12.05 — Logging (log & log/slog)
// Nguồn: https://gobyexample.com/logging (mở rộng thêm)
// Chạy:  go run ./lessons/12_cli_os/05_logging
//
// Mục tiêu:
//   - Dùng package log: logger mặc định, flags (Lmicroseconds, Lshortfile), prefix, log.New, ghi vào buffer.
//   - Dùng structured logging với log/slog (Go 1.21+): TextHandler, JSONHandler, key-value, levels.
//   - Gắn ngữ cảnh: logger.With, WithGroup, slog.Group, LogAttrs; đổi level lúc runtime bằng LevelVar.
//   - Đưa attribute từ context.Context (request_id...) vào log bằng Handler tuỳ biến.
package main

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"
	"time"
)

/* ---------- Handler tuỳ biến: lấy attr từ context ---------- */

type ctxKey struct{}

// withRequestID gắn request_id vào context (thường làm ở middleware HTTP).
func withRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, ctxKey{}, id)
}

// ctxHandler bọc một slog.Handler khác (decorator) và thêm request_id nếu ctx có.
type ctxHandler struct{ slog.Handler }

func (h ctxHandler) Handle(ctx context.Context, r slog.Record) error {
	if id, ok := ctx.Value(ctxKey{}).(string); ok {
		r.AddAttrs(slog.String("request_id", id))
	}
	return h.Handler.Handle(ctx, r)
}

// WithAttrs/WithGroup phải trả về ctxHandler để không "mất" lớp bọc khi gọi logger.With.
func (h ctxHandler) WithAttrs(as []slog.Attr) slog.Handler {
	return ctxHandler{h.Handler.WithAttrs(as)}
}
func (h ctxHandler) WithGroup(name string) slog.Handler {
	return ctxHandler{h.Handler.WithGroup(name)}
}

// noTime bỏ attr "time" để output ví dụ cố định (deterministic). Production thì GIỮ time.
func noTime(groups []string, a slog.Attr) slog.Attr {
	if a.Key == slog.TimeKey && len(groups) == 0 {
		return slog.Attr{}
	}
	return a
}

func main() {
	// Logger mặc định của package log ghi ra STDERR. Để output trong bài hiển thị đúng
	// thứ tự cùng fmt.Println, ta chuyển nó sang stdout.
	log.SetOutput(os.Stdout)

	/* ======================= 1. Package log (bản gốc) ======================= */
	fmt.Println("==== 1. log chuẩn ====")
	log.Println("standard logger") // Output (ví dụ): 2025/08/22 10:45:16 standard logger

	// Flags điều khiển phần đầu dòng log.
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	log.Println("with micro") // Output (ví dụ): 2025/08/22 10:45:16.904141 with micro

	log.SetFlags(log.LstdFlags | log.Lshortfile) // tên file:dòng gọi log
	log.Println("with file/line")                // Output (ví dụ): 2025/08/22 10:45:16 main.go:72: with file/line

	// Logger riêng với prefix và đích ghi tuỳ ý.
	mylog := log.New(os.Stdout, "my:", log.LstdFlags)
	mylog.Println("from mylog") // Output (ví dụ): my:2025/08/22 10:45:16 from mylog
	mylog.SetPrefix("ohmy:")
	mylog.Println("from mylog") // Output (ví dụ): ohmy:2025/08/22 10:45:16 from mylog

	// Đích ghi là bất kỳ io.Writer nào — ví dụ bytes.Buffer (tiện cho test).
	var buf bytes.Buffer
	buflog := log.New(&buf, "buf:", log.LstdFlags)
	buflog.Println("hello")
	fmt.Print("from buflog:", buf.String()) // Output (ví dụ): from buflog:buf:2025/08/22 10:45:16 hello

	// Lmsgprefix: đặt prefix ngay trước message (sau timestamp). Flags=0: không timestamp.
	plain := log.New(os.Stdout, "[app] ", log.Lmsgprefix)
	plain.Println("không có thời gian") // Output: [app] không có thời gian
	// GOTCHA: log.Fatal* = in + os.Exit(1) => defer KHÔNG chạy. log.Panic* = in + panic.
	//         Chỉ dùng Fatal trong main lúc khởi động, không dùng trong thư viện/handler.

	/* ======================= 2. slog JSON (bản gốc) ======================= */
	fmt.Println("==== 2. slog JSONHandler ====")
	// Bản gốc ghi ra os.Stderr với options nil (có time). Ở đây dùng stdout + bỏ time.
	opts := &slog.HandlerOptions{ReplaceAttr: noTime}
	myslog := slog.New(slog.NewJSONHandler(os.Stdout, opts))
	myslog.Info("hi there")
	// Output: {"level":"INFO","msg":"hi there"}
	myslog.Info("hello again", "key", "val", "age", 25) // cặp key-value xen kẽ
	// Output: {"level":"INFO","msg":"hello again","key":"val","age":25}

	/* ======================= 3. TextHandler & levels ======================= */
	fmt.Println("==== 3. TextHandler & levels ====")
	// Mặc định Handler bỏ qua log dưới INFO. LevelVar cho phép đổi level lúc runtime.
	var level slog.LevelVar // zero value = INFO
	text := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: &level, ReplaceAttr: noTime}))
	text.Debug("không hiện vì level=INFO")
	text.Warn("disk gần đầy", "free_pct", 7.5)
	// Output: level=WARN msg="disk gần đầy" free_pct=7.5
	level.Set(slog.LevelDebug) // vd: bật qua endpoint admin hoặc tín hiệu SIGUSR1
	text.Debug("giờ đã hiện", "cache", "miss")
	// Output: level=DEBUG msg="giờ đã hiện" cache=miss

	// GOTCHA: số lượng tham số lẻ => slog thêm khoá "!BADKEY". go vet bắt được lỗi này.
	// (Ở đây truyền qua slice để vet không chặn ví dụ; viết trực tiếp thì vet báo
	// "call to slog.Logger.Info missing a final value".)
	badArgs := []any{"chỉ-có-key"}
	text.Info("lẻ tham số", badArgs...)
	// Output: level=INFO msg="lẻ tham số" !BADKEY=chỉ-có-key

	/* ======================= 4. With, Group, LogAttrs ======================= */
	fmt.Println("==== 4. With / Group / LogAttrs ====")
	jlog := slog.New(slog.NewJSONHandler(os.Stdout, opts))
	// With trả logger con luôn kèm các attr chung (service, version...).
	svc := jlog.With("service", "billing", "version", "1.2.0")
	svc.Info("started")
	// Output: {"level":"INFO","msg":"started","service":"billing","version":"1.2.0"}

	// Group gom attr thành object lồng nhau.
	svc.Info("request", slog.Group("http", "method", "GET", "status", 200))
	// Output: {"level":"INFO","msg":"request","service":"billing","version":"1.2.0","http":{"method":"GET","status":200}}

	// LogAttrs + slog.String/Int/Duration: kiểu rõ ràng, ít cấp phát nhất (hot path).
	jlog.LogAttrs(context.Background(), slog.LevelError, "query chậm",
		slog.String("table", "orders"), slog.Duration("took", 1500*time.Millisecond))
	// Output: {"level":"ERROR","msg":"query chậm","table":"orders","took":1500000000}

	/* ======================= 5. Attr từ context ======================= */
	fmt.Println("==== 5. Context attrs ====")
	clog := slog.New(ctxHandler{slog.NewJSONHandler(os.Stdout, opts)})
	ctx := withRequestID(context.Background(), "req-42")
	// Phải dùng biến thể *Context để handler nhận được ctx.
	clog.InfoContext(ctx, "xử lý đơn hàng", "order_id", 1001)
	// Output: {"level":"INFO","msg":"xử lý đơn hàng","order_id":1001,"request_id":"req-42"}
	clog.With("user", "an").WarnContext(ctx, "hết hạn mức")
	// Output: {"level":"WARN","msg":"hết hạn mức","user":"an","request_id":"req-42"}

	/* ======================= 6. slog.SetDefault ======================= */
	fmt.Println("==== 6. SetDefault ====")
	// SetDefault đổi logger cho slog.Info(...) toàn cục VÀ cả log.Println cũ
	// (log chuẩn được chuyển hướng qua handler của slog).
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{ReplaceAttr: noTime})))
	slog.Info("qua slog mặc định", "n", 1) // Output: level=INFO msg="qua slog mặc định" n=1
	log.Print("log cũ cũng đi qua slog")   // Output: level=INFO msg="log cũ cũng đi qua slog"

	// TIP: Production nên dùng JSONHandler (máy đọc: Loki, ELK, CloudWatch), dev dùng TextHandler.
	// TIP: Log là key-value có cấu trúc, đừng nhét dữ liệu vào message bằng Sprintf:
	//      slog.Info("user login", "user_id", id) thay vì slog.Info(fmt.Sprintf("user %d login", id)).
	// GOTCHA: Đừng log secret (password, token). Implement slog.LogValuer để che (redact).
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Bỏ ReplaceAttr: noTime để thấy trường "time" chuẩn RFC3339.
//   2. Thêm AddSource: true vào HandlerOptions — log có thêm trường gì?
//   3. Viết type Password string implement LogValue() trả "***" rồi log thử.
