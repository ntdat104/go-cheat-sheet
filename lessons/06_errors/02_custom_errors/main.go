// Bài 06.02 — Custom errors (kiểu lỗi tuỳ biến)
// Nguồn: https://gobyexample.com/custom-errors (mở rộng thêm)
// Chạy:  go run ./lessons/06_errors/02_custom_errors
//
// Mục tiêu:
//   - Tạo kiểu lỗi riêng bằng cách implement Error() string.
//   - Dùng errors.As để lấy kiểu lỗi cụ thể ra khỏi chuỗi wrap.
//   - Kiểu lỗi có Unwrap() để tham gia chuỗi lỗi; tuỳ biến Is() cho so khớp.
//   - Chọn giữa sentinel error, kiểu lỗi, và "behavior" interface.
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// Kiểu lỗi tuỳ biến thường có hậu tố "Error".
type argError struct {
	arg     int
	message string
}

// Có method Error() => argError (dạng pointer) implement interface error.
func (e *argError) Error() string {
	return fmt.Sprintf("%d - %s", e.arg, e.message)
}

func f(arg int) (int, error) {
	if arg == 42 {
		// Trả về lỗi tuỳ biến.
		return -1, &argError{arg, "can't work with it"}
	}
	return arg + 3, nil
}

/* ---------- Kiểu lỗi giàu thông tin + Unwrap ---------- */

// QueryError mang thêm dữ liệu (Query) và bọc lỗi gốc (Err).
type QueryError struct {
	Query string
	Err   error
}

func (e *QueryError) Error() string { return "query " + e.Query + ": " + e.Err.Error() }

// Unwrap cho phép errors.Is/As đi xuyên qua QueryError tới lỗi bên trong.
func (e *QueryError) Unwrap() error { return e.Err }

var ErrNotFound = errors.New("not found")

func findUser(id int) error {
	if id != 1 {
		return &QueryError{Query: fmt.Sprintf("SELECT * FROM users WHERE id=%d", id), Err: ErrNotFound}
	}
	return nil
}

/* ---------- Tuỳ biến Is ---------- */

// HTTPError so khớp theo Code thay vì theo con trỏ.
type HTTPError struct {
	Code int
	Msg  string
}

func (e HTTPError) Error() string { return fmt.Sprintf("http %d: %s", e.Code, e.Msg) }

// Is: errors.Is(err, HTTPError{Code: 404}) đúng với MỌI HTTPError có Code 404.
func (e HTTPError) Is(target error) bool {
	t, ok := target.(HTTPError)
	return ok && t.Code == e.Code
}

/* ---------- Behavior interface ---------- */

// Thay vì caller phụ thuộc vào KIỂU lỗi cụ thể, kiểm tra HÀNH VI: lỗi có tạm thời không?
type temporary interface{ Temporary() bool }

type timeoutError struct{}

func (timeoutError) Error() string   { return "timeout" }
func (timeoutError) Temporary() bool { return true }

func isTemporary(err error) bool {
	var t temporary
	return errors.As(err, &t) && t.Temporary() // errors.As cũng nhận con trỏ tới interface
}

func main() {
	/* ======================= 1. errors.As ======================= */
	fmt.Println("==== 1. errors.As ====")
	// errors.As là bản "nâng cao" của errors.Is: kiểm tra err (hoặc lỗi nào đó trong chuỗi)
	// có KIỂU khớp không, nếu có thì gán vào biến đích và trả về true.
	_, err := f(42)
	var ae *argError
	if errors.As(err, &ae) {
		fmt.Println(ae.arg)     // Output: 42
		fmt.Println(ae.message) // Output: can't work with it
	} else {
		fmt.Println("err doesn't match argError")
	}

	// Hoạt động xuyên qua wrap:
	wrapped := fmt.Errorf("handler: %w", err)
	var ae2 *argError
	fmt.Println(errors.As(wrapped, &ae2), ae2.arg) // Output: true 42

	// GOTCHA: đối số thứ 2 của errors.As phải là CON TRỎ tới biến có kiểu implement error
	// (hoặc interface). Viết errors.As(err, ae) (thiếu &) sẽ panic; `go vet` bắt được lỗi này.
	// GOTCHA: kiểu phải khớp CHÍNH XÁC: lỗi là *argError thì biến đích phải là *argError, không phải argError.

	// TIP: Go 1.26 bổ sung errors.AsType[E](err) (E, bool) — dạng generic gọn hơn, không cần
	// khai báo biến trước. Repo này đặt go 1.25 trong go.mod nên chỉ minh hoạ ở comment:
	//   if e, ok := errors.AsType[*argError](wrapped); ok { fmt.Println(e.message) }

	/* ======================= 2. Unwrap trong kiểu lỗi ======================= */
	fmt.Println("==== 2. Unwrap trong kiểu lỗi ====")
	err = findUser(7)
	fmt.Println(err)                         // Output: query SELECT * FROM users WHERE id=7: not found
	fmt.Println(errors.Is(err, ErrNotFound)) // Output: true  (nhờ Unwrap)
	var qe *QueryError
	if errors.As(err, &qe) {
		fmt.Println("query =", qe.Query) // Output: query = SELECT * FROM users WHERE id=7
	}

	// Stdlib: *fs.PathError có Op, Path, Err.
	_, err = os.Open("/khong/ton/tai.txt")
	var pe *fs.PathError
	if errors.As(err, &pe) {
		fmt.Println(pe.Op, pe.Path, errors.Is(pe.Err, fs.ErrNotExist)) // Output: open /khong/ton/tai.txt true
	}

	/* ======================= 3. Tuỳ biến Is ======================= */
	fmt.Println("==== 3. Tuỳ biến Is ====")
	err = fmt.Errorf("get /users: %w", HTTPError{Code: 404, Msg: "user missing"})
	fmt.Println(errors.Is(err, HTTPError{Code: 404})) // Output: true
	fmt.Println(errors.Is(err, HTTPError{Code: 500})) // Output: false

	/* ======================= 4. Behavior interface ======================= */
	fmt.Println("==== 4. Behavior interface ====")
	fmt.Println(isTemporary(fmt.Errorf("call api: %w", timeoutError{}))) // Output: true
	fmt.Println(isTemporary(ErrNotFound))                                // Output: false

	/* ======================= 5. Chọn cách nào? ======================= */
	fmt.Println("==== 5. Chọn cách nào? ====")
	// - Lỗi không cần dữ liệu thêm, caller cần phân biệt  => sentinel (ErrNotFound) + errors.Is.
	// - Lỗi cần mang dữ liệu (field, mã, đường dẫn)        => kiểu lỗi (*QueryError) + errors.As.
	// - Caller chỉ cần biết "loại hành vi" (retry được?)    => behavior interface.
	// - Caller không cần phân biệt                          => fmt.Errorf("...: %v", err) là đủ.
	// TIP: custom error thường dùng POINTER receiver và trả về &T{...}: so sánh/As nhất quán.
	// GOTCHA: bẫy nil interface (bài 04.04) đặc biệt hay gặp với custom error:
	//   func do() error { var e *argError; return e } // trả về error KHÁC nil!
	fmt.Println("sentinel | type | behavior") // Output: sentinel | type | behavior
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Thêm field Field string vào argError và in "field X: ..." trong Error().
//   2. Thử errors.As(err, ae) (thiếu &) và chạy `go vet` để xem cảnh báo.
//   3. Viết ValidationError chứa []string các lỗi và implement Error() nối bằng "; ".
