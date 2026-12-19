package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode"
)

// Reverse đảo ngược chuỗi theo RUNE (không theo byte) để không làm hỏng
// ký tự nhiều byte như "ệ". Đây là hàm kinh điển trong tutorial fuzzing của Go.
func Reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

// Slugify biến tiêu đề thành slug dùng trong URL:
// chữ thường, giữ chữ cái/chữ số, mọi thứ khác thành "-", gộp "-" liên tiếp,
// bỏ "-" ở hai đầu. Output được kiểm tra bằng golden file.
func Slugify(title string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(title) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			dash = false
			continue
		}
		if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.TrimSuffix(b.String(), "-")
}

// Config là cấu hình đơn giản dạng "key = value" từng dòng.
type Config struct {
	Name    string
	Port    int
	Timeout time.Duration
}

// ErrMissingKey báo thiếu khoá bắt buộc.
var ErrMissingKey = errors.New("missing required key")

// ParseConfig đọc cấu hình từ io.Reader — nhận io.Reader thay vì đường dẫn
// file giúp test dễ: truyền strings.NewReader là xong.
func ParseConfig(r io.Reader) (Config, error) {
	var c Config
	sc := bufio.NewScanner(r)
	line := 0
	for sc.Scan() {
		line++
		text := strings.TrimSpace(sc.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		k, v, ok := strings.Cut(text, "=")
		if !ok {
			return Config{}, fmt.Errorf("line %d: expected key=value", line)
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		var err error
		switch k {
		case "name":
			c.Name = v
		case "port":
			_, err = fmt.Sscanf(v, "%d", &c.Port)
		case "timeout":
			c.Timeout, err = time.ParseDuration(v)
		default:
			err = fmt.Errorf("unknown key %q", k)
		}
		if err != nil {
			return Config{}, fmt.Errorf("line %d: %w", line, err)
		}
	}
	if err := sc.Err(); err != nil {
		return Config{}, err
	}
	if c.Name == "" {
		return Config{}, fmt.Errorf("name: %w", ErrMissingKey)
	}
	return c, nil
}

// LoadConfig là lớp mỏng mở file rồi gọi ParseConfig.
func LoadConfig(path string) (Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return Config{}, err
	}
	defer f.Close()
	return ParseConfig(f)
}

// HealthHandler trả JSON trạng thái; ?verbose=1 thêm version.
func HealthHandler(version string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("verbose") == "1" {
			fmt.Fprintf(w, `{"status":"ok","version":%q}`, version)
			return
		}
		io.WriteString(w, `{"status":"ok"}`)
	})
}
