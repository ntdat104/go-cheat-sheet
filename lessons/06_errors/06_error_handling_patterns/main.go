// Bài 06.06 — Error handling patterns (mẫu xử lý lỗi thực tế)
// Nguồn: bổ sung
// Chạy:  go run ./lessons/06_errors/06_error_handling_patterns
//
// Mục tiêu:
//   - Gộp nhiều lỗi với errors.Join (Go 1.20+).
//   - Wrap lỗi với ngữ cảnh CÓ Ý NGHĨA; không vừa log vừa return.
//   - Phân biệt error vs panic; đóng tài nguyên và gộp lỗi Close.
//   - Các pattern: validate gom lỗi, errWriter (giảm lặp if err != nil), retry với lỗi tạm thời.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

/* ======================= errors.Join ======================= */

type User struct {
	Name  string
	Email string
	Age   int
}

var (
	ErrEmptyName = errors.New("name is empty")
	ErrBadEmail  = errors.New("email is invalid")
	ErrBadAge    = errors.New("age out of range")
)

// Validate gom TẤT CẢ lỗi thay vì dừng ở lỗi đầu tiên — UX tốt hơn cho form/API.
func (u User) Validate() error {
	var errs []error
	if strings.TrimSpace(u.Name) == "" {
		errs = append(errs, ErrEmptyName)
	}
	if !strings.Contains(u.Email, "@") {
		errs = append(errs, fmt.Errorf("%w: %q", ErrBadEmail, u.Email))
	}
	if u.Age < 0 || u.Age > 150 {
		errs = append(errs, fmt.Errorf("%w: %d", ErrBadAge, u.Age))
	}
	return errors.Join(errs...) // trả về nil nếu errs rỗng (hoặc toàn nil)
}

/* ======================= Wrap ngữ cảnh có ý nghĩa ======================= */

var ErrNotFound = errors.New("not found")

type repo struct{ data map[int]string }

func (r repo) get(id int) (string, error) {
	v, ok := r.data[id]
	if !ok {
		return "", ErrNotFound
	}
	return v, nil
}

// GetProfile thêm ngữ cảnh: ĐANG LÀM GÌ + với dữ liệu nào. Không lặp "failed to"/"error:".
func GetProfile(r repo, id int) (string, error) {
	name, err := r.get(id)
	if err != nil {
		return "", fmt.Errorf("get profile %d: %w", id, err)
	}
	return "Hồ sơ: " + name, nil
}

/* ======================= Đóng tài nguyên + gộp lỗi Close ======================= */

// CopyFile: lỗi Close của file ĐÍCH quan trọng (dữ liệu có thể chưa ghi xong).
func CopyFile(dst, src string) (err error) {
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("copy %s: %w", filepath.Base(src), err)
	}
	defer in.Close() // file đọc: lỗi Close không quan trọng

	out, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("copy to %s: %w", filepath.Base(dst), err)
	}
	defer func() {
		if cerr := out.Close(); cerr != nil {
			err = errors.Join(err, fmt.Errorf("close %s: %w", filepath.Base(dst), cerr))
		}
	}()

	if _, err = io.Copy(out, in); err != nil {
		return fmt.Errorf("copy data: %w", err)
	}
	return nil
}

/* ======================= errWriter: giảm lặp if err != nil ======================= */

// errWriter ghi nhớ lỗi ĐẦU TIÊN; các lần ghi sau thành no-op. (Trích "Errors are values" — Rob Pike.)
type errWriter struct {
	w   io.Writer
	err error
}

func (ew *errWriter) printf(format string, args ...any) {
	if ew.err != nil {
		return
	}
	_, ew.err = fmt.Fprintf(ew.w, format, args...)
}

// bufio.Writer / bufio.Scanner trong stdlib theo đúng pattern này: kiểm lỗi 1 lần ở cuối.
func writeReport(w io.Writer, items []string) error {
	ew := &errWriter{w: w}
	ew.printf("BÁO CÁO\n")
	for i, it := range items {
		ew.printf("%d. %s\n", i+1, it)
	}
	ew.printf("Tổng: %d\n", len(items))
	return ew.err
}

// failingWriter giả lập writer lỗi sau n byte.
type failingWriter struct{ n int }

func (f *failingWriter) Write(p []byte) (int, error) {
	if f.n <= 0 {
		return 0, errors.New("disk full")
	}
	f.n -= len(p)
	return len(p), nil
}

/* ======================= Retry với lỗi tạm thời ======================= */

type TemporaryError struct{ Err error }

func (e *TemporaryError) Error() string { return "temporary: " + e.Err.Error() }
func (e *TemporaryError) Unwrap() error { return e.Err }

func retry(attempts int, op func() error) error {
	var err error
	for i := range attempts {
		err = op()
		if err == nil {
			return nil
		}
		var te *TemporaryError
		if !errors.As(err, &te) {
			return err // lỗi vĩnh viễn: không retry
		}
		fmt.Printf("  lần %d lỗi tạm thời, thử lại\n", i+1)
		// thực tế: time.Sleep(backoff) với backoff tăng dần + jitter
	}
	return fmt.Errorf("after %d attempts: %w", attempts, err)
}

func main() {
	/* ======================= 1. errors.Join ======================= */
	fmt.Println("==== 1. errors.Join ====")
	err := User{Name: " ", Email: "abc", Age: 200}.Validate()
	fmt.Println(err)
	// Output:
	// name is empty
	// email is invalid: "abc"
	// age out of range: 200
	fmt.Println(errors.Is(err, ErrBadEmail), errors.Is(err, ErrBadAge)) // Output: true true
	fmt.Println(User{Name: "An", Email: "a@b.vn", Age: 20}.Validate())  // Output: <nil>

	// Lấy từng lỗi con: lỗi từ Join có method Unwrap() []error.
	if j, ok := err.(interface{ Unwrap() []error }); ok {
		fmt.Println(len(j.Unwrap())) // Output: 3
	}

	/* ======================= 2. Wrap ngữ cảnh có ý nghĩa ======================= */
	fmt.Println("==== 2. Wrap ngữ cảnh có ý nghĩa ====")
	r := repo{data: map[int]string{1: "Gopher"}}
	_, err = GetProfile(r, 42)
	fmt.Println(err) // Output: get profile 42: not found
	// TỐT : "get profile 42: query users: connection refused"   — đọc như stack trace ngắn.
	// XẤU : "failed to get profile: error: failed to query: error: connection refused".
	// GOTCHA: wrap MỘT lần mỗi tầng, mỗi tầng thêm thông tin MỚI (id, tên file...). Đừng lặp
	// thông tin mà lỗi bên trong đã có (vd os.Open đã ghi đường dẫn file trong lỗi).

	/* ======================= 3. Không vừa log vừa return ======================= */
	fmt.Println("==== 3. Không vừa log vừa return ====")
	// XẤU:
	//   if err != nil {
	//       log.Printf("get profile: %v", err)   // log ở đây...
	//       return err                            // ...và caller lại log tiếp => log trùng lặp, nhiễu
	//   }
	// TỐT: hoặc XỬ LÝ (log + không trả lỗi, vd fallback), hoặc TRẢ VỀ (wrap thêm ngữ cảnh).
	// Chỉ tầng trên cùng (main, HTTP handler) mới log lỗi.
	if _, err := GetProfile(r, 7); errors.Is(err, ErrNotFound) {
		fmt.Println("hiển thị trang 404") // Output: hiển thị trang 404
	}

	/* ======================= 4. Close và gộp lỗi Close ======================= */
	fmt.Println("==== 4. Close và gộp lỗi Close ====")
	dir, err := os.MkdirTemp("", "errpatterns")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer os.RemoveAll(dir)
	src := filepath.Join(dir, "a.txt")
	_ = os.WriteFile(src, []byte("dữ liệu"), 0o644)
	fmt.Println(CopyFile(filepath.Join(dir, "b.txt"), src)) // Output: <nil>
	err = CopyFile(filepath.Join(dir, "c.txt"), filepath.Join(dir, "missing.txt"))
	fmt.Println(errors.Is(err, os.ErrNotExist)) // Output: true

	/* ======================= 5. errWriter ======================= */
	fmt.Println("==== 5. errWriter ====")
	var sb strings.Builder
	fmt.Println(writeReport(&sb, []string{"a", "b"})) // Output: <nil>
	fmt.Print(sb.String())
	// Output:
	// BÁO CÁO
	// 1. a
	// 2. b
	// Tổng: 2
	fmt.Println(writeReport(&failingWriter{n: 15}, []string{"a", "b", "c"})) // Output: disk full

	bw := bufio.NewWriter(io.Discard)
	fmt.Fprintln(bw, "x")
	fmt.Println(bw.Flush()) // Output: <nil>   (bufio: kiểm lỗi một lần ở Flush)

	/* ======================= 6. Retry lỗi tạm thời ======================= */
	fmt.Println("==== 6. Retry lỗi tạm thời ====")
	calls := 0
	err = retry(5, func() error {
		calls++
		if calls < 3 {
			return &TemporaryError{errors.New("timeout")}
		}
		return nil
	})
	fmt.Println(err, calls)
	// Output:
	//   lần 1 lỗi tạm thời, thử lại
	//   lần 2 lỗi tạm thời, thử lại
	// <nil> 3
	err = retry(5, func() error { return ErrNotFound })
	fmt.Println(err) // Output: not found

	/* ======================= 7. Error hay panic? ======================= */
	fmt.Println("==== 7. Error hay panic? ====")
	// error : điều có thể xảy ra trong vận hành bình thường (I/O, input, mạng, không tìm thấy).
	// panic : bug của lập trình viên / invariant bị vi phạm / khởi tạo không thể tiếp tục.
	// Thư viện: gần như KHÔNG BAO GIỜ panic ra ngoài API (trừ MustXxx có tài liệu rõ).
	// TIP: lỗi là một phần của API — tài liệu hoá sentinel/kiểu lỗi mà hàm có thể trả về.
	// TIP: đừng so sánh err.Error() bằng chuỗi; dùng errors.Is/As.
	fmt.Println("error cho tình huống dự đoán được; panic cho bug") // Output: error cho tình huống dự đoán được; panic cho bug
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Thêm rule "Name dài tối đa 50 ký tự" vào Validate.
//   2. Cho retry nhận thêm func(attempt int) time.Duration làm backoff (không cần sleep thật).
//   3. Viết errWriter cho io.Writer và dùng nó trong một hàm ghi CSV đơn giản.
