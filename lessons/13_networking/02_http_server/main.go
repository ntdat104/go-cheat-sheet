// Bài 13.02 — HTTP Server
// Nguồn: https://gobyexample.com/http-server (mở rộng thêm)
// Chạy:  go run ./lessons/13_networking/02_http_server
//
// Mục tiêu:
//   - Hiểu khái niệm handler: http.Handler interface và adapter http.HandlerFunc.
//   - Đăng ký route trên ServeMux (Go 1.22: pattern có method "GET /hello").
//   - Dùng http.ResponseWriter đúng thứ tự: Header() → WriteHeader() → Write().
//   - Tự start server trên 127.0.0.1:0, gửi request, rồi Shutdown gọn gàng.
//
// Bản thực tế (như gobyexample) gọi http.ListenAndServe(":8090", nil) — hàm này
// CHẠY MÃI (block) cho tới khi lỗi. Để bài học tự kết thúc, ta tách làm 2 bước:
// net.Listen (mở cổng) + srv.Serve(ln) trong goroutine, rồi srv.Shutdown(ctx).
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"time"
)

// hello — handler dạng hàm. Chữ ký (w http.ResponseWriter, req *http.Request)
// khớp với http.HandlerFunc nên dùng được làm handler.
func hello(w http.ResponseWriter, req *http.Request) {
	// ResponseWriter dùng để ghi response. Ở đây chỉ trả "hello\n".
	fmt.Fprintf(w, "hello\n")
}

// headers — đọc toàn bộ header của request và in lại vào response.
func headers(w http.ResponseWriter, req *http.Request) {
	// GOTCHA: req.Header là map → thứ tự duyệt NGẪU NHIÊN. Bản gốc duyệt
	// thẳng map; ở đây sort key (maps.Keys trả iterator, Go 1.23) để output ổn định.
	for _, name := range slices.Sorted(maps.Keys(req.Header)) {
		for _, h := range req.Header[name] {
			fmt.Fprintf(w, "%v: %v\n", name, h)
		}
	}
}

// greet minh hoạ path wildcard (Go 1.22) + query + status code tự đặt.
func greet(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name") // lấy {name} từ pattern "GET /greet/{name}"
	lang := r.URL.Query().Get("lang")
	msg := "Hello, " + name
	if lang == "vi" {
		msg = "Xin chào, " + name
	}
	// Thứ tự BẮT BUỘC: set header → WriteHeader(status) → Write(body).
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Lesson", "13.02")
	w.WriteHeader(http.StatusAccepted) // 202, chỉ để minh hoạ
	io.WriteString(w, msg)
}

// counter — handler dạng struct: bất kỳ type nào có method
// ServeHTTP(ResponseWriter, *Request) đều là http.Handler.
type counter struct{ n int }

func (c *counter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// GOTCHA: mỗi request chạy trên goroutine riêng → truy cập c.n đồng thời
	// là DATA RACE nếu có nhiều request song song. Ở đây request gửi tuần tự
	// nên tạm ổn; thực tế dùng sync.Mutex hoặc atomic.Int64.
	c.n++
	fmt.Fprintf(w, "visits=%d", c.n)
}

func main() {
	/* ======================= 1. Đăng ký route ======================= */
	fmt.Println("==== 1. Đăng ký route ====")
	// Bản gốc dùng http.HandleFunc → đăng ký vào DefaultServeMux (biến toàn cục).
	// TIP: nên tạo mux riêng — tránh package bên thứ ba (vd net/http/pprof)
	// lén đăng ký route vào DefaultServeMux.
	mux := http.NewServeMux()
	mux.HandleFunc("/hello", hello)     // không có method → nhận MỌI method
	mux.HandleFunc("/headers", headers) //
	mux.HandleFunc("GET /greet/{name}", greet)
	mux.Handle("GET /count", &counter{})
	fmt.Println("đã đăng ký 4 route")

	/* ======================= 2. Start server trên cổng ngẫu nhiên ======================= */
	fmt.Println("==== 2. Start server ====")
	// "127.0.0.1:0": cổng 0 = để OS chọn cổng trống. Chỉ nghe trên loopback
	// nên không lộ ra mạng ngoài.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	baseURL := "http://" + ln.Addr().String()
	fmt.Println("listening on 127.0.0.1:<port>")

	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second, // xem bài 13.05 vì sao cần
	}
	serveErr := make(chan error, 1)
	go func() {
		// Serve block tới khi listener đóng. Sau Shutdown nó trả ErrServerClosed.
		serveErr <- srv.Serve(ln)
	}()

	/* ======================= 3. Gửi vài request tới chính server ======================= */
	fmt.Println("==== 3. Gửi request ====")
	client := &http.Client{Timeout: 2 * time.Second}

	fmt.Print(get(client, baseURL+"/hello")) // Output: 200 hello

	req, _ := http.NewRequest(http.MethodGet, baseURL+"/headers", nil)
	req.Header.Set("User-Agent", "curl/8.7.1")
	req.Header.Set("Accept", "*/*")
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Print(string(b))
	// Output:
	// Accept: */*
	// Accept-Encoding: gzip
	// User-Agent: curl/8.7.1
	// (Accept-Encoding: gzip do Transport của Go tự thêm.)

	fmt.Println(get(client, baseURL+"/greet/Gopher?lang=vi")) // Output: 202 Xin chào, Gopher
	fmt.Println(get(client, baseURL+"/count"))                // Output: 200 visits=1
	fmt.Println(get(client, baseURL+"/count"))                // Output: 200 visits=2

	// Pattern có method: POST vào route "GET ..." → 405 tự động (Go 1.22+),
	// kèm header Allow: GET, HEAD.
	respPost, _ := client.Post(baseURL+"/count", "text/plain", nil)
	respPost.Body.Close()
	fmt.Println(respPost.StatusCode, respPost.Header.Get("Allow")) // Output: 405 GET, HEAD

	// Path không khớp route nào → 404.
	fmt.Print(get(client, baseURL+"/nope")) // Output: 404 404 page not found

	/* ======================= 4. Shutdown gọn gàng ======================= */
	fmt.Println("==== 4. Shutdown ====")
	// Shutdown: ngừng nhận kết nối mới, chờ các request đang chạy xong
	// (tối đa tới deadline của ctx), rồi đóng.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		fmt.Println("shutdown error:", err)
	}
	err = <-serveErr
	fmt.Println("Serve trả về ErrServerClosed?", errors.Is(err, http.ErrServerClosed)) // Output: Serve trả về ErrServerClosed? true

	// TIP: ErrServerClosed là "lỗi bình thường" sau Shutdown — đừng log nó là lỗi:
	//   if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) { log.Fatal(err) }

	/* ======================= 5. Bẫy thứ tự ghi response ======================= */
	fmt.Println("==== 5. Bẫy WriteHeader ====")
	// httptest.NewRecorder là ResponseWriter giả — test handler không cần mạng.
	rec := httptest.NewRecorder()
	wrongOrder := func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("oops"))              // Write đầu tiên ngầm gọi WriteHeader(200)
		w.WriteHeader(http.StatusNotFound)   // BỊ BỎ QUA (server thật log "superfluous WriteHeader")
		w.Header().Set("X-Too-Late", "true") // cũng quá muộn, header đã gửi
	}
	wrongOrder(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	fmt.Println(rec.Code, rec.Body.String()) // Output: 200 oops

	// GOTCHA: sau http.Error(...) hay WriteHeader lỗi, nhớ `return` — nếu không
	// handler sẽ tiếp tục ghi thêm body.
	// GOTCHA: handler panic → net/http recover, log lỗi và đóng connection
	// (client nhận lỗi EOF), server không chết. Muốn trả 500 đẹp → middleware recover (13.04).
}

// get gửi GET và trả về "status body".
func get(c *http.Client, url string) string {
	resp, err := c.Get(url)
	if err != nil {
		return "error: " + err.Error()
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return fmt.Sprintf("%d %s", resp.StatusCode, b)
}

// Phiên bản "thật" của bài gốc trông như sau (KHÔNG chạy ở đây vì block mãi):
//
//	func main() {
//		http.HandleFunc("/hello", hello)
//		http.HandleFunc("/headers", headers)
//		http.ListenAndServe(":8090", nil) // nil = dùng DefaultServeMux
//	}
//
// rồi ở terminal khác: curl localhost:8090/hello
//
// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Thêm route "GET /{$}" (chỉ khớp đúng "/") và route "/static/" (khớp mọi path con).
//   2. Sửa counter dùng atomic.Int64 rồi bắn 100 request song song, chạy với -race.
//   3. Thêm route "HEAD /hello" và kiểm tra: GET pattern đã tự nhận HEAD chưa?
