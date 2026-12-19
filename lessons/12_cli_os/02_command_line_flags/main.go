// Bài 12.02 — Command-Line Flags (cờ dòng lệnh)
// Nguồn: https://gobyexample.com/command-line-flags (mở rộng thêm)
// Chạy:  go run ./lessons/12_cli_os/02_command_line_flags
// Hoặc:  go run ./lessons/12_cli_os/02_command_line_flags -word=opt -numb=7 -fork -svar=flag a1 a2 a3
// Build: go build -o flags ./lessons/12_cli_os/02_command_line_flags && ./flags -h
//
// Mục tiêu:
//   - Khai báo cờ với flag.String/Int/Bool (trả con trỏ) và flag.StringVar (gán vào biến).
//   - Hiểu cú pháp cờ của Go (-x, --x, -x=v, -x v), positional args (flag.Args) và "--".
//   - Dùng flag.NewFlagSet để parse một slice tuỳ ý (test được, không dính os.Args).
//   - Mở rộng: Duration, flag.Func, flag.Value tuỳ biến, Usage, ErrHelp, fallback env var.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// sampleArgs giống lệnh mẫu trong bản gốc gobyexample.
var sampleArgs = []string{"-word=opt", "-numb=7", "-fork", "-svar=flag", "a1", "a2", "a3"}

// listFlag là flag.Value tuỳ biến: cho phép lặp cờ nhiều lần (-tag a -tag b).
type listFlag []string

func (l *listFlag) String() string     { return strings.Join(*l, ",") }
func (l *listFlag) Set(v string) error { *l = append(*l, v); return nil }

// config gom toàn bộ cấu hình — tách parse khỏi main để test.
type config struct {
	word    string
	numb    int
	fork    bool
	svar    string
	timeout time.Duration
	tags    listFlag
	level   string
	tail    []string
}

// parseFlags parse args (không gồm tên chương trình) vào config.
// Dùng FlagSet riêng thay vì flag.CommandLine toàn cục => gọi được nhiều lần, test được.
func parseFlags(args []string, out io.Writer) (*config, error) {
	cfg := &config{}
	fs := flag.NewFlagSet("flags", flag.ContinueOnError) // trả lỗi thay vì os.Exit
	fs.SetOutput(out)

	/* ---- Bản gốc: String/Int/Bool trả về CON TRỎ ---- */
	wordPtr := fs.String("word", "foo", "a string")
	numbPtr := fs.Int("numb", 42, "an int")
	forkPtr := fs.Bool("fork", false, "a bool")
	// ...hoặc dùng *Var để gán vào biến có sẵn.
	fs.StringVar(&cfg.svar, "svar", "bar", "a string var")

	/* ---- Mở rộng ---- */
	fs.DurationVar(&cfg.timeout, "timeout", 5*time.Second, "thời gian chờ (vd 500ms, 2m)")
	fs.Var(&cfg.tags, "tag", "thêm tag (lặp lại được)")
	cfg.level = "info"
	// flag.Func (Go 1.16+): validate ngay khi parse.
	fs.Func("level", "log level: debug|info|warn|error (mặc định info)", func(s string) error {
		switch s {
		case "debug", "info", "warn", "error":
			cfg.level = s
			return nil
		}
		return fmt.Errorf("level không hợp lệ %q", s)
	})

	// Usage tuỳ biến: in khi -h/-help hoặc khi parse lỗi.
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "Cách dùng: flags [tuỳ chọn] [args...]\n")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	cfg.word, cfg.numb, cfg.fork = *wordPtr, *numbPtr, *forkPtr
	cfg.tail = fs.Args() // các tham số còn lại sau cờ (positional)
	return cfg, nil
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Println("(không có tham số => dùng mẫu:", strings.Join(sampleArgs, " "), ")")
		fmt.Println("Thử: go run ./lessons/12_cli_os/02_command_line_flags -h")
		args = sampleArgs
	}

	/* ======================= 1. Parse cờ (bản gốc) ======================= */
	fmt.Println("==== 1. Kết quả parse ====")
	cfg, err := parseFlags(args, os.Stderr)
	if errors.Is(err, flag.ErrHelp) {
		os.Exit(0) // người dùng gõ -h: Usage đã được in, thoát bình thường
	}
	if err != nil {
		os.Exit(2) // quy ước: 2 = dùng sai cú pháp (giống flag.ExitOnError)
	}
	fmt.Println("word:", cfg.word) // Output: word: opt
	fmt.Println("numb:", cfg.numb) // Output: numb: 7
	fmt.Println("fork:", cfg.fork) // Output: fork: true
	fmt.Println("svar:", cfg.svar) // Output: svar: flag
	fmt.Println("tail:", cfg.tail) // Output: tail: [a1 a2 a3]
	// Cờ không truyền giữ giá trị mặc định:
	fmt.Println("timeout:", cfg.timeout, "level:", cfg.level) // Output: timeout: 5s level: info

	/* ======================= 2. Các biến thể cú pháp ======================= */
	fmt.Println("==== 2. Cú pháp ====")
	show := func(a ...string) {
		c, err := parseFlags(a, io.Discard)
		if err != nil {
			fmt.Printf("%-32s => lỗi: %v\n", fmt.Sprintf("%q", a), err)
			return
		}
		fmt.Printf("%-32s => word=%s numb=%d fork=%v tail=%v\n", fmt.Sprintf("%q", a), c.word, c.numb, c.fork, c.tail)
	}
	show("--word", "x", "-numb=3")   // "-" hay "--" như nhau; "-x v" hay "-x=v" như nhau
	show("-fork=false", "-word=y")   // bool phải dùng dạng -flag=false
	show("a1", "-word=z")            // GOTCHA: gặp positional đầu tiên là DỪNG parse cờ
	show("-word=w", "--", "-numb=1") // "--" kết thúc phần cờ, phần sau là positional
	show("-numb=abc")                // giá trị sai kiểu => lỗi
	show("-wat")                     // cờ không khai báo => lỗi
	// Output:
	// ["--word" "x" "-numb=3"]         => word=x numb=3 fork=false tail=[]
	// ["-fork=false" "-word=y"]        => word=y numb=42 fork=false tail=[]
	// ["a1" "-word=z"]                 => word=foo numb=42 fork=false tail=[a1 -word=z]
	// ["-word=w" "--" "-numb=1"]       => word=w numb=42 fork=false tail=[-numb=1]
	// ["-numb=abc"]                    => lỗi: invalid value "abc" for flag -numb: parse error
	// ["-wat"]                         => lỗi: flag provided but not defined: -wat
	// GOTCHA: `-fork false` KHÔNG đặt fork=false: "-fork" bật true, còn "false" thành positional.

	/* ======================= 3. Cờ nâng cao ======================= */
	fmt.Println("==== 3. Duration, Var, Func ====")
	c, _ := parseFlags([]string{"-timeout=1m30s", "-tag", "api", "-tag", "db", "-level=debug"}, io.Discard)
	fmt.Println(c.timeout, c.tags, c.level) // Output: 1m30s [api db] debug
	_, err = parseFlags([]string{"-level=loud"}, io.Discard)
	fmt.Println(err) // Output: invalid value "loud" for flag -level: level không hợp lệ "loud"

	/* ======================= 4. -h và Usage ======================= */
	fmt.Println("==== 4. -h ====")
	var help strings.Builder
	_, err = parseFlags([]string{"-h"}, &help)
	fmt.Println(errors.Is(err, flag.ErrHelp))                 // Output: true
	fmt.Println(strings.SplitN(help.String(), "\n", 2)[0])    // Output: Cách dùng: flags [tuỳ chọn] [args...]
	fmt.Println(strings.Contains(help.String(), "-numb int")) // Output: true

	/* ======================= 5. Ưu tiên: cờ > env > mặc định ======================= */
	fmt.Println("==== 5. Fallback env var ====")
	// Pattern phổ biến (12-factor app): mặc định lấy từ env, cờ ghi đè.
	os.Setenv("APP_WORD", "từ-env")
	defaultWord := envOr("APP_WORD", "foo")
	fs := flag.NewFlagSet("env", flag.ContinueOnError)
	w := fs.String("word", defaultWord, "word")
	_ = fs.Parse(nil)
	fmt.Println(*w) // Output: từ-env
	_ = fs.Parse([]string{"-word=từ-cờ"})
	fmt.Println(*w) // Output: từ-cờ

	// TIP: Cờ toàn cục flag.String(...) + flag.Parse() trong main là đủ cho tool nhỏ.
	//      Đừng gọi flag.Parse() trong init() hay trong package thư viện.
	// TIP: Cần cờ ngắn/dài kiểu GNU (-v/--verbose) hay subcommand phức tạp => thư viện
	//      bên ngoài như spf13/cobra, nhưng hiểu package flag trước đã.
}

// envOr trả giá trị env nếu có, ngược lại trả def.
func envOr(key, def string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return def
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Build binary rồi chạy `./flags -h` và `./flags -wat` — quan sát exit code (echo $?).
//   2. Thêm cờ -port kiểu int, validate trong khoảng 1..65535 bằng flag.Func.
//   3. Dùng fs.Visit để in ra CHỈ những cờ người dùng đã đặt.
