//go:build solution

// Package errs — LỜI GIẢI chặng 06. Chỉ xem sau khi đã tự làm!
package errs

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

/* ===================== Bài 1 ===================== */

var ErrDivByZero = errors.New("division by zero")

func Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, ErrDivByZero
	}
	return a / b, nil
}

/* ===================== Bài 2 ===================== */

var ErrInvalidAge = errors.New("invalid age")

func ParseAge(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("parse age %q: %w", s, err) // %w giữ chuỗi lỗi strconv
	}
	if n < 0 || n > 150 {
		return 0, fmt.Errorf("parse age %q: %w", s, ErrInvalidAge)
	}
	return n, nil
}

/* ===================== Bài 3 ===================== */

type ValidationError struct {
	Field string
	Msg   string
}

func (e *ValidationError) Error() string { return e.Field + ": " + e.Msg }

func FieldOf(err error) string {
	var ve *ValidationError // biến đích phải đúng kiểu đã trả về (*ValidationError)
	if errors.As(err, &ve) {
		return ve.Field
	}
	return ""
}

/* ===================== Bài 4 ===================== */

type User struct {
	Name  string
	Email string
	Age   int
}

func Validate(u User) error {
	var errs []error
	if strings.TrimSpace(u.Name) == "" {
		errs = append(errs, &ValidationError{Field: "name", Msg: "required"})
	}
	if !strings.Contains(u.Email, "@") {
		errs = append(errs, &ValidationError{Field: "email", Msg: "missing @"})
	}
	if u.Age < 0 || u.Age > 150 {
		errs = append(errs, &ValidationError{Field: "age", Msg: "out of range"})
	}
	// errors.Join trả về nil khi errs rỗng => tránh bẫy nil interface.
	return errors.Join(errs...)
}

/* ===================== Bài 5 ===================== */

func SafeCall(f func()) (err error) {
	defer func() {
		r := recover()
		if r == nil {
			return
		}
		if e, ok := r.(error); ok {
			err = fmt.Errorf("panic: %w", e)
			return
		}
		err = fmt.Errorf("panic: %v", r)
	}()
	f()
	return nil
}

/* ===================== Bài 6 ===================== */

func CloseAll(closers ...io.Closer) error {
	var errs []error
	for i := len(closers) - 1; i >= 0; i-- {
		if closers[i] == nil {
			continue
		}
		if err := closers[i].Close(); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func WriteAndClose(w io.WriteCloser, data []byte) (err error) {
	defer func() {
		// Close luôn chạy; lỗi Close được gộp vào err (named return).
		err = errors.Join(err, w.Close())
	}()
	n, err := w.Write(data)
	if err == nil && n < len(data) {
		err = io.ErrShortWrite
	}
	return err
}

/* ===================== Bài 7 ===================== */

type TemporaryError struct{ Err error }

func (e *TemporaryError) Error() string { return "temporary: " + e.Err.Error() }
func (e *TemporaryError) Unwrap() error { return e.Err }

func Retry(attempts int, op func() error) (int, error) {
	attempts = max(attempts, 1)
	var err error
	for i := 1; i <= attempts; i++ {
		err = op()
		if err == nil {
			return i, nil
		}
		var te *TemporaryError
		if !errors.As(err, &te) {
			return i, err // lỗi vĩnh viễn: không thử lại
		}
		// Thực tế: ngủ backoff (time.Sleep) tăng dần + jitter, và tôn trọng context.
	}
	return attempts, fmt.Errorf("after %d attempts: %w", attempts, err)
}

/* ===================== Bài 8 ===================== */

func RunAll(tasks []func() error) (int, error) {
	var errs []error
	ok := 0
	for i, task := range tasks {
		var taskErr error
		// SafeCall bắt panic; taskErr nhận lỗi trả về thông thường qua closure.
		if perr := SafeCall(func() { taskErr = task() }); perr != nil {
			taskErr = perr
		}
		if taskErr != nil {
			errs = append(errs, fmt.Errorf("task %d: %w", i, taskErr))
			continue
		}
		ok++
	}
	return ok, errors.Join(errs...)
}
