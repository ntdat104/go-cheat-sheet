// Bài 13.01 — HTTP Client
// Nguồn: https://gobyexample.com/http-client (mở rộng thêm)
// Chạy:  go run ./lessons/13_networking/01_http_client
//
// Mục tiêu:
//   - Gửi request GET bằng http.Get, đọc status và body (bản gốc gobyexample).
//   - Biết vì sao production phải dùng http.Client riêng có Timeout.
//   - Dùng http.NewRequestWithContext để gắn context, header, query.
//   - Luôn đóng body (defer resp.Body.Close()), tự kiểm tra StatusCode.
//   - Gửi POST JSON và decode JSON trả về.
//
// Lưu ý: bản gốc gọi https://gobyexample.com. Ở đây KHÔNG ra Internet —
// ta dựng một server giả bằng httptest.NewServer (lắng nghe 127.0.0.1:<cổng ngẫu nhiên>).
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"time"
)

// newFakeSite dựng một "website" giả để client gọi tới.
// httptest.NewServer chọn cổng trống trên 127.0.0.1 và trả về server đang chạy;
// srv.URL có dạng "http://127.0.0.1:54321".
func newFakeSite() *httptest.Server {
	mux := http.NewServeMux()

	// Trang chủ: trả về vài dòng HTML giống gobyexample.com.
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, "<!DOCTYPE html>\n<html>\n  <head>\n    <meta charset=\"utf-8\">\n    <title>Go by Example</title>\n  </head>\n</html>\n")
	})

	// Echo query + header để minh hoạ NewRequestWithContext.
	mux.HandleFunc("GET /search", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "q=%s page=%s ua=%s",
			r.URL.Query().Get("q"), r.URL.Query().Get("page"), r.Header.Get("User-Agent"))
	})

	// POST JSON: nhận một user, trả lại user kèm ID.
	mux.HandleFunc("POST /users", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Name string `json:"name"`
			Age  int    `json:"age"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, "bad json: "+err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]any{"id": 42, "name": in.Name, "age": in.Age})
	})

	// Handler chậm: dùng để minh hoạ client Timeout.
	// Vẫn theo dõi r.Context() để thoát sớm khi client bỏ cuộc.
	mux.HandleFunc("GET /slow", func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(2 * time.Second):
			fmt.Fprint(w, "finally")
		case <-r.Context().Done():
		}
	})

	// Mọi path khác → 404 mặc định của ServeMux.
	return httptest.NewServer(mux)
}

func main() {
	srv := newFakeSite()
	defer srv.Close() // dọn server khi main kết thúc

	/* ======================= 1. http.Get cơ bản (bản gốc) ======================= */
	fmt.Println("==== 1. http.Get cơ bản ====")
	// http.Get là lối tắt dùng http.DefaultClient. Tiện cho script/demo.
	resp, err := http.Get(srv.URL + "/")
	if err != nil {
		panic(err)
	}
	// TIP: defer Close ngay sau khi kiểm tra err. Không đóng body → rò rỉ
	// connection (không trả về pool) và goroutine.
	defer resp.Body.Close()

	fmt.Println("Response status:", resp.Status) // Output: Response status: 200 OK

	// In 5 dòng đầu của body, giống bản gốc.
	scanner := bufio.NewScanner(resp.Body)
	for i := 0; scanner.Scan() && i < 5; i++ {
		fmt.Println(scanner.Text())
	}
	// Output:
	// <!DOCTYPE html>
	// <html>
	//   <head>
	//     <meta charset="utf-8">
	//     <title>Go by Example</title>
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	/* ======================= 2. http.Client riêng, có Timeout ======================= */
	fmt.Println("==== 2. http.Client có Timeout ====")
	// GOTCHA: http.DefaultClient KHÔNG có timeout. Nếu server treo, request
	// của bạn treo mãi. Production: luôn tạo client riêng với Timeout.
	// Timeout tính cho TOÀN BỘ request: kết nối + redirect + đọc xong body.
	client := &http.Client{Timeout: 5 * time.Second}

	// TIP: tạo client MỘT lần rồi tái sử dụng (nó an toàn khi dùng từ nhiều
	// goroutine). Transport bên trong giữ pool keep-alive connection.
	// Tạo client mới cho mỗi request = mất pool, tốn handshake TCP/TLS.

	/* ======================= 3. NewRequestWithContext: header + query ======================= */
	fmt.Println("==== 3. NewRequestWithContext ====")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Xây query an toàn bằng url.Values — tự escape ký tự đặc biệt.
	q := url.Values{}
	q.Set("q", "go & http")
	q.Set("page", "2")
	fullURL := srv.URL + "/search?" + q.Encode()
	fmt.Println("query encoded:", q.Encode()) // Output: query encoded: page=2&q=go+%26+http

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		panic(err)
	}
	req.Header.Set("User-Agent", "gocheatsheet/1.0")
	req.Header.Set("Accept", "text/plain")

	resp2, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	body, err := io.ReadAll(resp2.Body)
	resp2.Body.Close()
	if err != nil {
		panic(err)
	}
	fmt.Println(string(body)) // Output: q=go & http page=2 ua=gocheatsheet/1.0

	/* ======================= 4. Kiểm tra StatusCode ======================= */
	fmt.Println("==== 4. Kiểm tra StatusCode ====")
	// GOTCHA: err == nil KHÔNG có nghĩa là thành công! 404, 500 vẫn trả
	// err == nil. err chỉ khác nil khi lỗi mạng/timeout/URL sai...
	resp3, err := client.Get(srv.URL + "/khong-ton-tai")
	fmt.Println("err:", err)                        // Output: err: <nil>
	fmt.Println("status:", resp3.StatusCode)        // Output: status: 404
	fmt.Println("ok?", isSuccess(resp3.StatusCode)) // Output: ok? false
	// TIP: vẫn nên đọc bỏ (drain) phần body còn lại trước khi Close để
	// connection được tái sử dụng (keep-alive).
	io.Copy(io.Discard, resp3.Body)
	resp3.Body.Close()

	/* ======================= 5. POST JSON ======================= */
	fmt.Println("==== 5. POST JSON ====")
	payload, _ := json.Marshal(map[string]any{"name": "Gopher", "age": 13})
	reqPost, _ := http.NewRequestWithContext(ctx, http.MethodPost, srv.URL+"/users", bytes.NewReader(payload))
	reqPost.Header.Set("Content-Type", "application/json")

	resp4, err := client.Do(reqPost)
	if err != nil {
		panic(err)
	}
	defer resp4.Body.Close()
	if resp4.StatusCode != http.StatusCreated {
		panic("unexpected status " + resp4.Status)
	}
	var created struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
		Age  int    `json:"age"`
	}
	// TIP: giới hạn kích thước body bằng io.LimitReader — đừng tin server lạ.
	if err := json.NewDecoder(io.LimitReader(resp4.Body, 1<<20)).Decode(&created); err != nil {
		panic(err)
	}
	fmt.Printf("%d %+v\n", resp4.StatusCode, created) // Output: 201 {ID:42 Name:Gopher Age:13}

	// Lối tắt: client.Post(url, contentType, body). Với form: client.PostForm.

	/* ======================= 6. Timeout thực tế ======================= */
	fmt.Println("==== 6. Timeout ====")
	fastClient := &http.Client{Timeout: 100 * time.Millisecond}
	start := time.Now()
	_, err = fastClient.Get(srv.URL + "/slow")
	fmt.Println("có lỗi?", err != nil) // Output: có lỗi? true
	// Lỗi trả về là *url.Error; kiểm tra timeout bằng interface net.Error.
	var netErr net.Error
	fmt.Println("timeout?", errors.As(err, &netErr) && netErr.Timeout()) // Output: timeout? true
	fmt.Println("chờ < 1s?", time.Since(start) < time.Second)            // Output: chờ < 1s? true

	// Timeout theo từng request bằng context (linh hoạt hơn Client.Timeout):
	ctxShort, cancelShort := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancelShort()
	reqSlow, _ := http.NewRequestWithContext(ctxShort, http.MethodGet, srv.URL+"/slow", nil)
	_, err = client.Do(reqSlow)
	fmt.Println("DeadlineExceeded?", errors.Is(err, context.DeadlineExceeded)) // Output: DeadlineExceeded? true

	/* ======================= 7. Hàm tiện ích gom các idiom ======================= */
	fmt.Println("==== 7. getText helper ====")
	txt, err := getText(context.Background(), client, srv.URL+"/search?q=x")
	fmt.Printf("%q %v\n", txt, err) // Output: "q=x page= ua=Go-http-client/1.1" <nil>
	_, err = getText(context.Background(), client, srv.URL+"/nope")
	fmt.Println(err) // Output: GET /nope: unexpected status 404 Not Found

	// GOTCHA: Body là io.ReadCloser chỉ đọc được MỘT lần (stream). Muốn đọc lại
	// thì io.ReadAll vào []byte rồi dùng bytes.NewReader.
	// GOTCHA: client tự follow redirect (tối đa 10). Muốn chặn: đặt
	// client.CheckRedirect = func(...) error { return http.ErrUseLastResponse }.
	// TIP: muốn tinh chỉnh pool (MaxIdleConnsPerHost, TLS...) → tạo
	// &http.Transport{...} hoặc http.DefaultTransport.(*http.Transport).Clone().
}

// isSuccess: 2xx mới là thành công.
func isSuccess(code int) bool { return code >= 200 && code < 300 }

// getText là mẫu hàm client "chuẩn production":
// context + đóng body + kiểm tra status + giới hạn kích thước + wrap lỗi.
func getText(ctx context.Context, c *http.Client, rawURL string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}
	resp, err := c.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if !isSuccess(resp.StatusCode) {
		return "", fmt.Errorf("GET %s: unexpected status %s", req.URL.Path, resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", fmt.Errorf("GET %s: read body: %w", req.URL.Path, err)
	}
	return string(b), nil
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Đặt CheckRedirect trả http.ErrUseLastResponse, thêm route "GET /old" redirect
//      tới "/" (http.Redirect) và quan sát resp.StatusCode = 302.
//   2. Bỏ `defer resp.Body.Close()` ở mục 1 và chạy `go vet` — vet có cảnh báo không?
//      (gợi ý: vet có analyzer httpresponse kiểm tra dùng resp trước khi check err).
//   3. Viết getJSON[T any](ctx, c, url) (T, error) generic decode JSON.
