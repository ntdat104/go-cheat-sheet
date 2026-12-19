package cliapp

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestParseKV(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    map[string]string
		wantErr bool
	}{
		{"rỗng", nil, map[string]string{}, false},
		{"cơ bản", []string{"a=1", "b=2"}, map[string]string{"a": "1", "b": "2"}, false},
		{"value chứa =", []string{"token=x=y=="}, map[string]string{"token": "x=y=="}, false},
		{"value rỗng", []string{"k="}, map[string]string{"k": ""}, false},
		{"ghi đè", []string{"a=1", "a=2"}, map[string]string{"a": "2"}, false},
		{"thiếu =", []string{"a=1", "oops"}, nil, true},
		{"key rỗng", []string{"=v"}, nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseKV(tt.args)
			if tt.wantErr {
				if err == nil {
					t.Errorf("ParseKV(%q) muốn lỗi, nhận %v", tt.args, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("lỗi không mong muốn: %v", err)
			}
			if got == nil || !maps.Equal(got, tt.want) {
				t.Errorf("ParseKV(%q) = %v; muốn %v (map không nil)", tt.args, got, tt.want)
			}
		})
	}
}

func TestLoadConfig(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		want    Config
		wantErr bool
	}{
		{"mặc định", map[string]string{"APP_NAME": "api"}, Config{Name: "api", Port: 8080}, false},
		{"đầy đủ", map[string]string{"APP_NAME": "api", "APP_PORT": "9000", "APP_DEBUG": "true"}, Config{"api", 9000, true}, false},
		{"debug=0", map[string]string{"APP_NAME": "x", "APP_DEBUG": "0"}, Config{Name: "x", Port: 8080}, false},
		{"thiếu name", map[string]string{"APP_PORT": "1"}, Config{}, true},
		{"name rỗng", map[string]string{"APP_NAME": ""}, Config{}, true},
		{"port không phải số", map[string]string{"APP_NAME": "x", "APP_PORT": "abc"}, Config{}, true},
		{"port ngoài khoảng", map[string]string{"APP_NAME": "x", "APP_PORT": "70000"}, Config{}, true},
		{"debug sai", map[string]string{"APP_NAME": "x", "APP_DEBUG": "yes please"}, Config{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lookup := func(k string) (string, bool) { v, ok := tt.env[k]; return v, ok }
			got, err := LoadConfig(lookup)
			if tt.wantErr {
				if err == nil {
					t.Errorf("muốn lỗi, nhận %+v", got)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Errorf("LoadConfig = %+v, %v; muốn %+v, nil", got, err, tt.want)
			}
		})
	}
	t.Run("dùng với env thật qua t.Setenv", func(t *testing.T) {
		t.Setenv("APP_NAME", "từ-env") // tự khôi phục sau test
		t.Setenv("APP_PORT", "1234")
		got, err := LoadConfig(os.LookupEnv)
		if err != nil || got.Name != "từ-env" || got.Port != 1234 {
			t.Errorf("LoadConfig(os.LookupEnv) = %+v, %v", got, err)
		}
	})
}

func TestParseOptions(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    Options
		wantErr bool
	}{
		{"mặc định", nil, Options{Lines: 10, Output: "-"}, false},
		{"đầy đủ", []string{"-n", "5", "-v", "-o=out.txt", "a.txt", "b.txt"},
			Options{Lines: 5, Verbose: true, Output: "out.txt", Files: []string{"a.txt", "b.txt"}}, false},
		{"dừng parse ở positional", []string{"a.txt", "-v"},
			Options{Lines: 10, Output: "-", Files: []string{"a.txt", "-v"}}, false},
		{"--", []string{"-n=1", "--", "-x"}, Options{Lines: 1, Output: "-", Files: []string{"-x"}}, false},
		{"cờ lạ", []string{"-x"}, Options{}, true},
		{"sai kiểu", []string{"-n", "abc"}, Options{}, true},
		{"n âm", []string{"-n=-1"}, Options{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseOptions(tt.args)
			if tt.wantErr {
				if err == nil {
					t.Errorf("ParseOptions(%q) muốn lỗi, nhận %+v", tt.args, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("lỗi không mong muốn: %v", err)
			}
			if len(got.Files) == 0 && len(tt.want.Files) == 0 {
				got.Files, tt.want.Files = nil, nil // nil và rỗng coi như nhau
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParseOptions(%q) = %+v; muốn %+v", tt.args, got, tt.want)
			}
		})
	}
	t.Run("-h trả flag.ErrHelp", func(t *testing.T) {
		_, err := ParseOptions([]string{"-h"})
		if !errors.Is(err, flag.ErrHelp) {
			t.Errorf("err = %v; muốn flag.ErrHelp", err)
		}
	})
}

func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string
		wantStderr bool // stderr phải có nội dung
	}{
		{"greet mặc định", []string{"greet"}, 0, "Hello, World!\n", false},
		{"greet -name", []string{"greet", "-name", "Gopher"}, 0, "Hello, Gopher!\n", false},
		{"greet -upper", []string{"greet", "-name=go", "-upper"}, 0, "HELLO, GO!\n", false},
		{"sum", []string{"sum", "1", "2", "3"}, 0, "6\n", false},
		{"sum âm", []string{"sum", "10", "-4"}, 0, "6\n", false},
		{"sum rỗng", []string{"sum"}, 0, "0\n", false},
		{"sum sai", []string{"sum", "1", "x"}, 1, "", true},
		{"không subcommand", nil, 1, "", true},
		{"subcommand lạ", []string{"deploy"}, 1, "", true},
		{"cờ lạ", []string{"greet", "-wat"}, 2, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			code := Run(tt.args, &out, &errOut)
			if code != tt.wantCode {
				t.Errorf("Run(%q) exit = %d; muốn %d", tt.args, code, tt.wantCode)
			}
			if out.String() != tt.wantStdout {
				t.Errorf("stdout = %q; muốn %q", out.String(), tt.wantStdout)
			}
			if tt.wantStderr && errOut.Len() == 0 {
				t.Errorf("muốn thông báo lỗi trên stderr, nhưng stderr rỗng")
			}
		})
	}
}

func TestExitCode(t *testing.T) {
	// Tạo *exec.ExitError thật bằng cách chạy tiến trình thoát với mã 7.
	exitErr := exec.Command("sh", "-c", "exit 7").Run()
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"nil", nil, 0},
		{"lỗi thường", errors.New("boom"), 1},
		{"ErrUsage", ErrUsage, 2},
		{"ErrUsage bị wrap", fmt.Errorf("parse: %w", ErrUsage), 2},
		{"ExitError", exitErr, 7},
		{"ExitError bị wrap", fmt.Errorf("deploy: %w", exitErr), 7},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ExitCode(tt.err); got != tt.want {
				t.Errorf("ExitCode(%v) = %d; muốn %d", tt.err, got, tt.want)
			}
		})
	}
}

func TestRunCommand(t *testing.T) {
	t.Run("stdin -> stdout", func(t *testing.T) {
		got, err := RunCommand(context.Background(), "tr", []string{"a-z", "A-Z"}, "hello go")
		if err != nil || got != "HELLO GO" {
			t.Errorf("RunCommand(tr) = %q, %v; muốn %q, nil", got, err, "HELLO GO")
		}
	})
	t.Run("exit khác 0", func(t *testing.T) {
		_, err := RunCommand(context.Background(), "sh", []string{"-c", "exit 5"}, "")
		var ee *exec.ExitError
		if !errors.As(err, &ee) || ee.ExitCode() != 5 {
			t.Errorf("err = %v; muốn *exec.ExitError với code 5", err)
		}
	})
	t.Run("không tìm thấy lệnh", func(t *testing.T) {
		_, err := RunCommand(context.Background(), "lenh-khong-ton-tai-xyz", nil, "")
		if !errors.Is(err, exec.ErrNotFound) {
			t.Errorf("err = %v; muốn exec.ErrNotFound", err)
		}
	})
	t.Run("timeout", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()
		start := time.Now()
		_, err := RunCommand(ctx, "sleep", []string{"5"}, "")
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("err = %v; muốn errors.Is(err, context.DeadlineExceeded)", err)
		}
		if time.Since(start) > 3*time.Second {
			t.Errorf("RunCommand không dừng lệnh khi hết hạn (mất %v)", time.Since(start))
		}
	})
}

func TestNewLogger(t *testing.T) {
	var buf bytes.Buffer
	l := NewLogger(&buf, slog.LevelInfo)
	if l == nil {
		t.Fatal("NewLogger trả nil")
	}
	l.Debug("ẩn")
	l.Info("hi", "k", 1)
	l.With("svc", "api").Warn("chậm", slog.Group("http", "status", 503))
	want := `{"level":"INFO","msg":"hi","k":1}` + "\n" +
		`{"level":"WARN","msg":"chậm","svc":"api","http":{"status":503}}` + "\n"
	if buf.String() != want {
		t.Errorf("log =\n%s\nmuốn\n%s", buf.String(), want)
	}

	buf.Reset()
	NewLogger(&buf, slog.LevelDebug).Debug("hiện")
	if !strings.Contains(buf.String(), `"level":"DEBUG"`) {
		t.Errorf("level Debug phải ghi log debug, nhận %q", buf.String())
	}
}

func TestGracefulRun(t *testing.T) {
	// workerUntilCancel chạy cho tới khi ctx bị huỷ, rồi mất `cleanup` để dọn dẹp.
	workerUntilCancel := func(cleanup time.Duration, ret error) func(context.Context) error {
		return func(ctx context.Context) error {
			<-ctx.Done()
			time.Sleep(cleanup)
			if ret != nil {
				return ret
			}
			return ctx.Err()
		}
	}

	t.Run("worker tự kết thúc với lỗi", func(t *testing.T) {
		boom := errors.New("boom")
		err := GracefulRun(context.Background(), nil, time.Second, func(context.Context) error { return boom })
		if !errors.Is(err, boom) {
			t.Errorf("err = %v; muốn boom", err)
		}
	})
	t.Run("worker tự kết thúc ok", func(t *testing.T) {
		calls := 0
		err := GracefulRun(context.Background(), nil, time.Second, func(context.Context) error { calls++; return nil })
		if err != nil || calls != 1 {
			t.Errorf("err = %v, calls = %d; muốn nil, 1", err, calls)
		}
	})
	t.Run("nhận tín hiệu, dừng kịp", func(t *testing.T) {
		sigs := make(chan os.Signal, 1)
		sigs <- syscall.SIGTERM
		start := time.Now()
		err := GracefulRun(context.Background(), sigs, time.Second, workerUntilCancel(20*time.Millisecond, nil))
		if err != nil {
			t.Errorf("err = %v; muốn nil", err)
		}
		if d := time.Since(start); d < 20*time.Millisecond {
			t.Errorf("trả về sau %v — phải chờ worker dọn dẹp xong", d)
		}
	})
	t.Run("ctx cha bị huỷ", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		err := GracefulRun(ctx, nil, time.Second, workerUntilCancel(0, nil))
		if err != nil {
			t.Errorf("err = %v; muốn nil", err)
		}
	})
	t.Run("dừng kịp nhưng worker báo lỗi dọn dẹp", func(t *testing.T) {
		flush := errors.New("flush failed")
		sigs := make(chan os.Signal, 1)
		sigs <- syscall.SIGINT
		err := GracefulRun(context.Background(), sigs, time.Second, workerUntilCancel(0, flush))
		if !errors.Is(err, flush) {
			t.Errorf("err = %v; muốn flush failed", err)
		}
	})
	t.Run("quá grace => ErrShutdownTimeout", func(t *testing.T) {
		sigs := make(chan os.Signal, 1)
		sigs <- syscall.SIGTERM
		start := time.Now()
		err := GracefulRun(context.Background(), sigs, 50*time.Millisecond, workerUntilCancel(time.Second, nil))
		if !errors.Is(err, ErrShutdownTimeout) {
			t.Errorf("err = %v; muốn ErrShutdownTimeout", err)
		}
		if d := time.Since(start); d > 500*time.Millisecond {
			t.Errorf("chờ %v — không được chờ worker quá grace", d)
		}
	})
}
