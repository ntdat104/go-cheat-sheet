//go:build !solution

// Package networking chứa bài tập chặng 13 — Networking (net/http).
//
// Chấm bài:   go test ./exercises/13_networking/
// Lời giải:   go test -race -tags solution ./exercises/13_networking/
//
// Lưu ý: các hàm trả về http.Handler trong đề được để sẵn một handler RỖNG
// (không làm gì) thay vì nil, để test fail từng case chứ không panic.
package networking

import (
	"context"
	"net/http"
	"time"
)

// Bài 1 — HelloHandler trả về handler trả lời "hello, <name>" với name lấy từ
// query ?name=. Không có name (hoặc rỗng) thì dùng "world".
// Content-Type phải là "text/plain; charset=utf-8", status 200.
//
//	GET /?name=Gopher  → "hello, Gopher"
//	GET /              → "hello, world"
func HelloHandler() http.Handler {
	// TODO: viết code ở đây
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
}

// Bài 2 — WriteJSON ghi v dưới dạng JSON với status cho trước, header
// Content-Type "application/json". Nếu v không encode được (vd chứa channel)
// thì trả 500 với body JSON {"error":"internal error"} và trả về lỗi encode.
//
// Gợi ý: json.Marshal TRƯỚC rồi mới WriteHeader, để còn đổi được status khi lỗi.
func WriteJSON(w http.ResponseWriter, status int, v any) error {
	// TODO: viết code ở đây
	return nil
}

// Bài 3 — UserRoutes trả về một ServeMux (Go 1.22 patterns) với:
//
//	GET  /users/{id}   → 200, body "user <id>"; id phải là số nguyên dương, nếu không → 400
//	DELETE /users/{id} → 204 không body (id không hợp lệ → 400)
//
// Method khác trên /users/{id} phải nhận 405 (ServeMux tự làm nếu bạn dùng pattern có method).
func UserRoutes() *http.ServeMux {
	// TODO: viết code ở đây
	return http.NewServeMux()
}

// Bài 4 — FetchText gửi GET tới url bằng client c, gắn ctx vào request.
// Trả về body dạng string khi status là 2xx. Status khác → trả lỗi có chứa
// mã status (vd "unexpected status 404"). Phải đóng body trong mọi trường hợp.
func FetchText(ctx context.Context, c *http.Client, url string) (string, error) {
	// TODO: viết code ở đây
	return "", nil
}

// Bài 5 — GetWithTimeout giống FetchText nhưng tự tạo giới hạn thời gian:
// nếu cả request (kể cả đọc body) vượt quá timeout thì trả lỗi.
// Dùng http.DefaultClient + context.WithTimeout (hoặc client riêng có Timeout).
func GetWithTimeout(url string, timeout time.Duration) (string, error) {
	// TODO: viết code ở đây
	return "", nil
}

// Middleware là kiểu chuẩn của middleware HTTP.
type Middleware func(http.Handler) http.Handler

// Bài 6 — Chain bọc h bằng các middleware sao cho mws[0] là lớp NGOÀI CÙNG:
// Chain(h, A, B) tương đương A(B(h)). Không có middleware → trả h.
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	// TODO: viết code ở đây
	return h
}

// Bài 7 — Recover là middleware bắt panic từ next và trả về status 500 với
// body "internal server error" (có thể kèm newline như http.Error).
// Request không panic thì đi qua bình thường.
func Recover(next http.Handler) http.Handler {
	// TODO: viết code ở đây
	return next
}

// Bài 8 (tổng hợp) — CounterAPI là một API đếm an toàn đồng thời.
//
//	POST /counters/{name}  → tăng counter `name` thêm 1, trả 200 JSON {"name":"<name>","value":<n>}
//	GET  /counters/{name}  → 200 JSON như trên; counter chưa tồn tại → 404 JSON {"error":"not found"}
//	GET  /counters         → 200 JSON object map tên → giá trị, vd {"a":2,"b":1} ({} nếu rỗng)
//
// Mọi response có Content-Type "application/json". Phải chạy sạch với -race
// khi nhiều request đến cùng lúc.
type CounterAPI struct {
	// TODO: thêm field (mutex, map...)
}

// NewCounterAPI tạo CounterAPI rỗng.
func NewCounterAPI() *CounterAPI {
	// TODO: viết code ở đây
	return &CounterAPI{}
}

// ServeHTTP làm CounterAPI thành một http.Handler.
func (c *CounterAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// TODO: viết code ở đây
}
