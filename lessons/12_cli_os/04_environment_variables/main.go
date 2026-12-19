// Bài 12.04 — Environment Variables (biến môi trường)
// Nguồn: https://gobyexample.com/environment-variables (mở rộng thêm)
// Chạy:  go run ./lessons/12_cli_os/04_environment_variables
// Hoặc:  BAR=2 go run ./lessons/12_cli_os/04_environment_variables
//
// Mục tiêu:
//   - Đọc/ghi biến môi trường: os.Getenv, os.Setenv, os.Unsetenv, os.Environ.
//   - Phân biệt "chưa đặt" và "đặt bằng rỗng" với os.LookupEnv.
//   - Nạp cấu hình kiểu 12-factor app: đọc env, parse kiểu, giá trị mặc định, báo lỗi rõ.
//   - Biết os.ExpandEnv, truyền env cho tiến trình con, và t.Setenv trong test.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Config là cấu hình ứng dụng nạp từ env.
type Config struct {
	Port    int
	Debug   bool
	Timeout time.Duration
	DBURL   string
}

// loadConfig đọc env qua hàm getenv được truyền vào (mặc định os.LookupEnv).
// Truyền hàm thay vì gọi os trực tiếp => test không cần sửa env thật.
func loadConfig(lookup func(string) (string, bool)) (Config, error) {
	cfg := Config{Port: 8080, Timeout: 5 * time.Second} // giá trị mặc định
	if v, ok := lookup("APP_PORT"); ok {
		p, err := strconv.Atoi(v)
		if err != nil || p < 1 || p > 65535 {
			return cfg, fmt.Errorf("APP_PORT không hợp lệ %q", v)
		}
		cfg.Port = p
	}
	if v, ok := lookup("APP_DEBUG"); ok {
		b, err := strconv.ParseBool(v) // chấp nhận 1,t,true,TRUE,0,f,false...
		if err != nil {
			return cfg, fmt.Errorf("APP_DEBUG không hợp lệ %q", v)
		}
		cfg.Debug = b
	}
	if v, ok := lookup("APP_TIMEOUT"); ok {
		d, err := time.ParseDuration(v)
		if err != nil {
			return cfg, fmt.Errorf("APP_TIMEOUT: %w", err)
		}
		cfg.Timeout = d
	}
	v, ok := lookup("APP_DB_URL")
	if !ok || v == "" {
		return cfg, fmt.Errorf("thiếu biến bắt buộc APP_DB_URL") // fail fast lúc khởi động
	}
	cfg.DBURL = v
	return cfg, nil
}

func main() {
	/* ======================= 1. Setenv / Getenv (bản gốc) ======================= */
	fmt.Println("==== 1. Setenv / Getenv ====")
	// Setenv đặt cặp key/value cho TIẾN TRÌNH HIỆN TẠI (và tiến trình con sinh sau đó).
	// Nó không thay đổi shell đã chạy chương trình này.
	os.Setenv("FOO", "1")
	fmt.Println("FOO:", os.Getenv("FOO")) // Output: FOO: 1
	// Biến chưa đặt => Getenv trả chuỗi rỗng.
	fmt.Println("BAR:", os.Getenv("BAR")) // Output (nếu chưa export BAR): BAR:

	/* ======================= 2. Liệt kê: os.Environ ======================= */
	fmt.Println("==== 2. os.Environ ====")
	// Environ trả []string dạng "KEY=value". Bản gốc in toàn bộ tên biến; ở đây chỉ
	// in vài biến để output gọn (và tránh lộ biến nhạy cảm của máy bạn).
	var keys []string
	for _, e := range os.Environ() {
		// strings.Cut tách tại dấu "=" ĐẦU TIÊN — value có thể chứa "=" (vd base64).
		k, _, _ := strings.Cut(e, "=")
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fmt.Println("có FOO?", contains(keys, "FOO"), "| có PATH?", contains(keys, "PATH")) // Output: có FOO? true | có PATH? true
	fmt.Println("tổng số biến > 0:", len(keys) > 0)                                     // Output: tổng số biến > 0: true

	/* ======================= 3. LookupEnv: rỗng vs chưa đặt ======================= */
	fmt.Println("==== 3. LookupEnv ====")
	os.Setenv("EMPTY", "")
	os.Unsetenv("MISSING")
	v1, ok1 := os.LookupEnv("EMPTY")
	v2, ok2 := os.LookupEnv("MISSING")
	fmt.Printf("EMPTY=%q ok=%v | MISSING=%q ok=%v\n", v1, ok1, v2, ok2)
	// Output: EMPTY="" ok=true | MISSING="" ok=false
	// GOTCHA: Getenv không phân biệt hai trường hợp này. Cần phân biệt (vd "" nghĩa là
	// "tắt tính năng") thì dùng LookupEnv.

	/* ======================= 4. ExpandEnv ======================= */
	fmt.Println("==== 4. ExpandEnv ====")
	os.Setenv("APP_HOME", "/opt/app")
	fmt.Println(os.ExpandEnv("config: $APP_HOME/conf/${FOO}.yaml")) // Output: config: /opt/app/conf/1.yaml
	// os.Expand với hàm tuỳ biến — ví dụ thay bằng map thay vì env thật:
	vars := map[string]string{"name": "Gopher"}
	fmt.Println(os.Expand("Xin chào $name!", func(k string) string { return vars[k] })) // Output: Xin chào Gopher!

	/* ======================= 5. Nạp cấu hình typed ======================= */
	fmt.Println("==== 5. Config từ env ====")
	fake := map[string]string{
		"APP_PORT":    "9000",
		"APP_DEBUG":   "true",
		"APP_TIMEOUT": "750ms",
		"APP_DB_URL":  "postgres://localhost/app",
	}
	lookup := func(k string) (string, bool) { v, ok := fake[k]; return v, ok }
	cfg, err := loadConfig(lookup)
	fmt.Printf("%+v %v\n", cfg, err)
	// Output: {Port:9000 Debug:true Timeout:750ms DBURL:postgres://localhost/app} <nil>

	fake["APP_PORT"] = "abc"
	_, err = loadConfig(lookup)
	fmt.Println(err) // Output: APP_PORT không hợp lệ "abc"

	delete(fake, "APP_PORT")
	delete(fake, "APP_DB_URL")
	_, err = loadConfig(lookup)
	fmt.Println(err) // Output: thiếu biến bắt buộc APP_DB_URL
	// Production: loadConfig(os.LookupEnv)

	/* ======================= 6. Env cho tiến trình con ======================= */
	fmt.Println("==== 6. Env cho process con ====")
	// Mặc định process con kế thừa env của cha. cmd.Env != nil => THAY THẾ toàn bộ.
	cmd := exec.Command("sh", "-c", `echo "GREETING=$GREETING FOO=$FOO"`)
	cmd.Env = append(os.Environ(), "GREETING=xin-chao") // kế thừa + thêm
	out, err := cmd.Output()
	if err == nil {
		fmt.Print(string(out)) // Output: GREETING=xin-chao FOO=1
	}
	cmd = exec.Command("sh", "-c", `echo "FOO=[$FOO]"`)
	cmd.Env = []string{"PATH=" + os.Getenv("PATH")} // chỉ PATH, không có FOO
	out, err = cmd.Output()
	if err == nil {
		fmt.Print(string(out)) // Output: FOO=[]
	}

	// TIP: Trong test dùng t.Setenv("KEY", "v") — tự khôi phục sau test (không dùng
	//      được với t.Parallel vì env là toàn cục của tiến trình).
	// GOTCHA: os.Setenv KHÔNG an toàn khi goroutine khác đang đọc env qua C code (cgo);
	//         hãy đặt env lúc khởi động, trước khi spawn goroutine.
	// GOTCHA: Không log toàn bộ os.Environ() ở production — dễ lộ token/password.
}

func contains(s []string, x string) bool {
	i := sort.SearchStrings(s, x)
	return i < len(s) && s[i] == x
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Chạy `BAR=2 go run ./lessons/12_cli_os/04_environment_variables` — dòng BAR đổi ra sao?
//   2. Thêm trường LogLevel (mặc định "info") với validate vào loadConfig.
//   3. Viết hàm mustEnv(key) panic với thông báo rõ ràng nếu biến không tồn tại.
