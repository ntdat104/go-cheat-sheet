//go:build solution

// Package mastery chứa bài tập chặng 15 — Mastery (lời giải).
package mastery

import (
	"fmt"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// structValue bỏ qua một lớp con trỏ và trả về (Value của struct, true) nếu hợp lệ.
func structValue(v any) (reflect.Value, bool) {
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return reflect.Value{}, false
		}
		rv = rv.Elem()
	}
	return rv, rv.Kind() == reflect.Struct
}

// Bài 1.
func JSONFieldNames(v any) []string {
	rv, ok := structValue(v)
	if !ok {
		return nil
	}
	t := rv.Type()
	names := []string{} // không nil để phân biệt "struct không field" với "không phải struct"
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		switch name {
		case "-":
			continue
		case "":
			name = f.Name
		}
		names = append(names, name)
	}
	return names
}

// Bài 2.
func SetField(ptr any, name string, value any) error {
	rv := reflect.ValueOf(ptr)
	if rv.Kind() != reflect.Pointer || rv.IsNil() || rv.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("SetField: cần con trỏ tới struct, nhận %T", ptr)
	}
	f := rv.Elem().FieldByName(name)
	if !f.IsValid() {
		return fmt.Errorf("SetField: không có field %q", name)
	}
	if !f.CanSet() {
		return fmt.Errorf("SetField: field %q không set được", name)
	}
	val := reflect.ValueOf(value)
	if !val.IsValid() || !val.Type().AssignableTo(f.Type()) {
		return fmt.Errorf("SetField: không gán được %T cho field %q kiểu %v", value, name, f.Type())
	}
	f.Set(val)
	return nil
}

// Bài 3.
func JoinWords(words []string, sep string) string {
	if len(words) == 0 {
		return ""
	}
	n := len(sep) * (len(words) - 1)
	for _, w := range words {
		n += len(w)
	}
	var b strings.Builder
	b.Grow(n) // một lần cấp phát duy nhất
	for i, w := range words {
		if i > 0 {
			b.WriteString(sep)
		}
		b.WriteString(w)
	}
	return b.String()
}

// alignUp làm tròn x lên bội số của a (a là luỹ thừa của 2).
func alignUp(x, a uintptr) uintptr { return (x + a - 1) &^ (a - 1) }

// Bài 4.
func StructSize(fields []FieldSpec) uintptr {
	var off, maxAlign uintptr = 0, 1
	for _, f := range fields {
		off = alignUp(off, f.Align) + f.Size
		maxAlign = max(maxAlign, f.Align)
	}
	return alignUp(off, maxAlign)
}

// Client là một HTTP client giả lập có cấu hình.
type Client struct {
	BaseURL string
	Retries int
	Timeout time.Duration
}

// ClientOption cấu hình Client.
type ClientOption func(*Client)

// Giá trị mặc định của NewClient.
const (
	DefaultBaseURL = "http://localhost"
	DefaultRetries = 3
	DefaultTimeout = 10 * time.Second
)

// FieldSpec mô tả một field: kích thước và alignment.
type FieldSpec struct {
	Name  string
	Size  uintptr
	Align uintptr
}

// Bài 5.
func WithBaseURL(u string) ClientOption {
	return func(c *Client) {
		if u != "" {
			c.BaseURL = u
		}
	}
}

func WithRetries(n int) ClientOption {
	return func(c *Client) {
		if n >= 0 {
			c.Retries = n
		}
	}
}

func WithTimeout(d time.Duration) ClientOption {
	return func(c *Client) {
		if d > 0 {
			c.Timeout = d
		}
	}
}

func NewClient(opts ...ClientOption) *Client {
	c := &Client{BaseURL: DefaultBaseURL, Retries: DefaultRetries, Timeout: DefaultTimeout}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	return c
}

// Bài 6. Mỗi worker ghi vào ô riêng partial[w] → không cần mutex, không race.
func ParallelSum(nums []int, workers int) int {
	if workers <= 0 {
		workers = runtime.GOMAXPROCS(0)
	}
	workers = max(1, min(workers, len(nums)))
	chunk := (len(nums) + workers - 1) / workers
	partial := make([]int, workers)
	var wg sync.WaitGroup
	for w := range workers {
		lo := min(w*chunk, len(nums))
		hi := min(lo+chunk, len(nums))
		wg.Go(func() {
			for _, x := range nums[lo:hi] {
				partial[w] += x
			}
		})
	}
	wg.Wait()
	total := 0
	for _, p := range partial {
		total += p
	}
	return total
}

// Bài 7.
func Validate(v any) []string {
	rv, ok := structValue(v)
	if !ok {
		return []string{"not a struct"}
	}
	t := rv.Type()
	var errs []string
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		tag, has := f.Tag.Lookup("validate")
		if !has || !f.IsExported() {
			continue
		}
		fv := rv.Field(i)
		for rule := range strings.SplitSeq(tag, ",") { // Go 1.24+ iterator
			name, arg, _ := strings.Cut(strings.TrimSpace(rule), "=")
			switch name {
			case "required":
				if fv.IsZero() {
					errs = append(errs, fmt.Sprintf("%s is required", f.Name))
				}
			case "min", "max":
				limit, err := strconv.ParseInt(arg, 10, 64)
				if err != nil {
					errs = append(errs, fmt.Sprintf("%s: bad rule %q", f.Name, rule))
					continue
				}
				val, ok := measure(fv)
				if !ok {
					continue
				}
				if name == "min" && val < limit {
					errs = append(errs, fmt.Sprintf("%s must be >= %d", f.Name, limit))
				}
				if name == "max" && val > limit {
					errs = append(errs, fmt.Sprintf("%s must be <= %d", f.Name, limit))
				}
			}
		}
	}
	// Trong code thật nên trả về error (vd errors.Join), ở đây dùng []string cho dễ test.
	return errs // nil nếu không có lỗi
}

// measure trả về giá trị số dùng để so sánh min/max: số nguyên → chính nó, string → độ dài.
func measure(v reflect.Value) (int64, bool) {
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int(), true
	case reflect.String:
		return int64(v.Len()), true
	}
	return 0, false
}
