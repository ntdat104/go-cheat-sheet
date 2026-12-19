//go:build !solution

// Package cliapp chứa bài tập chặng 12 — CLI & OS.
//
// Các hàm được thiết kế để test được: nhận args []string thay vì đọc os.Args,
// nhận hàm lookup thay vì đọc env thật, ghi ra io.Writer thay vì os.Stdout,
// trả exit code thay vì gọi os.Exit, nhận channel tín hiệu thay vì signal.Notify.
//
// Chấm bài:  go test ./exercises/12_cli_os/
// Lời giải:  go test -race -tags solution ./exercises/12_cli_os/
package cliapp

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"time"
)

// Bài 1 (dễ) — ParseKV chuyển các tham số dạng "key=value" thành map.
// Tách tại dấu "=" ĐẦU TIÊN (value có thể chứa "="). Key rỗng hoặc thiếu "=" => lỗi.
// Key lặp lại: giá trị sau ghi đè giá trị trước. args rỗng => map rỗng (không nil).
//
//	ParseKV([]string{"a=1", "b=x=y"}) == map[a:1 b:x=y], nil
//	ParseKV([]string{"oops"})         => lỗi
func ParseKV(args []string) (map[string]string, error) {
	// TODO: viết code ở đây (gợi ý: strings.Cut)
	return nil, nil
}

// Config là cấu hình ứng dụng nạp từ biến môi trường.
type Config struct {
	Name  string // APP_NAME, BẮT BUỘC (không có hoặc rỗng => lỗi)
	Port  int    // APP_PORT, mặc định 8080, phải trong 1..65535
	Debug bool   // APP_DEBUG, mặc định false, parse bằng strconv.ParseBool
}

// Bài 2 (dễ) — LoadConfig đọc cấu hình qua hàm lookup (có chữ ký giống os.LookupEnv).
// Giá trị không hợp lệ => trả lỗi.
//
//	LoadConfig(os.LookupEnv)  // production
func LoadConfig(lookup func(key string) (string, bool)) (Config, error) {
	// TODO: viết code ở đây
	return Config{}, nil
}

// Options là kết quả parse cờ cho một công cụ kiểu `head`.
type Options struct {
	Lines   int      // -n, mặc định 10, phải >= 0
	Verbose bool     // -v
	Output  string   // -o, mặc định "-"
	Files   []string // positional args còn lại (nil hoặc rỗng nếu không có)
}

// Bài 3 (trung bình) — ParseOptions parse args (KHÔNG gồm tên chương trình) bằng
// flag.NewFlagSet("head", flag.ContinueOnError), ghi thông báo lỗi/usage vào io.Discard.
//
//   - "-h" => trả lỗi thoả errors.Is(err, flag.ErrHelp)
//   - cờ lạ, sai kiểu, hoặc -n âm => lỗi
//
// Ví dụ:
//
//	ParseOptions([]string{"-n", "5", "-v", "a.txt", "b.txt"})
//	  == Options{Lines: 5, Verbose: true, Output: "-", Files: ["a.txt" "b.txt"]}
func ParseOptions(args []string) (Options, error) {
	// TODO: viết code ở đây
	return Options{}, nil
}

// Bài 4 (trung bình) — Run là CLI có 2 subcommand, trả về exit code:
//
//	greet [-name N] [-upper]  => in "Hello, N!\n" ra stdout (N mặc định "World";
//	                             -upper: in hoa toàn bộ câu chào)
//	sum <số>...               => in tổng các số nguyên ra stdout, vd "6\n"
//
// Quy tắc exit code:
//   - thành công => 0
//   - không có subcommand hoặc subcommand lạ => in thông báo ra stderr, trả 1
//   - lỗi parse cờ (cờ lạ...) => trả 2 (dùng flag.ContinueOnError, output cờ ra stderr)
//   - sum gặp tham số không phải số nguyên => in lỗi ra stderr, trả 1
func Run(args []string, stdout, stderr io.Writer) int {
	// TODO: viết code ở đây
	return 0
}

// ErrUsage báo người dùng gọi chương trình sai cách.
var ErrUsage = errors.New("usage error")

// Bài 5 (trung bình) — ExitCode ánh xạ error thành exit code của tiến trình:
//   - nil => 0
//   - lỗi (có thể đã bị wrap) là *exec.ExitError => mã thoát của tiến trình con (ExitCode())
//   - lỗi (có thể đã bị wrap) là ErrUsage => 2
//   - mọi lỗi khác => 1
func ExitCode(err error) int {
	// TODO: viết code ở đây (gợi ý: errors.As, errors.Is)
	return 0
}

// Bài 6 (khá) — RunCommand chạy lệnh name với args, cấp stdin cho nó, trả về stdout.
//
//   - Dùng exec.CommandContext để lệnh bị kill khi ctx hết hạn/bị huỷ; trong trường hợp
//     đó trả về lỗi thoả errors.Is(err, ctx.Err()) (vd context.DeadlineExceeded).
//   - Lệnh exit != 0 => trả lỗi (giữ nguyên *exec.ExitError để ExitCode dùng được).
//
// Ví dụ:
//
//	RunCommand(ctx, "tr", []string{"a-z", "A-Z"}, "go") == "GO", nil
func RunCommand(ctx context.Context, name string, args []string, stdin string) (string, error) {
	// TODO: viết code ở đây
	return "", nil
}

// Bài 7 (khá) — NewLogger tạo *slog.Logger ghi JSON vào w, chỉ ghi log có mức >= level,
// và KHÔNG có trường "time" (để output ổn định — dùng HandlerOptions.ReplaceAttr).
//
//	NewLogger(&buf, slog.LevelInfo).Info("hi", "k", 1)
//	=> buf == `{"level":"INFO","msg":"hi","k":1}` + "\n"
func NewLogger(w io.Writer, level slog.Level) *slog.Logger {
	// TODO: viết code ở đây
	return nil
}

// ErrShutdownTimeout báo worker không dừng kịp trong thời gian grace.
var ErrShutdownTimeout = errors.New("shutdown timeout")

// Bài 8 (tổng hợp) — GracefulRun chạy worker trong goroutine với một context con và
// điều phối việc dừng:
//   - worker tự kết thúc trước => trả về đúng lỗi của worker (có thể nil).
//   - ctx cha bị huỷ HOẶC nhận được một tín hiệu từ sigs => huỷ context của worker,
//     rồi chờ worker kết thúc tối đa grace:
//   - kịp => trả nil nếu worker trả nil hoặc lỗi context.Canceled; ngược lại trả lỗi của worker.
//   - không kịp => trả ErrShutdownTimeout (không chờ worker nữa).
//
// Trong main thật: sigs lấy từ signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM).
// Phải chạy sạch với -race và không rò rỉ goroutine khi worker dừng kịp.
func GracefulRun(ctx context.Context, sigs <-chan os.Signal, grace time.Duration, worker func(ctx context.Context) error) error {
	// TODO: viết code ở đây
	return nil
}
