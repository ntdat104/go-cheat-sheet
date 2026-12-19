package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

var fixedNow = time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)

// newTestAPI tạo API với store mới và đồng hồ cố định.
func newTestAPI(t *testing.T) (*API, http.Handler) {
	t.Helper()
	api := NewAPI(NewMemoryStore(), nil)
	api.now = func() time.Time { return fixedNow }
	return api, api.Handler()
}

// do gửi request tới handler qua httptest.ResponseRecorder (không cần mở cổng mạng).
func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var r io.Reader
	if body != "" {
		r = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, r)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decodeTodo(t *testing.T, rec *httptest.ResponseRecorder) Todo {
	t.Helper()
	var td Todo
	if err := json.NewDecoder(rec.Body).Decode(&td); err != nil {
		t.Fatalf("decode todo: %v (body=%q)", err, rec.Body.String())
	}
	return td
}

func TestCreateAndGet(t *testing.T) {
	_, h := newTestAPI(t)

	rec := do(t, h, "POST", "/todos", `{"title":"  Học Go  "}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST status = %d, muốn 201; body=%s", rec.Code, rec.Body)
	}
	if loc := rec.Header().Get("Location"); loc != "/todos/1" {
		t.Errorf("Location = %q, muốn /todos/1", loc)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q", ct)
	}
	created := decodeTodo(t, rec)
	want := Todo{ID: 1, Title: "Học Go", CreatedAt: fixedNow, UpdatedAt: fixedNow}
	if created != want {
		t.Errorf("created = %+v, muốn %+v", created, want)
	}

	rec = do(t, h, "GET", "/todos/1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET status = %d", rec.Code)
	}
	if got := decodeTodo(t, rec); got != want {
		t.Errorf("GET = %+v, muốn %+v", got, want)
	}
}

func TestValidationAndErrors(t *testing.T) {
	_, h := newTestAPI(t)
	do(t, h, "POST", "/todos", `{"title":"có sẵn"}`) // id 1

	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
		wantErr    string // một phần thông báo lỗi
	}{
		{"title rỗng", "POST", "/todos", `{"title":""}`, 422, "bắt buộc"},
		{"title toàn space", "POST", "/todos", `{"title":"   "}`, 422, "bắt buộc"},
		{"title quá dài", "POST", "/todos", fmt.Sprintf(`{"title":%q}`, strings.Repeat("á", MaxTitleLen+1)), 422, "tối đa"},
		{"JSON hỏng", "POST", "/todos", `{"title":`, 400, "JSON"},
		{"body rỗng", "POST", "/todos", ``, 400, "rỗng"},
		{"field lạ", "POST", "/todos", `{"title":"x","id":99}`, 400, "unknown field"},
		{"hai object", "POST", "/todos", `{"title":"a"}{"title":"b"}`, 400, "một object"},
		{"sai kiểu", "POST", "/todos", `{"title":123}`, 400, "JSON"},
		{"body quá lớn", "POST", "/todos", `{"title":"` + strings.Repeat("x", maxBodyBytes) + `"}`, 413, "quá lớn"},
		{"id chữ", "GET", "/todos/abc", "", 400, "id"},
		{"id âm", "GET", "/todos/-1", "", 400, "id"},
		{"không tồn tại", "GET", "/todos/999", "", 404, "không tìm thấy"},
		{"xoá không tồn tại", "DELETE", "/todos/999", "", 404, "không tìm thấy"},
		{"put không tồn tại", "PUT", "/todos/999", `{"title":"x"}`, 404, "không tìm thấy"},
		{"patch title rỗng", "PATCH", "/todos/1", `{"title":""}`, 422, "bắt buộc"},
		{"query done sai", "GET", "/todos?done=maybe", "", 400, "done"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(t, h, tt.method, tt.path, tt.body)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, muốn %d; body=%s", rec.Code, tt.wantStatus, rec.Body)
			}
			var e errorResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
				t.Fatalf("body lỗi không phải JSON: %q", rec.Body)
			}
			if !strings.Contains(e.Error, tt.wantErr) {
				t.Errorf("error = %q, muốn chứa %q", e.Error, tt.wantErr)
			}
		})
	}
}

func TestMethodNotAllowedAndNotFound(t *testing.T) {
	_, h := newTestAPI(t)
	rec := do(t, h, "POST", "/todos/1", "")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST /todos/1 = %d, muốn 405", rec.Code)
	}
	if allow := rec.Header().Get("Allow"); !strings.Contains(allow, "GET") || !strings.Contains(allow, "DELETE") {
		t.Errorf("Allow = %q", allow)
	}
	if rec := do(t, h, "GET", "/nope", ""); rec.Code != http.StatusNotFound {
		t.Errorf("GET /nope = %d, muốn 404", rec.Code)
	}
}

func TestListFilterUpdateDelete(t *testing.T) {
	api, h := newTestAPI(t)

	// List rỗng phải là [] chứ không phải null.
	if rec := do(t, h, "GET", "/todos", ""); strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Errorf("list rỗng = %q, muốn []", rec.Body)
	}

	do(t, h, "POST", "/todos", `{"title":"a"}`)
	do(t, h, "POST", "/todos", `{"title":"b","done":true}`)
	do(t, h, "POST", "/todos", `{"title":"c"}`)

	list := func(q string) []Todo {
		rec := do(t, h, "GET", "/todos"+q, "")
		var ts []Todo
		if err := json.Unmarshal(rec.Body.Bytes(), &ts); err != nil {
			t.Fatalf("decode list: %v", err)
		}
		return ts
	}
	titles := func(ts []Todo) string {
		var s []string
		for _, td := range ts {
			s = append(s, td.Title)
		}
		return strings.Join(s, ",")
	}
	if got := titles(list("")); got != "a,b,c" {
		t.Errorf("list = %s, muốn a,b,c (theo ID)", got)
	}
	if got := titles(list("?done=true")); got != "b" {
		t.Errorf("done=true = %s, muốn b", got)
	}
	if got := titles(list("?done=false")); got != "a,c" {
		t.Errorf("done=false = %s, muốn a,c", got)
	}

	// PATCH chỉ đổi field được gửi; UpdatedAt đổi theo đồng hồ.
	later := fixedNow.Add(time.Hour)
	api.now = func() time.Time { return later }
	rec := do(t, h, "PATCH", "/todos/1", `{"done":true}`)
	got := decodeTodo(t, rec)
	if got.Title != "a" || !got.Done || !got.UpdatedAt.Equal(later) || !got.CreatedAt.Equal(fixedNow) {
		t.Errorf("PATCH = %+v", got)
	}

	// PUT thay toàn bộ: không gửi done → false.
	rec = do(t, h, "PUT", "/todos/2", `{"title":"B mới"}`)
	got = decodeTodo(t, rec)
	if got.Title != "B mới" || got.Done {
		t.Errorf("PUT = %+v", got)
	}

	// DELETE → 204, sau đó GET → 404.
	if rec := do(t, h, "DELETE", "/todos/3", ""); rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Errorf("DELETE = %d body=%q", rec.Code, rec.Body)
	}
	if rec := do(t, h, "GET", "/todos/3", ""); rec.Code != http.StatusNotFound {
		t.Errorf("GET sau DELETE = %d", rec.Code)
	}
}

// failingStore giả lập store lỗi để kiểm tra handler trả 500 mà không lộ chi tiết.
type failingStore struct{ Store }

func (failingStore) List(context.Context, ListFilter) ([]Todo, error) {
	return nil, errors.New("db down: password=secret")
}

func TestStoreFailureHidesDetails(t *testing.T) {
	var logs bytes.Buffer
	api := NewAPI(failingStore{NewMemoryStore()}, slog.New(slog.NewTextHandler(&logs, nil)))
	rec := do(t, api.Handler(), "GET", "/todos", "")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, muốn 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "secret") {
		t.Errorf("lộ chi tiết lỗi nội bộ cho client: %s", rec.Body)
	}
	if !strings.Contains(logs.String(), "db down") {
		t.Errorf("lỗi nội bộ phải được log: %s", logs.String())
	}
}

func TestRecoverMiddleware(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, nil))
	panicky := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") })
	h := Chain(panicky, Logging(logger), Recover(logger))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/x", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, muốn 500", rec.Code)
	}
	for _, want := range []string{"boom", "status=500", "path=/x"} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("log thiếu %q:\n%s", want, logs.String())
		}
	}
}

func TestChainOrder(t *testing.T) {
	var order []string
	mk := func(name string) Middleware {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				order = append(order, name)
				next.ServeHTTP(w, r)
			})
		}
	}
	h := Chain(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { order = append(order, "h") }), mk("A"), mk("B"))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	if got := strings.Join(order, ""); got != "ABh" {
		t.Errorf("thứ tự = %s, muốn ABh", got)
	}
}

// TestConcurrentCreate kiểm tra store an toàn đồng thời (chạy với -race).
func TestConcurrentCreate(t *testing.T) {
	_, h := newTestAPI(t)
	const n = 50
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			if rec := do(t, h, "POST", "/todos", fmt.Sprintf(`{"title":"t%d"}`, i)); rec.Code != 201 {
				t.Errorf("POST %d = %d", i, rec.Code)
			}
		})
	}
	wg.Wait()
	var ts []Todo
	json.Unmarshal(do(t, h, "GET", "/todos", "").Body.Bytes(), &ts)
	if len(ts) != n {
		t.Fatalf("có %d todo, muốn %d", len(ts), n)
	}
	for i, td := range ts {
		if td.ID != int64(i+1) {
			t.Fatalf("ID không liên tục/trùng: vị trí %d có ID %d", i, td.ID)
		}
	}
}

// TestServeGracefulShutdown chạy server thật trên cổng ngẫu nhiên bằng serve(),
// gọi qua mạng loopback, rồi hủy context và kiểm tra server dừng sạch.
func TestServeGracefulShutdown(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	_, h := newTestAPI(t)
	done := make(chan error, 1)
	go func() { done <- serve(ctx, ln, h, slog.New(slog.DiscardHandler)) }()

	resp, err := http.Get("http://" + ln.Addr().String() + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Errorf("healthz = %d", resp.StatusCode)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("serve trả lỗi: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("server không tắt sau 5s")
	}
}

// TestWithHTTPTestServer: cách phổ biến khác — httptest.NewServer dựng server thật
// với handler, dùng http.Client như client thật.
func TestWithHTTPTestServer(t *testing.T) {
	_, h := newTestAPI(t)
	srv := httptest.NewServer(h)
	defer srv.Close()

	resp, err := srv.Client().Post(srv.URL+"/todos", "application/json", strings.NewReader(`{"title":"qua mạng"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Errorf("status = %d", resp.StatusCode)
	}
}

func TestRunDemo(t *testing.T) {
	_, h := newTestAPI(t)
	srv := httptest.NewServer(h)
	defer srv.Close()
	var out bytes.Buffer
	runDemo(srv.URL, &out)
	for _, want := range []string{"201 Created", "422", "204 No Content", "404 Not Found", "405 Method Not Allowed"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("demo output thiếu %q:\n%s", want, out.String())
		}
	}
}
