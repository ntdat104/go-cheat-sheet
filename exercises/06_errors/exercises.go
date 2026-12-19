//go:build !solution

// Package errs chứa bài tập chặng 06 — Errors, defer, panic, recover.
//
// Cách làm: sửa các hàm có "TODO" trong file này rồi chạy
//
//	go test ./exercises/06_errors/
//
// Lời giải mẫu: solution.go (go test -tags solution ./exercises/06_errors/).
package errs

import (
	"errors"
	"io"
)

/* ===================== Bài 1 (dễ) — Sentinel error ===================== */

// ErrDivByZero là sentinel error khi chia cho 0.
var ErrDivByZero = errors.New("division by zero")

// Divide trả về a / b (chia nguyên). b == 0 => (0, ErrDivByZero).
func Divide(a, b int) (int, error) {
	// TODO: viết code ở đây
	return 0, nil
}

/* ===================== Bài 2 (dễ) — Wrap với %w ===================== */

// ErrInvalidAge báo tuổi nằm ngoài [0, 150].
var ErrInvalidAge = errors.New("invalid age")

// ParseAge chuyển chuỗi thành tuổi.
//   - Không phải số nguyên (strconv.Atoi lỗi) => trả lỗi có thông điệp bắt đầu bằng
//     `parse age "<s>": ` và WRAP lỗi của strconv (errors.Is(err, strconv.ErrSyntax) == true).
//   - Ngoài [0, 150] => lỗi wrap ErrInvalidAge, thông điệp đúng dạng: `parse age "<s>": invalid age`.
//
// Ví dụ: ParseAge("abc") => err.Error() == `parse age "abc": strconv.Atoi: parsing "abc": invalid syntax`.
func ParseAge(s string) (int, error) {
	// TODO: viết code ở đây
	return 0, nil
}

/* ===================== Bài 3 (trung bình) — Custom error + errors.As ===================== */

// ValidationError mô tả lỗi của một field.
type ValidationError struct {
	Field string
	Msg   string
}

// Error trả về "<Field>: <Msg>", ví dụ "email: missing @".
func (e *ValidationError) Error() string {
	// TODO: viết code ở đây
	return ""
}

// FieldOf trả về Field của *ValidationError đầu tiên trong chuỗi lỗi err (kể cả khi đã bị
// wrap nhiều tầng), hoặc "" nếu không có. Gợi ý: errors.As.
func FieldOf(err error) string {
	// TODO: viết code ở đây
	return ""
}

/* ===================== Bài 4 (trung bình) — errors.Join ===================== */

// User là dữ liệu cần validate.
type User struct {
	Name  string
	Email string
	Age   int
}

// Validate kiểm tra TẤT CẢ quy tắc theo thứ tự dưới đây và gộp mọi lỗi bằng errors.Join.
// Mỗi lỗi là một *ValidationError:
//
//	Name rỗng (sau khi TrimSpace)  => {Field: "name",  Msg: "required"}
//	Email không chứa "@"           => {Field: "email", Msg: "missing @"}
//	Age < 0 hoặc > 150             => {Field: "age",   Msg: "out of range"}
//
// Không có lỗi => trả về nil (đúng nghĩa nil interface!).
func Validate(u User) error {
	// TODO: viết code ở đây
	return nil
}

/* ===================== Bài 5 (trung bình) — recover ===================== */

// SafeCall gọi f và chuyển panic (nếu có) thành error:
//   - f không panic => trả về nil.
//   - panic với giá trị là error => trả lỗi WRAP lỗi đó (errors.Is phải hoạt động),
//     thông điệp "panic: <err>".
//   - panic với giá trị khác => thông điệp "panic: <giá trị in bằng %v>".
func SafeCall(f func()) (err error) {
	// TODO: viết code ở đây
	return nil
}

/* ===================== Bài 6 (khó) — defer + gộp lỗi Close ===================== */

// CloseAll đóng mọi closer theo thứ tự NGƯỢC (LIFO, giống defer), KHÔNG dừng khi gặp lỗi,
// và trả về errors.Join của mọi lỗi Close (theo thứ tự đã đóng). Phần tử nil bị bỏ qua.
func CloseAll(closers ...io.Closer) error {
	// TODO: viết code ở đây
	return nil
}

// WriteAndClose ghi data vào w rồi LUÔN đóng w (dùng defer), kể cả khi Write lỗi.
// Trả về errors.Join(lỗi Write, lỗi Close) — gợi ý: named return + defer.
// Nếu Write ghi thiếu byte mà không báo lỗi thì trả io.ErrShortWrite.
func WriteAndClose(w io.WriteCloser, data []byte) (err error) {
	// TODO: viết code ở đây
	return nil
}

/* ===================== Bài 7 (khó) — Retry ===================== */

// TemporaryError đánh dấu lỗi có thể thử lại.
type TemporaryError struct{ Err error }

func (e *TemporaryError) Error() string { return "temporary: " + e.Err.Error() }
func (e *TemporaryError) Unwrap() error { return e.Err }

// Retry gọi op tối đa attempts lần (attempts < 1 coi như 1).
//   - op trả nil => trả (số lần đã gọi, nil).
//   - lỗi KHÔNG phải *TemporaryError (dùng errors.As, có thể bị wrap) => dừng ngay, trả (số lần, lỗi đó).
//   - hết lượt mà vẫn lỗi tạm thời => trả (attempts, lỗi wrap lỗi cuối) với thông điệp
//     "after <attempts> attempts: <lỗi cuối>".
func Retry(attempts int, op func() error) (int, error) {
	// TODO: viết code ở đây
	return 0, nil
}

/* ===================== Bài 8 (tổng hợp) ===================== */

// RunAll chạy lần lượt mọi task (không dừng khi có lỗi) và gộp lỗi bằng errors.Join:
//   - task trả lỗi err    => lỗi "task <i>: <err>" WRAP err (i bắt đầu từ 0).
//   - task panic với v    => lỗi "task <i>: panic: <v>" (nếu v là error thì cũng phải wrap v).
//   - task thành công     => không thêm gì.
//
// Trả về (số task thành công, lỗi gộp hoặc nil). Gợi ý: tái sử dụng SafeCall.
func RunAll(tasks []func() error) (int, error) {
	// TODO: viết code ở đây
	return 0, nil
}
