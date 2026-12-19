//go:build !solution

// Package mastery chứa bài tập chặng 15 — Mastery.
// Làm bài trong file này, chấm điểm: go test ./exercises/15_mastery/
// Xem lời giải:                     go test -tags solution ./exercises/15_mastery/
package mastery

import "time"

/* ============================================================================
Bài 1 (dễ) — JSONFieldNames  [reflection, struct tags]
============================================================================ */

// JSONFieldNames nhận một struct (hoặc con trỏ tới struct) và trả về danh sách
// tên JSON của các field EXPORTED theo đúng thứ tự khai báo:
//   - nếu có tag `json:"name,..."` thì dùng phần trước dấu phẩy;
//   - tag `json:"-"` → bỏ qua field;
//   - không có tag hoặc phần tên rỗng (`json:",omitempty"`) → dùng tên field.
//
// Nếu v không phải struct/con trỏ tới struct → trả về nil.
//
// Ví dụ: struct{ ID int `json:"id"`; Name string; secret int } → ["id", "Name"].
func JSONFieldNames(v any) []string {
	// TODO: viết code ở đây
	return nil
}

/* ============================================================================
Bài 2 (dễ) — SetField  [reflection, set qua pointer]
============================================================================ */

// SetField gán value vào field tên name của struct mà ptr trỏ tới.
// Trả về lỗi (khác nil) nếu:
//   - ptr không phải con trỏ khác nil tới struct;
//   - không có field tên name, hoặc field không set được (unexported);
//   - kiểu của value không gán được cho kiểu field (dùng AssignableTo).
//
// Ví dụ: SetField(&u, "Name", "An") → u.Name == "An", err == nil.
func SetField(ptr any, name string, value any) error {
	// TODO: viết code ở đây
	return nil
}

/* ============================================================================
Bài 3 (trung bình) — JoinWords  [strings.Builder, preallocate]
============================================================================ */

// JoinWords nối các từ bằng sep — giống strings.Join nhưng tự cài đặt bằng
// strings.Builder và Grow để CHỈ cấp phát tối đa 1 lần (test đo bằng
// testing.AllocsPerRun). Không được gọi strings.Join.
//
// Ví dụ: JoinWords([]string{"a","b","c"}, "-") → "a-b-c"; JoinWords(nil, ",") → "".
func JoinWords(words []string, sep string) string {
	// TODO: viết code ở đây
	return ""
}

/* ============================================================================
Bài 4 (trung bình) — StructSize  [alignment & padding]
============================================================================ */

// FieldSpec mô tả một field: kích thước và alignment (đơn vị byte, Align là luỹ thừa của 2).
type FieldSpec struct {
	Name  string
	Size  uintptr
	Align uintptr
}

// StructSize mô phỏng cách compiler Go bố trí struct trên 64-bit:
//   - mỗi field đặt ở offset nhỏ nhất >= offset hiện tại và chia hết cho Align của nó;
//   - alignment của cả struct = Align lớn nhất trong các field (struct rỗng: 1);
//   - kích thước cuối cùng làm tròn lên bội số của alignment struct.
//
// (Bỏ qua trường hợp đặc biệt field size 0 ở cuối struct.)
//
// Ví dụ: [bool(1,1), int64(8,8), bool(1,1)] → 24; [int64, bool, bool] → 16.
func StructSize(fields []FieldSpec) uintptr {
	// TODO: viết code ở đây
	return 0
}

/* ============================================================================
Bài 5 (trung bình) — Functional options
============================================================================ */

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

// WithBaseURL đặt BaseURL (chuỗi rỗng → giữ nguyên).
func WithBaseURL(u string) ClientOption {
	// TODO: viết code ở đây
	return func(*Client) {}
}

// WithRetries đặt số lần thử lại (n < 0 → giữ nguyên).
func WithRetries(n int) ClientOption {
	// TODO: viết code ở đây
	return func(*Client) {}
}

// WithTimeout đặt timeout (d <= 0 → giữ nguyên).
func WithTimeout(d time.Duration) ClientOption {
	// TODO: viết code ở đây
	return func(*Client) {}
}

// NewClient tạo *Client với giá trị mặc định rồi áp dụng lần lượt các option
// (option sau ghi đè option trước). Option nil bị bỏ qua.
func NewClient(opts ...ClientOption) *Client {
	// TODO: viết code ở đây
	return nil
}

/* ============================================================================
Bài 6 (khó) — ParallelSum  [goroutine, chia việc, -race]
============================================================================ */

// ParallelSum tính tổng nums bằng `workers` goroutine, mỗi goroutine cộng một
// đoạn liên tiếp của slice rồi gộp kết quả. workers <= 0 → dùng runtime.GOMAXPROCS(0).
// workers lớn hơn len(nums) vẫn phải đúng. Phải sạch với `go test -race`.
//
// Ví dụ: ParallelSum([]int{1,2,3,4,5}, 2) → 15.
func ParallelSum(nums []int, workers int) int {
	// TODO: viết code ở đây
	return 0
}

/* ============================================================================
Bài 7 (tổng hợp) — Validate  [reflection + tags + error style]
============================================================================ */

// Validate kiểm tra struct (hoặc con trỏ tới struct) theo tag `validate`:
//   - "required": field không được là zero value → lỗi "<Field> is required";
//   - "min=N"  : với kiểu int*: giá trị >= N; với string: độ dài (số byte) >= N
//     → lỗi "<Field> must be >= N";
//   - "max=N"  : tương tự, <= N → lỗi "<Field> must be <= N".
//
// Nhiều luật phân tách bằng dấu phẩy: `validate:"required,min=3"`.
// Field unexported bỏ qua. Trả về danh sách thông báo lỗi theo thứ tự field rồi
// thứ tự luật; hợp lệ → nil. v không phải struct → []string{"not a struct"}.
//
// Ví dụ: struct{ Name string `validate:"required,min=2"` }{Name: "A"} → ["Name must be >= 2"].
func Validate(v any) []string {
	// TODO: viết code ở đây
	return nil
}
