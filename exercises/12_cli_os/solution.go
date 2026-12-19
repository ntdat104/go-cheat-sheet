//go:build solution

// Package cliapp — lời giải mẫu chặng 12. Chỉ xem sau khi đã tự làm!
package cliapp

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

func ParseKV(args []string) (map[string]string, error) {
	m := make(map[string]string, len(args))
	for _, a := range args {
		k, v, ok := strings.Cut(a, "=") // tách tại "=" đầu tiên
		if !ok || k == "" {
			return nil, fmt.Errorf("tham số %q không đúng dạng key=value", a)
		}
		m[k] = v
	}
	return m, nil
}

var ErrUsage = errors.New("usage error")

type Config struct {
	Name  string
	Port  int
	Debug bool
}

func LoadConfig(lookup func(key string) (string, bool)) (Config, error) {
	cfg := Config{Port: 8080}
	name, ok := lookup("APP_NAME")
	if !ok || name == "" {
		return Config{}, errors.New("thiếu biến bắt buộc APP_NAME")
	}
	cfg.Name = name
	if v, ok := lookup("APP_PORT"); ok {
		p, err := strconv.Atoi(v)
		if err != nil || p < 1 || p > 65535 {
			return Config{}, fmt.Errorf("APP_PORT không hợp lệ: %q", v)
		}
		cfg.Port = p
	}
	if v, ok := lookup("APP_DEBUG"); ok {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return Config{}, fmt.Errorf("APP_DEBUG không hợp lệ: %w", err)
		}
		cfg.Debug = b
	}
	return cfg, nil
}

type Options struct {
	Lines   int
	Verbose bool
	Output  string
	Files   []string
}

func ParseOptions(args []string) (Options, error) {
	var o Options
	fs := flag.NewFlagSet("head", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // thư viện không tự in ra stderr; người gọi quyết định
	fs.IntVar(&o.Lines, "n", 10, "số dòng")
	fs.BoolVar(&o.Verbose, "v", false, "verbose")
	fs.StringVar(&o.Output, "o", "-", "file output")
	if err := fs.Parse(args); err != nil {
		return Options{}, err // giữ nguyên flag.ErrHelp để người gọi nhận ra -h
	}
	if o.Lines < 0 {
		return Options{}, fmt.Errorf("-n phải >= 0, nhận %d", o.Lines)
	}
	o.Files = fs.Args()
	return o, nil
}

func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "cần subcommand: greet | sum")
		return 1
	}
	switch args[0] {
	case "greet":
		fs := flag.NewFlagSet("greet", flag.ContinueOnError)
		fs.SetOutput(stderr)
		name := fs.String("name", "World", "tên")
		upper := fs.Bool("upper", false, "in hoa")
		if err := fs.Parse(args[1:]); err != nil {
			return 2
		}
		msg := fmt.Sprintf("Hello, %s!", *name)
		if *upper {
			msg = strings.ToUpper(msg)
		}
		fmt.Fprintln(stdout, msg)
		return 0
	case "sum":
		total := 0
		for _, a := range args[1:] {
			n, err := strconv.Atoi(a)
			if err != nil {
				fmt.Fprintf(stderr, "sum: %q không phải số nguyên\n", a)
				return 1
			}
			total += n
		}
		fmt.Fprintln(stdout, total)
		return 0
	default:
		fmt.Fprintf(stderr, "subcommand lạ %q\n", args[0])
		return 1
	}
}

func ExitCode(err error) int {
	if err == nil {
		return 0
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode()
	}
	if errors.Is(err, ErrUsage) {
		return 2
	}
	return 1
}

func RunCommand(ctx context.Context, name string, args []string, stdin string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdin = strings.NewReader(stdin)
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	if ctxErr := ctx.Err(); ctxErr != nil && err != nil {
		// Lỗi gốc là "signal: killed" — khó hiểu; trả lỗi context kèm thông tin.
		return out.String(), fmt.Errorf("%s bị dừng: %w", name, ctxErr)
	}
	return out.String(), err
}

func NewLogger(w io.Writer, level slog.Level) *slog.Logger {
	opts := &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if len(groups) == 0 && a.Key == slog.TimeKey {
				return slog.Attr{} // attr rỗng => bị bỏ qua
			}
			return a
		},
	}
	return slog.New(slog.NewJSONHandler(w, opts))
}

var ErrShutdownTimeout = errors.New("shutdown timeout")

func GracefulRun(ctx context.Context, sigs <-chan os.Signal, grace time.Duration, worker func(ctx context.Context) error) error {
	wctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Buffer 1 để goroutine worker không bị kẹt (rò rỉ) nếu ta đã bỏ đi vì timeout.
	done := make(chan error, 1)
	go func() { done <- worker(wctx) }()

	select {
	case err := <-done: // worker tự kết thúc
		return err
	case <-sigs:
	case <-ctx.Done():
	}

	cancel() // yêu cầu worker dừng
	timer := time.NewTimer(grace)
	defer timer.Stop()
	select {
	case err := <-done:
		if err == nil || errors.Is(err, context.Canceled) {
			return nil
		}
		return err
	case <-timer.C:
		return ErrShutdownTimeout
	}
}
