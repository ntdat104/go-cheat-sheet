package errs

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestDivide(t *testing.T) {
	tests := []struct {
		a, b    int
		want    int
		wantErr error
	}{
		{10, 2, 5, nil},
		{7, 2, 3, nil},
		{-9, 3, -3, nil},
		{1, 0, 0, ErrDivByZero},
		{0, 0, 0, ErrDivByZero},
	}
	for _, tc := range tests {
		t.Run(fmt.Sprintf("%d/%d", tc.a, tc.b), func(t *testing.T) {
			got, err := Divide(tc.a, tc.b)
			if got != tc.want || !errors.Is(err, tc.wantErr) || (tc.wantErr == nil && err != nil) {
				t.Errorf("Divide(%d, %d) = (%d, %v), muốn (%d, %v)", tc.a, tc.b, got, err, tc.want, tc.wantErr)
			}
		})
	}
}

func TestParseAge(t *testing.T) {
	tests := []struct {
		in      string
		want    int
		wantIs  error  // lỗi gốc phải tìm thấy bằng errors.Is
		wantMsg string // thông điệp đầy đủ (bỏ trống nếu không kiểm)
	}{
		{"30", 30, nil, ""},
		{"0", 0, nil, ""},
		{"150", 150, nil, ""},
		{"abc", 0, strconv.ErrSyntax, `parse age "abc": strconv.Atoi: parsing "abc": invalid syntax`},
		{"", 0, strconv.ErrSyntax, ""},
		{"99999999999999999999", 0, strconv.ErrRange, ""},
		{"-1", 0, ErrInvalidAge, `parse age "-1": invalid age`},
		{"151", 0, ErrInvalidAge, `parse age "151": invalid age`},
	}
	for _, tc := range tests {
		t.Run(tc.in, func(t *testing.T) {
			got, err := ParseAge(tc.in)
			if tc.wantIs == nil {
				if err != nil || got != tc.want {
					t.Errorf("ParseAge(%q) = (%d, %v), muốn (%d, nil)", tc.in, got, err, tc.want)
				}
				return
			}
			if !errors.Is(err, tc.wantIs) {
				t.Fatalf("ParseAge(%q) lỗi = %v; errors.Is(err, %v) phải true", tc.in, err, tc.wantIs)
			}
			if !strings.HasPrefix(err.Error(), fmt.Sprintf("parse age %q: ", tc.in)) {
				t.Errorf("thông điệp %q phải bắt đầu bằng %q", err.Error(), fmt.Sprintf("parse age %q: ", tc.in))
			}
			if tc.wantMsg != "" && err.Error() != tc.wantMsg {
				t.Errorf("thông điệp = %q, muốn %q", err.Error(), tc.wantMsg)
			}
		})
	}
}

func TestValidationError(t *testing.T) {
	ve := &ValidationError{Field: "email", Msg: "missing @"}
	if got := ve.Error(); got != "email: missing @" {
		t.Errorf("Error() = %q, muốn %q", got, "email: missing @")
	}
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"trực tiếp", ve, "email"},
		{"wrap 1 tầng", fmt.Errorf("signup: %w", ve), "email"},
		{"wrap 2 tầng", fmt.Errorf("api: %w", fmt.Errorf("signup: %w", &ValidationError{"age", "x"})), "age"},
		{"trong Join", errors.Join(io.EOF, &ValidationError{"name", "x"}), "name"},
		{"wrap bằng %v (mất chuỗi)", fmt.Errorf("signup: %v", ve), ""},
		{"lỗi khác", fs.ErrNotExist, ""},
		{"nil", nil, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := FieldOf(tc.err); got != tc.want {
				t.Errorf("FieldOf(%v) = %q, muốn %q", tc.err, got, tc.want)
			}
		})
	}
}

// fieldsOf trả về danh sách Field của các *ValidationError trong lỗi Join.
func fieldsOf(err error) []string {
	j, ok := err.(interface{ Unwrap() []error })
	if !ok {
		return nil
	}
	var out []string
	for _, e := range j.Unwrap() {
		var ve *ValidationError
		if errors.As(e, &ve) {
			out = append(out, ve.Field)
		}
	}
	return out
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name string
		u    User
		want []string
	}{
		{"hợp lệ", User{"An", "an@x.vn", 20}, nil},
		{"thiếu tên", User{"  ", "an@x.vn", 20}, []string{"name"}},
		{"email + tuổi", User{"An", "an.x.vn", -1}, []string{"email", "age"}},
		{"tất cả", User{"", "", 200}, []string{"name", "email", "age"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := Validate(tc.u)
			if tc.want == nil {
				if err != nil { // bẫy nil interface sẽ bị bắt ở đây
					t.Fatalf("Validate(%+v) = %v (%T), muốn nil", tc.u, err, err)
				}
				return
			}
			if err == nil {
				t.Fatalf("Validate(%+v) = nil, muốn lỗi %v", tc.u, tc.want)
			}
			if got := fieldsOf(err); !slices.Equal(got, tc.want) {
				t.Errorf("các field lỗi = %v, muốn %v (dùng errors.Join?)", got, tc.want)
			}
		})
	}
}

var errBoom = errors.New("boom")

func TestSafeCall(t *testing.T) {
	tests := []struct {
		name    string
		f       func()
		wantMsg string // "" => không lỗi
		wantIs  error
	}{
		{"không panic", func() {}, "", nil},
		{"panic string", func() { panic("oops") }, "panic: oops", nil},
		{"panic int", func() { panic(42) }, "panic: 42", nil},
		{"panic error", func() { panic(errBoom) }, "panic: boom", errBoom},
		{"runtime panic", func() {
			var m map[string]int
			m["a"] = 1
		}, "panic: assignment to entry in nil map", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := SafeCall(tc.f)
			if tc.wantMsg == "" {
				if err != nil {
					t.Errorf("SafeCall = %v, muốn nil", err)
				}
				return
			}
			if err == nil || err.Error() != tc.wantMsg {
				t.Fatalf("SafeCall = %v, muốn %q", err, tc.wantMsg)
			}
			if tc.wantIs != nil && !errors.Is(err, tc.wantIs) {
				t.Errorf("errors.Is(err, %v) phải true (dùng %%w)", tc.wantIs)
			}
		})
	}
}

// fakeCloser ghi lại thứ tự đóng vào log chung.
type fakeCloser struct {
	name string
	err  error
	log  *[]string
}

func (f *fakeCloser) Close() error {
	*f.log = append(*f.log, f.name)
	return f.err
}

func TestCloseAll(t *testing.T) {
	errA, errC := errors.New("close a"), errors.New("close c")
	var log []string
	a := &fakeCloser{"a", errA, &log}
	b := &fakeCloser{"b", nil, &log}
	c := &fakeCloser{"c", errC, &log}

	err := CloseAll(a, nil, b, c)
	if want := []string{"c", "b", "a"}; !slices.Equal(log, want) {
		t.Errorf("thứ tự đóng = %v, muốn %v", log, want)
	}
	if !errors.Is(err, errA) || !errors.Is(err, errC) {
		t.Errorf("CloseAll = %v, muốn chứa cả %v và %v", err, errA, errC)
	}
	if err != nil && err.Error() != "close c\nclose a" {
		t.Errorf("thông điệp = %q, muốn %q", err.Error(), "close c\nclose a")
	}

	log = nil
	if err := CloseAll(b); err != nil || len(log) != 1 {
		t.Errorf("CloseAll(b) = %v, log=%v; muốn nil, [b]", err, log)
	}
	if err := CloseAll(); err != nil {
		t.Errorf("CloseAll() = %v, muốn nil", err)
	}
}

// fakeWC là io.WriteCloser giả lập.
type fakeWC struct {
	strings.Builder
	writeErr, closeErr error
	short              bool
	closed             bool
}

func (f *fakeWC) Write(p []byte) (int, error) {
	if f.writeErr != nil {
		return 0, f.writeErr
	}
	if f.short && len(p) > 0 {
		p = p[:len(p)-1]
	}
	return f.Builder.Write(p)
}

func (f *fakeWC) Close() error { f.closed = true; return f.closeErr }

func TestWriteAndClose(t *testing.T) {
	errW, errC := errors.New("write failed"), errors.New("close failed")
	tests := []struct {
		name  string
		w     *fakeWC
		want  []error
		wantS string
	}{
		{"ok", &fakeWC{}, nil, "hello"},
		{"lỗi write", &fakeWC{writeErr: errW}, []error{errW}, ""},
		{"lỗi close", &fakeWC{closeErr: errC}, []error{errC}, "hello"},
		{"cả hai", &fakeWC{writeErr: errW, closeErr: errC}, []error{errW, errC}, ""},
		{"ghi thiếu", &fakeWC{short: true}, []error{io.ErrShortWrite}, "hell"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := WriteAndClose(tc.w, []byte("hello"))
			if !tc.w.closed {
				t.Error("writer chưa được Close")
			}
			if tc.w.String() != tc.wantS {
				t.Errorf("đã ghi %q, muốn %q", tc.w.String(), tc.wantS)
			}
			if tc.want == nil && err != nil {
				t.Errorf("err = %v, muốn nil", err)
			}
			for _, w := range tc.want {
				if !errors.Is(err, w) {
					t.Errorf("err = %v, phải chứa %v", err, w)
				}
			}
		})
	}
}

func TestRetry(t *testing.T) {
	errNet := errors.New("timeout")
	errPerm := errors.New("permission denied")

	// failN trả lỗi tạm thời n lần đầu, sau đó thành công.
	failN := func(n int, calls *int) func() error {
		return func() error {
			*calls++
			if *calls <= n {
				return fmt.Errorf("call: %w", &TemporaryError{errNet}) // bị wrap: phải dùng errors.As
			}
			return nil
		}
	}

	tests := []struct {
		name      string
		attempts  int
		op        func(calls *int) func() error
		wantCalls int
		wantN     int
		wantIs    error
		wantMsg   string
	}{
		{"thành công ngay", 3, func(c *int) func() error { return failN(0, c) }, 1, 1, nil, ""},
		{"thành công lần 3", 5, func(c *int) func() error { return failN(2, c) }, 3, 3, nil, ""},
		{"hết lượt", 3, func(c *int) func() error { return failN(10, c) }, 3, 3, errNet,
			"after 3 attempts: call: temporary: timeout"},
		{"lỗi vĩnh viễn dừng ngay", 5, func(c *int) func() error {
			return func() error { *c++; return errPerm }
		}, 1, 1, errPerm, "permission denied"},
		{"attempts=0 vẫn gọi 1 lần", 0, func(c *int) func() error { return failN(0, c) }, 1, 1, nil, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			n, err := Retry(tc.attempts, tc.op(&calls))
			if calls != tc.wantCalls || n != tc.wantN {
				t.Errorf("calls=%d n=%d, muốn calls=%d n=%d", calls, n, tc.wantCalls, tc.wantN)
			}
			if tc.wantIs == nil {
				if err != nil {
					t.Errorf("err = %v, muốn nil", err)
				}
				return
			}
			if !errors.Is(err, tc.wantIs) {
				t.Errorf("err = %v, errors.Is(err, %v) phải true", err, tc.wantIs)
			}
			if err != nil && err.Error() != tc.wantMsg {
				t.Errorf("thông điệp = %q, muốn %q", err.Error(), tc.wantMsg)
			}
		})
	}
}

func TestRunAll(t *testing.T) {
	errA := errors.New("a failed")
	errP := errors.New("panic value")
	tasks := []func() error{
		func() error { return nil },
		func() error { return errA },
		func() error { panic("kaboom") },
		func() error { return nil },
		func() error { panic(errP) },
	}
	n, err := RunAll(tasks)
	if n != 2 {
		t.Errorf("số task thành công = %d, muốn 2", n)
	}
	if err == nil {
		t.Fatal("err = nil, muốn lỗi gộp")
	}
	want := "task 1: a failed\ntask 2: panic: kaboom\ntask 4: panic: panic value"
	if err.Error() != want {
		t.Errorf("thông điệp =\n%s\nmuốn\n%s", err.Error(), want)
	}
	if !errors.Is(err, errA) || !errors.Is(err, errP) {
		t.Errorf("errors.Is phải tìm thấy cả errA và errP trong %v", err)
	}

	t.Run("tất cả thành công", func(t *testing.T) {
		n, err := RunAll([]func() error{func() error { return nil }})
		if n != 1 || err != nil {
			t.Errorf("RunAll = (%d, %v), muốn (1, nil)", n, err)
		}
	})
	t.Run("rỗng", func(t *testing.T) {
		n, err := RunAll(nil)
		if n != 0 || err != nil {
			t.Errorf("RunAll(nil) = (%d, %v), muốn (0, nil)", n, err)
		}
	})
}
