// Bài 13.04 — REST API với net/http (Go 1.22+)
// Nguồn: bổ sung
// Chạy:  go run ./lessons/13_networking/04_rest_api
//
// Mục tiêu:
//   - Dùng ServeMux pattern của Go 1.22: "GET /items/{id}", r.PathValue("id").
//   - Đọc/ghi JSON đúng cách: Content-Type, status code, giới hạn body, lỗi dạng JSON.
//   - Store in-memory an toàn khi truy cập đồng thời (sync.RWMutex).
//   - Middleware logging + recover (chặn panic → 500).
//   - Graceful shutdown bằng signal.NotifyContext (Ctrl+C / SIGTERM).
//
// Demo tự gọi các endpoint rồi tự gửi tín hiệu Interrupt cho chính process để tắt.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

/* ======================= Model + Store ======================= */

type Item struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

var ErrNotFound = errors.New("item not found")

// Store lưu item trong bộ nhớ. Mỗi request chạy trên goroutine riêng nên
// MỌI truy cập map phải được bảo vệ. RWMutex: nhiều reader song song, 1 writer.
type Store struct {
	mu     sync.RWMutex
	items  map[int]Item
	nextID int
}

func NewStore() *Store { return &Store{items: make(map[int]Item), nextID: 1} }

func (s *Store) List() []Item {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Item, 0, len(s.items))
	for _, it := range s.items {
		out = append(out, it)
	}
	// map không có thứ tự → sort để API trả kết quả ổn định.
	slices.SortFunc(out, func(a, b Item) int { return a.ID - b.ID })
	return out
}

func (s *Store) Get(id int) (Item, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	it, ok := s.items[id]
	if !ok {
		return Item{}, ErrNotFound
	}
	return it, nil
}

func (s *Store) Create(it Item) Item {
	s.mu.Lock()
	defer s.mu.Unlock()
	it.ID = s.nextID
	s.nextID++
	s.items[it.ID] = it
	return it
}

func (s *Store) Update(id int, it Item) (Item, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[id]; !ok {
		return Item{}, ErrNotFound
	}
	it.ID = id
	s.items[id] = it
	return it, nil
}

func (s *Store) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[id]; !ok {
		return ErrNotFound
	}
	delete(s.items, id)
	return nil
}

/* ======================= JSON helpers ======================= */

// writeJSON: set Content-Type TRƯỚC WriteHeader, rồi encode body.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("writeJSON: %v", err) // header đã gửi, chỉ log được thôi
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// readJSON decode body vào dst với các chốt an toàn.
func readJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	// TIP: MaxBytesReader chặn client gửi body khổng lồ làm cạn RAM.
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields() // gõ sai tên field → lỗi thay vì lặng lẽ bỏ qua
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}
	// Chỉ cho phép đúng MỘT object JSON.
	if dec.More() {
		return errors.New("invalid JSON: body must contain a single object")
	}
	return nil
}

/* ======================= Handlers ======================= */

type API struct{ store *Store }

// pathID đọc {id} từ pattern và parse sang int.
func pathID(r *http.Request) (int, error) {
	return strconv.Atoi(r.PathValue("id"))
}

func (a *API) listItems(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.store.List())
}

func (a *API) getItem(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id must be an integer")
		return // GOTCHA: quên return → handler chạy tiếp và ghi thêm body
	}
	it, err := a.store.Get(id)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, it)
}

func (a *API) createItem(w http.ResponseWriter, r *http.Request) {
	var in Item
	if err := readJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(in.Name) == "" || in.Price < 0 {
		writeError(w, http.StatusUnprocessableEntity, "name required, price >= 0")
		return
	}
	created := a.store.Create(in)
	// REST: 201 Created + header Location trỏ tới tài nguyên mới.
	w.Header().Set("Location", fmt.Sprintf("/items/%d", created.ID))
	writeJSON(w, http.StatusCreated, created)
}

func (a *API) updateItem(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id must be an integer")
		return
	}
	var in Item
	if err := readJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	it, err := a.store.Update(id, in)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, it)
}

func (a *API) deleteItem(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id must be an integer")
		return
	}
	if err := a.store.Delete(id); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent) // 204: không có body
}

// routes gom toàn bộ định tuyến ở MỘT chỗ — dễ đọc, dễ test.
func (a *API) routes() http.Handler {
	mux := http.NewServeMux()
	// Go 1.22: "METHOD /path/{wildcard}". Sai method → 405 tự động.
	mux.HandleFunc("GET /items", a.listItems)
	mux.HandleFunc("POST /items", a.createItem)
	mux.HandleFunc("GET /items/{id}", a.getItem)
	mux.HandleFunc("PUT /items/{id}", a.updateItem)
	mux.HandleFunc("DELETE /items/{id}", a.deleteItem)
	// Pattern cụ thể hơn thắng: "GET /items/stats" ưu tiên hơn "GET /items/{id}".
	mux.HandleFunc("GET /items/stats", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]int{"count": len(a.store.List())})
	})
	// {path...} khớp phần còn lại của path (kể cả dấu /).
	mux.HandleFunc("GET /files/{path...}", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"path": r.PathValue("path")})
	})
	mux.HandleFunc("GET /panic", func(w http.ResponseWriter, r *http.Request) {
		var m map[string]int
		m["boom"] = 1 // panic: assignment to entry in nil map
	})
	// Middleware: recover nằm TRONG logging để logging thấy được status 500.
	return logging(recoverer(mux))
}

/* ======================= Middleware ======================= */

// statusRecorder bọc ResponseWriter để "nghe lén" status code.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

// Unwrap cho phép http.ResponseController truy cập writer gốc (Flush, deadline...).
func (s *statusRecorder) Unwrap() http.ResponseWriter { return s.ResponseWriter }

var accessLog = log.New(os.Stdout, "[access] ", 0) // flag 0: bỏ timestamp cho output gọn

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		// Thực tế: log thêm latency (time.Since(start)), request ID, bytes...
		// và dùng log/slog (structured logging). Ở đây bỏ để output ổn định.
		accessLog.Printf("%s %s -> %d", r.Method, r.URL.Path, rec.status)
	})
}

func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				// http.ErrAbortHandler là panic "cố ý" để hủy response → ném lại.
				if v == http.ErrAbortHandler {
					panic(v)
				}
				log.Printf("panic recovered: %v", v) // thực tế: kèm debug.Stack()
				writeError(w, http.StatusInternalServerError, "internal error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

/* ======================= main ======================= */

func main() {
	log.SetOutput(os.Stdout)
	log.SetFlags(0)

	api := &API{store: NewStore()}
	srv := &http.Server{
		Handler:           api.routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	/* ---- 1. Graceful shutdown: ctx bị hủy khi nhận SIGINT/SIGTERM ---- */
	fmt.Println("==== 1. Khởi động server ====")
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	ln, err := net.Listen("tcp", "127.0.0.1:0") // thực tế: srv.Addr = ":8080" + ListenAndServe
	if err != nil {
		panic(err)
	}
	base := "http://" + ln.Addr().String()
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(ln) }()
	fmt.Println("server đang chạy")

	/* ---- 2. Tự gọi API (như một client) ---- */
	fmt.Println("==== 2. Gọi các endpoint ====")
	c := &http.Client{Timeout: 2 * time.Second}
	call(c, "POST", base+"/items", `{"name":"Bàn phím","price":49.5}`)
	call(c, "POST", base+"/items", `{"name":"Chuột","price":19}`)
	call(c, "GET", base+"/items", "")
	call(c, "GET", base+"/items/1", "")
	call(c, "PUT", base+"/items/2", `{"name":"Chuột không dây","price":25}`)
	call(c, "DELETE", base+"/items/1", "")
	call(c, "GET", base+"/items/1", "")
	call(c, "GET", base+"/items/abc", "")
	call(c, "GET", base+"/items/stats", "")
	call(c, "POST", base+"/items", `{"name":"X","colour":"red"}`)
	call(c, "PATCH", base+"/items/2", `{}`)
	call(c, "GET", base+"/files/a/b/c.txt", "")
	call(c, "GET", base+"/panic", "")
	// Output (ví dụ — dòng [access] in từ goroutine server, thường đứng trước):
	// [access] POST /items -> 201
	// POST /items -> 201 {"id":1,"name":"Bàn phím","price":49.5}
	// [access] POST /items -> 201
	// POST /items -> 201 {"id":2,"name":"Chuột","price":19}
	// [access] GET /items -> 200
	// GET /items -> 200 [{"id":1,"name":"Bàn phím","price":49.5},{"id":2,"name":"Chuột","price":19}]
	// ...
	// GET /items/1 -> 404 {"error":"item not found"}
	// GET /items/abc -> 400 {"error":"id must be an integer"}
	// GET /items/stats -> 200 {"count":1}
	// POST /items -> 400 {"error":"invalid JSON: json: unknown field \"colour\""}
	// PATCH /items/2 -> 405 Method Not Allowed
	// GET /files/a/b/c.txt -> 200 {"path":"a/b/c.txt"}
	// panic recovered: assignment to entry in nil map
	// GET /panic -> 500 {"error":"internal error"}

	/* ---- 3. Mô phỏng Ctrl+C: tự gửi SIGINT cho chính mình ---- */
	fmt.Println("==== 3. Graceful shutdown ====")
	if p, err := os.FindProcess(os.Getpid()); err == nil {
		if err := p.Signal(os.Interrupt); err != nil {
			stop() // Windows không hỗ trợ gửi Interrupt → hủy ctx thủ công
		}
	}

	<-ctx.Done() // ở chương trình thật, main đứng chờ ở đây tới khi có Ctrl+C
	fmt.Println("nhận tín hiệu:", context.Cause(ctx))
	// Output (ví dụ): nhận tín hiệu: interrupt signal received

	// Cho các request đang chạy tối đa 5s để hoàn tất.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		fmt.Println("shutdown lỗi (hết hạn chờ):", err)
	}
	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		fmt.Println("serve error:", err)
	}
	fmt.Println("server đã tắt gọn gàng") // Output: server đã tắt gọn gàng

	// GOTCHA: shutdownCtx phải tạo từ context.Background(), KHÔNG từ ctx (đã bị hủy)
	// — nếu không Shutdown sẽ trả lỗi ngay mà không chờ request nào.
	// TIP: sau khi nhận tín hiệu, gọi stop() sớm để Ctrl+C lần 2 thoát cứng ngay.
}

// call gửi request, in "METHOD path -> status body".
func call(c *http.Client, method, url, body string) {
	var rd io.Reader
	if body != "" {
		rd = bytes.NewBufferString(body)
	}
	req, _ := http.NewRequest(method, url, rd)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.Do(req)
	if err != nil {
		fmt.Println(method, "error:", err)
		return
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	path := req.URL.Path
	fmt.Printf("%s %s -> %d %s\n", method, path, resp.StatusCode, strings.TrimSpace(string(b)))
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Thêm "GET /items?min_price=20" lọc theo giá (r.URL.Query()).
//   2. Thêm PATCH /items/{id} chỉ cập nhật field được gửi (dùng *string, *float64).
//   3. Viết test cho api.routes() bằng httptest.NewRecorder (xem chặng 14).
