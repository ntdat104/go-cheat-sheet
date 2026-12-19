// Bài 13.05 — Middleware & cấu hình http.Server cho production
// Nguồn: bổ sung
// Chạy:  go run ./lessons/13_networking/05_middleware_and_server_config
//
// Mục tiêu:
//   - Hiểu sâu http.Handler (interface) và http.HandlerFunc (adapter kiểu hàm).
//   - Viết middleware dạng func(http.Handler) http.Handler và xâu chuỗi (chain).
//   - Biết các handler có sẵn: StripPrefix, TimeoutHandler, MaxBytesHandler.
//   - Cấu hình timeout của http.Server: ReadHeaderTimeout, ReadTimeout, WriteTimeout, IdleTimeout.
//   - Hiểu vì sao KHÔNG dùng http.ListenAndServe(addr, nil) mặc định ở production.
package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"time"
)

/* ======================= Handler & HandlerFunc ======================= */

// Định nghĩa trong net/http:
//
//	type Handler interface { ServeHTTP(ResponseWriter, *Request) }
//	type HandlerFunc func(ResponseWriter, *Request)
//	func (f HandlerFunc) ServeHTTP(w ResponseWriter, r *Request) { f(w, r) }
//
// HandlerFunc là "adapter": biến một HÀM thường thành một Handler, nhờ việc
// kiểu hàm cũng có thể có method. Đây là pattern rất Go.

// hitCounter — Handler dạng struct, an toàn đồng thời nhờ atomic.
type hitCounter struct{ hits atomic.Int64 }

func (h *hitCounter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "hit #%d", h.hits.Add(1))
}

/* ======================= Middleware ======================= */

// Middleware nhận handler "bên trong" và trả về handler mới bọc quanh nó.
type Middleware func(http.Handler) http.Handler

// trace in ra trước/sau khi gọi next — dùng để thấy thứ tự thực thi.
func trace(name string, out *strings.Builder) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(out, "%s:before ", name)
			next.ServeHTTP(w, r)
			fmt.Fprintf(out, "%s:after ", name)
		})
	}
}

// Chain áp dụng middleware sao cho mws[0] là lớp NGOÀI CÙNG:
// Chain(h, A, B, C) == A(B(C(h))). Request đi A→B→C→h, response đi ngược lại.
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

// requireToken — middleware "chặn": không gọi next nếu không hợp lệ.
func requireToken(token string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer "+token {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return // dừng chuỗi ở đây
			}
			next.ServeHTTP(w, r)
		})
	}
}

// securityHeaders — middleware "trang trí" response.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Phải set TRƯỚC khi next ghi body.
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		next.ServeHTTP(w, r)
	})
}

func serve(h http.Handler, method, target string, hdr map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, nil)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func main() {
	/* ======================= 1. Handler vs HandlerFunc ======================= */
	fmt.Println("==== 1. Handler vs HandlerFunc ====")
	var h1 http.Handler = &hitCounter{}
	var h2 http.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "from a func")
	})
	serve(h1, "GET", "/", nil)
	fmt.Println(serve(h1, "GET", "/", nil).Body.String()) // Output: hit #2
	fmt.Println(serve(h2, "GET", "/", nil).Body.String()) // Output: from a func

	/* ======================= 2. Thứ tự chain middleware ======================= */
	fmt.Println("==== 2. Chain ====")
	var order strings.Builder
	final := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		order.WriteString("HANDLER ")
	})
	chained := Chain(final, trace("A", &order), trace("B", &order), trace("C", &order))
	serve(chained, "GET", "/", nil)
	fmt.Println(order.String()) // Output: A:before B:before C:before HANDLER C:after B:after A:after
	// Hình dung như củ hành: request đi từ lớp ngoài vào lõi, rồi quay ra.

	/* ======================= 3. Middleware chặn & trang trí ======================= */
	fmt.Println("==== 3. Auth + headers ====")
	secret := Chain(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "secret data")
	}), securityHeaders, requireToken("s3cr3t"))

	rec := serve(secret, "GET", "/", nil)
	fmt.Println(rec.Code, strings.TrimSpace(rec.Body.String()), rec.Header().Get("X-Frame-Options")) // Output: 401 unauthorized DENY
	rec = serve(secret, "GET", "/", map[string]string{"Authorization": "Bearer s3cr3t"})
	fmt.Println(rec.Code, rec.Body.String()) // Output: 200 secret data
	// GOTCHA: thứ tự quan trọng! Nếu đặt requireToken ngoài securityHeaders thì
	// response 401 sẽ KHÔNG có security header.

	/* ======================= 4. Handler có sẵn của net/http ======================= */
	fmt.Println("==== 4. Handler có sẵn ====")
	// StripPrefix: bỏ tiền tố path trước khi chuyển cho handler bên trong.
	echoPath := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, r.URL.Path)
	})
	fmt.Println(serve(http.StripPrefix("/api/v1", echoPath), "GET", "/api/v1/users", nil).Body.String()) // Output: /users

	// TimeoutHandler: handler chạy quá d → trả 503 với message cho trước.
	slow := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(time.Second):
			io.WriteString(w, "done")
		case <-r.Context().Done(): // TimeoutHandler hủy ctx khi hết giờ
		}
	})
	rec = serve(http.TimeoutHandler(slow, 50*time.Millisecond, "too slow"), "GET", "/", nil)
	fmt.Println(rec.Code, rec.Body.String()) // Output: 503 too slow

	// MaxBytesHandler: giới hạn kích thước body request (đọc quá → lỗi).
	readAll := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
			return
		}
		io.WriteString(w, "ok")
	})
	req := httptest.NewRequest("POST", "/", strings.NewReader(strings.Repeat("x", 100)))
	rec = httptest.NewRecorder()
	http.MaxBytesHandler(readAll, 10).ServeHTTP(rec, req)
	fmt.Println(rec.Code, strings.TrimSpace(rec.Body.String())) // Output: 413 http: request body too large

	/* ======================= 5. Timeout của http.Server ======================= */
	fmt.Println("==== 5. Server timeouts ====")
	// Các mốc thời gian của một kết nối:
	//
	//   accept ─┬─ đọc header ─┬─ đọc body ─┬─ handler + ghi response ─┬─ chờ request kế (keep-alive)
	//           │← ReadHeaderTimeout →│     │                          │
	//           │←────── ReadTimeout ──────→│                          │
	//           │              │←──────── WriteTimeout ───────────────→│
	//                                                                  │← IdleTimeout →│
	//
	// - ReadHeaderTimeout: chống Slowloris (client gửi header nhỏ giọt để giữ kết nối).
	// - ReadTimeout: cả header + body. Cẩn thận với upload lớn.
	// - WriteTimeout: tính từ lúc đọc xong header tới lúc ghi xong response.
	//   GOTCHA: quá ngắn sẽ cắt ngang streaming/SSE/download lớn → dùng
	//   http.NewResponseController(w).SetWriteDeadline cho từng handler riêng.
	// - IdleTimeout: giữ kết nối keep-alive rảnh bao lâu.
	// - MaxHeaderBytes: giới hạn kích thước header (mặc định 1MB).
	srv := &http.Server{
		Handler:           http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "hi") }),
		ReadHeaderTimeout: 200 * time.Millisecond, // ngắn để demo; thực tế ~5-10s
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    64 << 10,
		ErrorLog:          log.New(io.Discard, "", 0), // thực tế: logger của app
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	go srv.Serve(ln)

	// Giả làm kẻ tấn công Slowloris: mở TCP, gửi nửa dòng header rồi im lặng.
	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		panic(err)
	}
	fmt.Fprint(conn, "GET / HTTP/1.1\r\nHost: x\r\n") // thiếu dòng trống kết thúc header
	start := time.Now()
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	_, err = bufio.NewReader(conn).ReadString('\n')
	conn.Close()
	fmt.Println("server đóng kết nối chậm:", err == io.EOF)                       // Output: server đóng kết nối chậm: true
	fmt.Println("sau ~ReadHeaderTimeout (<1s):", time.Since(start) < time.Second) // Output: sau ~ReadHeaderTimeout (<1s): true

	// Client bình thường vẫn được phục vụ.
	resp, err := (&http.Client{Timeout: time.Second}).Get("http://" + ln.Addr().String())
	if err != nil {
		panic(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Println(resp.StatusCode, string(b)) // Output: 200 hi

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	srv.Shutdown(ctx)

	/* ======================= 6. Vì sao không dùng http.ListenAndServe mặc định ======================= */
	fmt.Println("==== 6. ListenAndServe mặc định ====")
	// http.ListenAndServe(":8080", nil) tương đương:
	//   (&http.Server{Addr: ":8080", Handler: nil}).ListenAndServe()
	// Vấn đề:
	//   1. KHÔNG có timeout nào → dễ bị Slowloris, kết nối treo vĩnh viễn ăn hết FD.
	//   2. Handler nil = DefaultServeMux (biến toàn cục): bất kỳ package nào import
	//      (vd `_ "net/http/pprof"`) đều có thể lén thêm route debug ra Internet.
	//   3. Không có cách gọi Shutdown → không graceful shutdown khi deploy.
	//   4. Không kiểm soát ErrorLog, TLSConfig, BaseContext, MaxHeaderBytes.
	// TIP: mẫu chuẩn production:
	//   srv := &http.Server{Addr: ":8080", Handler: mux, ReadHeaderTimeout: 5*time.Second, ...}
	//   go srv.ListenAndServe(); <-ctx.Done(); srv.Shutdown(shutdownCtx)
	fmt.Println("xem comment trong code")

	// GOTCHA: http.Server cũng có cạm bẫy ở client: http.Get dùng DefaultClient
	// không timeout (bài 13.01). Cả hai đầu đều phải đặt timeout.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Viết middleware cors(allowedOrigin) trả header Access-Control-Allow-Origin
//      và xử lý preflight OPTIONS bằng 204.
//   2. Viết middleware rateLimit dùng map[ip]count + mutex, trả 429 khi vượt ngưỡng.
//   3. Bỏ ReadHeaderTimeout ở mục 5 và xem kết nối Slowloris bị giữ bao lâu.
