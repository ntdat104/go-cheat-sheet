//go:build !solution

// Package testingex chứa bài tập chặng 14 — Testing.
//
// Chủ đề: viết hàm THUẦN (pure) và thiết kế "dễ test" (tiêm Clock, sleep,
// interface). Đọc exercises_test.go để xem cách bài được chấm: table-driven,
// subtest, fuzz seed, Example, fake/spy.
//
// Chấm bài:   go test ./exercises/14_testing/
// Lời giải:   go test -race -tags solution ./exercises/14_testing/
package testingex

import (
	"errors"
	"time"
)

// Bài 1 — Clamp giới hạn x trong đoạn [lo, hi]. Giả định lo <= hi.
//
//	Clamp(5, 0, 10) == 5;  Clamp(-3, 0, 10) == 0;  Clamp(42, 0, 10) == 10
func Clamp(x, lo, hi int) int {
	// TODO: viết code ở đây
	return 0
}

// Bài 2 — IsPalindrome báo s có phải palindrome không, BỎ QUA hoa/thường và
// mọi ký tự không phải chữ cái/chữ số (unicode.IsLetter, unicode.IsDigit).
// Làm việc theo rune (hỗ trợ tiếng Việt). Chuỗi rỗng là palindrome.
//
//	"A man, a plan, a canal: Panama" → true;  "Ô tô" → true;  "Bà" → false;  "aBa" → true
func IsPalindrome(s string) bool {
	// TODO: viết code ở đây
	return false
}

// ErrMalformed là lỗi gốc của ParseKV; mọi lỗi trả về phải errors.Is(err, ErrMalformed).
var ErrMalformed = errors.New("malformed input")

// Bài 3 — ParseKV phân tích chuỗi "k1=v1;k2=v2". Khoảng trắng quanh key/value
// bị bỏ. Đoạn rỗng (vd "a=1;;b=2" hoặc dấu ; ở cuối) được bỏ qua.
// Chuỗi rỗng → map rỗng (khác nil), err nil.
// Lỗi (bọc ErrMalformed bằng %w): đoạn không có "=", key rỗng, key trùng.
// Value được phép rỗng ("a=" → {"a": ""}).
func ParseKV(s string) (map[string]string, error) {
	// TODO: viết code ở đây
	return nil, nil
}

// Bài 4 — TopWords trả về n từ xuất hiện nhiều nhất trong text.
// Từ = dãy chữ cái/chữ số liên tiếp, so sánh không phân biệt hoa thường
// (trả về dạng chữ thường). Cùng tần suất → sắp theo thứ tự từ điển tăng dần.
// n <= 0 → slice rỗng; n lớn hơn số từ → trả tất cả.
//
//	TopWords("b a b c a b", 2) == []string{"b", "a"}
func TopWords(text string, n int) []string {
	// TODO: viết code ở đây
	return nil
}

// Clock trừu tượng hoá thời gian để test không phụ thuộc giờ thật.
type Clock interface {
	Now() time.Time
}

// Bài 5 — Greeting trả lời chào theo giờ của c.Now():
// 05:00–11:59 → "Good morning"; 12:00–17:59 → "Good afternoon";
// còn lại (18:00–04:59) → "Good evening".
func Greeting(c Clock) string {
	// TODO: viết code ở đây
	return ""
}

// Bài 6 — Retry gọi fn tối đa `attempts` lần (attempts < 1 coi như 1) tới khi
// fn trả nil. Giữa hai lần thử liên tiếp gọi sleep(d) với backoff luỹ thừa:
// base, 2*base, 4*base, ... KHÔNG sleep sau lần thử cuối.
// Thành công → nil. Hết lượt → trả lỗi của lần thử cuối (giữ được errors.Is).
//
// sleep được tiêm vào để test không phải chờ thật (truyền time.Sleep ở production).
func Retry(attempts int, base time.Duration, sleep func(time.Duration), fn func() error) error {
	// TODO: viết code ở đây
	return nil
}

// User là người dùng trong UserStore.
type User struct {
	ID   int
	Name string
	Nick string
}

// ErrNotFound được UserStore trả khi không có user.
var ErrNotFound = errors.New("not found")

// UserStore là dependency của DisplayName — test sẽ truyền vào một fake.
type UserStore interface {
	GetUser(id int) (User, error)
}

// Bài 7 — DisplayName trả tên hiển thị của user id:
//   - có Nick (khác rỗng) → Nick, ngược lại → Name;
//   - store trả lỗi errors.Is(err, ErrNotFound) → "Khách", nil;
//   - lỗi khác → "", lỗi được bọc (%w) kèm id, vd "display name 7: db down".
func DisplayName(store UserStore, id int) (string, error) {
	// TODO: viết code ở đây
	return "", nil
}

// Bài 8 (tổng hợp) — TTLCache là cache string→string với thời gian sống ttl,
// dùng Clock được tiêm vào (test sẽ "tua" đồng hồ giả). An toàn đồng thời.
//
//   - Set(k, v): lưu/ghi đè, hạn = clock.Now() + ttl.
//   - Get(k): trả (v, true) nếu còn hạn (Now() < hạn), ngược lại ("", false)
//     và xoá mục hết hạn.
//   - Len(): số mục CÒN HẠN.
type TTLCache struct {
	// TODO: thêm field
}

// NewTTLCache tạo cache rỗng.
func NewTTLCache(clock Clock, ttl time.Duration) *TTLCache {
	// TODO: viết code ở đây
	return &TTLCache{}
}

func (c *TTLCache) Set(key, value string) {
	// TODO: viết code ở đây
}

func (c *TTLCache) Get(key string) (string, bool) {
	// TODO: viết code ở đây
	return "", false
}

func (c *TTLCache) Len() int {
	// TODO: viết code ở đây
	return 0
}
