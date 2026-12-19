// Bài 13.03 — Context trong HTTP
// Nguồn: https://gobyexample.com/context (mở rộng thêm)
// Chạy:  go run ./lessons/13_networking/03_http_context
//
// Mục tiêu:
//   - Mỗi request có một context.Context (req.Context()) do net/http tạo ra.
//   - Context bị hủy khi client ngắt kết nối/hủy request → handler phải dừng việc.
//   - Truyền ctx xuống các hàm con (DB, gọi API khác) để hủy dây chuyền.
//   - Phân biệt ctx.Err(): context.Canceled vs context.DeadlineExceeded; context.Cause.
//   - Gắn giá trị request-scoped (request ID) bằng context.WithValue đúng cách.
//
// Bản gốc: handler chờ 10s, người học bấm Ctrl+C trên curl để hủy. Ở đây ta tự
// demo: client có Timeout ngắn (300ms) hơn thời gian handler làm việc (2s).
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"time"
)

// handlerDone báo cho main biết handler đã kết thúc hẳn, để output không bị
// chen ngang khi main in tiếp.
var handlerDone = make(chan struct{}, 10)

// hello — y hệt bản gốc, chỉ rút ngắn thời gian "làm việc" xuống 2s.
func hello(w http.ResponseWriter, req *http.Request) {
	// net/http tạo một context cho MỖI request, lấy qua req.Context().
	ctx := req.Context()
	fmt.Println("server: hello handler started")
	defer func() { handlerDone <- struct{}{} }()
	defer fmt.Println("server: hello handler ended")

	// Giả lập công việc tốn thời gian; đồng thời canh ctx.Done() để
	// dừng sớm khi không còn ai chờ kết quả.
	select {
	case <-time.After(2 * time.Second):
		fmt.Fprintf(w, "hello\n")
	case <-ctx.Done():
		// ctx.Err() giải thích vì sao Done() bị đóng.
		err := ctx.Err()
		fmt.Println("server:", err)
		internalError := http.StatusInternalServerError
		// Client đã bỏ đi nên chẳng ai đọc response này — nhưng ghi lỗi vẫn là
		// thói quen tốt (middleware log sẽ thấy status 500).
		http.Error(w, err.Error(), internalError)
	}
}

// slowQuery giả lập một truy vấn DB tôn trọng context — giống
// db.QueryContext(ctx, ...) trong database/sql.
func slowQuery(ctx context.Context, d time.Duration) (string, error) {
	select {
	case <-time.After(d):
		return "rows", nil
	case <-ctx.Done():
		return "", fmt.Errorf("slowQuery: %w", ctx.Err())
	}
}

// report — handler tự đặt deadline riêng cho phần việc bên dưới.
func report(w http.ResponseWriter, r *http.Request) {
	defer func() { handlerDone <- struct{}{} }()
	// TIP: context con thừa hưởng việc hủy của context cha (request) VÀ có
	// thêm deadline của riêng nó. Luôn defer cancel() để giải phóng timer.
	ctx, cancel := context.WithTimeoutCause(r.Context(), 100*time.Millisecond,
		errors.New("report quá 100ms"))
	defer cancel()

	_, err := slowQuery(ctx, time.Second)
	if errors.Is(err, context.DeadlineExceeded) {
		// context.Cause (Go 1.21) trả lý do chi tiết hơn ctx.Err().
		fmt.Println("server: report:", err, "| cause:", context.Cause(ctx))
		http.Error(w, "query timeout", http.StatusGatewayTimeout)
		return
	}
	fmt.Fprintln(w, "ok")
}

// ctxKey là kiểu riêng (unexported) để làm key cho WithValue.
// GOTCHA: đừng dùng string làm key — package khác có thể đụng trùng.
type ctxKey struct{}

// withRequestID là middleware gắn request ID vào context.
func withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = "generated-1"
		}
		ctx := context.WithValue(r.Context(), ctxKey{}, id)
		// r.WithContext tạo bản sao *Request với ctx mới (Request là bất biến về ý nghĩa).
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func requestID(ctx context.Context) string {
	id, _ := ctx.Value(ctxKey{}).(string)
	return id
}

func whoami(w http.ResponseWriter, r *http.Request) {
	defer func() { handlerDone <- struct{}{} }()
	fmt.Fprintf(w, "request id = %s", requestID(r.Context()))
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/hello", hello)
	mux.HandleFunc("/report", report)
	mux.Handle("/whoami", withRequestID(http.HandlerFunc(whoami)))
	srv := httptest.NewServer(mux) // server thật trên 127.0.0.1:<port>
	defer srv.Close()

	/* ======================= 1. Client hủy request (bản gốc) ======================= */
	fmt.Println("==== 1. Client timeout ngắn hơn handler ====")
	// Tương đương: curl localhost:8090/hello rồi Ctrl+C sau 300ms.
	client := &http.Client{Timeout: 300 * time.Millisecond}
	start := time.Now()
	_, err := client.Get(srv.URL + "/hello")
	fmt.Println("client: lỗi timeout?", err != nil)
	<-handlerDone // chờ handler in xong log của nó
	fmt.Println("tổng thời gian < 1s?", time.Since(start) < time.Second)
	// Output (ví dụ, thứ tự 2 dòng giữa có thể đảo):
	// server: hello handler started
	// client: lỗi timeout? true
	// server: context canceled
	// server: hello handler ended
	// tổng thời gian < 1s? true
	//
	// Lưu ý: phía SERVER thấy context.Canceled (kết nối bị đóng), còn phía
	// CLIENT thấy timeout/DeadlineExceeded. Hai context khác nhau!

	/* ======================= 2. Client hủy bằng context ======================= */
	fmt.Println("==== 2. Hủy bằng cancel() ====")
	ctx, cancel := context.WithCancel(context.Background())
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/hello", nil)
	go func() {
		time.Sleep(200 * time.Millisecond)
		cancel() // giống người dùng bấm "Hủy"
	}()
	_, err = http.DefaultClient.Do(req)
	fmt.Println("client:", errors.Is(err, context.Canceled))
	<-handlerDone
	// Output (ví dụ):
	// server: hello handler started
	// client: true
	// server: context canceled
	// server: hello handler ended

	/* ======================= 3. Deadline riêng trong handler ======================= */
	fmt.Println("==== 3. Deadline trong handler ====")
	resp, err := http.Get(srv.URL + "/report")
	if err != nil {
		panic(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	<-handlerDone
	fmt.Printf("client: %d %s", resp.StatusCode, b)
	// Output:
	// server: report: slowQuery: context deadline exceeded | cause: report quá 100ms
	// client: 504 query timeout

	/* ======================= 4. Giá trị request-scoped ======================= */
	fmt.Println("==== 4. context.WithValue ====")
	req2, _ := http.NewRequest(http.MethodGet, srv.URL+"/whoami", nil)
	req2.Header.Set("X-Request-ID", "abc-123")
	resp2, err := http.DefaultClient.Do(req2)
	if err != nil {
		panic(err)
	}
	b, _ = io.ReadAll(resp2.Body)
	resp2.Body.Close()
	<-handlerDone
	fmt.Println(string(b)) // Output: request id = abc-123

	/* ======================= 5. Việc chạy nền sau khi trả response ======================= */
	fmt.Println("==== 5. context.WithoutCancel ====")
	// GOTCHA: req.Context() bị hủy NGAY khi handler return. Nếu bạn spawn
	// goroutine dùng ctx đó (gửi email, ghi audit log...) nó sẽ bị hủy theo.
	// Go 1.21: context.WithoutCancel(ctx) giữ lại Value nhưng bỏ việc hủy.
	parent, cancelParent := context.WithCancel(context.WithValue(context.Background(), ctxKey{}, "req-9"))
	detached := context.WithoutCancel(parent)
	cancelParent()
	fmt.Println("parent:", parent.Err())                                           // Output: parent: context canceled
	fmt.Println("detached:", detached.Err(), "| id vẫn còn:", requestID(detached)) // Output: detached: <nil> | id vẫn còn: req-9

	// TIP: quy ước — ctx là tham số ĐẦU TIÊN, tên `ctx`; không lưu ctx trong struct.
	// TIP: WithValue chỉ cho dữ liệu request-scoped (request ID, user đã xác thực,
	// trace span) — KHÔNG dùng để truyền tham số tuỳ chọn cho hàm.
	// GOTCHA: http.Server.Shutdown KHÔNG hủy context của request đang chạy;
	// muốn vậy thì đặt BaseContext cho server và tự cancel context gốc đó.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Đổi client Timeout ở mục 1 thành 3s — handler chạy hết và trả "hello".
//   2. Viết middleware withTimeout(d) dùng context.WithTimeout cho mọi request.
//   3. Dùng context.AfterFunc (Go 1.21) để in "cleanup" khi request bị hủy.
