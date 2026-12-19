package main

import (
	"errors"
	"flag"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

/* ======================= 1. t.Helper ======================= */

// assertEqual là helper dùng chung. t.Helper() đánh dấu hàm này là helper →
// khi fail, Go báo dòng của NGƯỜI GỌI (trong test), không phải dòng này.
// Generic (Go 1.18) để dùng với mọi kiểu comparable.
func assertEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestReverse(t *testing.T) {
	tests := []struct{ in, want string }{
		{"", ""},
		{"abc", "cba"},
		{"Xin chào", "oàhc niX"},
		{"🙂a", "a🙂"},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			assertEqual(t, Reverse(tt.in), tt.want)
		})
	}
}

/* ======================= 2. t.Parallel ======================= */

func TestSlugifyParallel(t *testing.T) {
	tests := map[string]struct{ in, want string }{
		"basic":  {"Hello World", "hello-world"},
		"punct":  {"a--b__c", "a-b-c"},
		"edges":  {"  !x! ", "x"},
		"empty":  {"", ""},
		"viet":   {"Xin Chào", "xin-chào"},
		"digits": {"Go 1.24", "go-1-24"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Subtest gọi t.Parallel() sẽ tạm dừng, chờ test cha chạy xong
			// vòng lặp rồi mới chạy song song với các subtest khác.
			// Go 1.22+: tt là biến riêng mỗi vòng → an toàn, không cần tt := tt.
			t.Parallel()
			assertEqual(t, Slugify(tt.in), tt.want)
		})
	}
}

/* ======================= 3. t.TempDir + t.Cleanup + testdata/ ======================= */

// writeFile là helper tạo file trong thư mục tạm của test.
func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", p, err) // Fatal: không có file thì test vô nghĩa
	}
	return p
}

func TestLoadConfig(t *testing.T) {
	// testdata/ là quy ước: go test chạy với thư mục hiện tại = thư mục package,
	// nên đường dẫn tương đối "testdata/..." luôn đúng.
	t.Run("from testdata", func(t *testing.T) {
		cfg, err := LoadConfig(filepath.Join("testdata", "valid.conf"))
		if err != nil {
			t.Fatal(err)
		}
		want := Config{Name: "demo-service", Port: 8080, Timeout: 1500 * time.Millisecond}
		assertEqual(t, cfg, want)
	})

	t.Run("from temp dir", func(t *testing.T) {
		dir := t.TempDir() // tự xoá sau test — không cần os.RemoveAll
		// Đăng ký dọn dẹp tuỳ ý (đóng DB, tắt server...). Ở đây chỉ log.
		t.Cleanup(func() { t.Log("cleanup: test xong, TempDir sắp bị xoá") })

		p := writeFile(t, dir, "app.conf", "name = tmp\nport = 1\n")
		cfg, err := LoadConfig(p)
		if err != nil {
			t.Fatal(err)
		}
		assertEqual(t, cfg.Name, "tmp")
	})

	t.Run("missing file", func(t *testing.T) {
		_, err := LoadConfig(filepath.Join(t.TempDir(), "nope.conf"))
		if !errors.Is(err, os.ErrNotExist) {
			t.Errorf("err = %v, want os.ErrNotExist", err)
		}
	})
}

func TestCleanupOrder(t *testing.T) {
	var order []string
	t.Run("inner", func(t *testing.T) {
		t.Cleanup(func() { order = append(order, "A") })
		t.Cleanup(func() { order = append(order, "B") })
	})
	// Subtest đã xong → cleanup của nó đã chạy, theo LIFO.
	assertEqual(t, strings.Join(order, ","), "B,A")
}

func TestParseConfigErrors(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr string // chuỗi con mong đợi
		wantIs  error  // nếu khác nil: kiểm tra errors.Is
	}{
		{"no equals", "name demo", "line 1: expected key=value", nil},
		{"bad port", "name=a\nport=abc", "line 2", nil},
		{"bad timeout", "name=a\ntimeout=5", "missing unit", nil},
		{"unknown key", "colour=red", `unknown key "colour"`, nil},
		{"missing name", "# chỉ có comment\nport=1", "", ErrMissingKey},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseConfig(strings.NewReader(tt.input))
			if err == nil {
				t.Fatal("muốn có lỗi, nhận nil")
			}
			if tt.wantIs != nil && !errors.Is(err, tt.wantIs) {
				t.Errorf("errors.Is(%v, %v) = false", err, tt.wantIs)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("err = %q, muốn chứa %q", err, tt.wantErr)
			}
		})
	}
}

/* ======================= 4. t.Setenv + t.Context ======================= */

func TestSetenvAndContext(t *testing.T) {
	// t.Setenv đặt biến môi trường và tự khôi phục sau test.
	// GOTCHA: không dùng được trong test có t.Parallel() (sẽ panic) vì env là toàn cục.
	t.Setenv("APP_MODE", "test")
	assertEqual(t, os.Getenv("APP_MODE"), "test")

	// t.Context (Go 1.24): truyền vào code cần ctx; bị hủy trước khi Cleanup chạy.
	ctx := t.Context()
	if ctx.Err() != nil {
		t.Fatal("ctx không được hủy khi test đang chạy")
	}
}

/* ======================= 5. Golden file ======================= */

// Cờ tuỳ biến cho test: go test -run Golden ./... -update
// (cờ đặt SAU danh sách package được chuyển cho binary test).
var update = flag.Bool("update", false, "ghi lại các file .golden")

func TestSlugifyGolden(t *testing.T) {
	input, err := os.ReadFile(filepath.Join("testdata", "titles.txt"))
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	for line := range strings.Lines(string(input)) { // strings.Lines: Go 1.24
		out.WriteString(Slugify(line) + "\n")
	}
	got := out.String()

	golden := filepath.Join("testdata", "slugify.golden")
	if *update {
		if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Log("đã cập nhật", golden)
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("đọc golden: %v (chạy lại với -update để tạo)", err)
	}
	if got != string(want) {
		t.Errorf("output khác golden file.\n--- got ---\n%s--- want ---\n%s", got, want)
	}
	// TIP: golden file hợp với output dài (HTML, JSON, báo cáo). Luôn review diff
	// của file .golden trong code review — -update chấp nhận MỌI thay đổi.
}

/* ======================= 6. httptest.NewRecorder ======================= */

func TestHealthHandler(t *testing.T) {
	h := HealthHandler("1.2.3")
	tests := []struct {
		name, method, target string
		wantCode             int
		wantBody             string
	}{
		{"basic", "GET", "/health", 200, `{"status":"ok"}`},
		{"verbose", "GET", "/health?verbose=1", 200, `{"status":"ok","version":"1.2.3"}`},
		{"wrong method", "POST", "/health", 405, "method not allowed\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.target, nil)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req) // gọi thẳng handler, không mạng, rất nhanh
			assertEqual(t, rec.Code, tt.wantCode)
			assertEqual(t, rec.Body.String(), tt.wantBody)
			if tt.wantCode == http.StatusOK {
				assertEqual(t, rec.Header().Get("Content-Type"), "application/json")
			}
		})
	}
}

/* ======================= 7. testing/synctest (Go 1.25) ======================= */

// debounce gọi fn sau khi im lặng d kể từ lần trigger cuối.
func debounce(d time.Duration, fn func()) (trigger func()) {
	var timer *time.Timer
	return func() {
		if timer != nil {
			timer.Stop()
		}
		timer = time.AfterFunc(d, fn)
	}
}

func TestDebounceSynctest(t *testing.T) {
	// Trong "bubble" của synctest, time dùng đồng hồ giả: Sleep 1 giờ cũng
	// xong ngay lập tức, và kết quả hoàn toàn xác định (không flaky).
	synctest.Test(t, func(t *testing.T) {
		// fn chạy trên goroutine của time.AfterFunc → dùng atomic để -race sạch.
		var calls atomic.Int32
		trigger := debounce(100*time.Millisecond, func() { calls.Add(1) })
		trigger()
		time.Sleep(50 * time.Millisecond)
		trigger() // reset bộ đếm
		time.Sleep(50 * time.Millisecond)
		synctest.Wait() // chờ mọi goroutine trong bubble đứng yên
		assertEqual(t, calls.Load(), 0)
		time.Sleep(60 * time.Millisecond)
		synctest.Wait()
		assertEqual(t, calls.Load(), 1)
	})
}
