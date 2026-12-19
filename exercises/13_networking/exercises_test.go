package networking

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// serve gọi handler qua httptest.NewRecorder; nếu handler panic thì báo lỗi
// cho test thay vì làm sập cả bộ test.
func serve(t *testing.T, h http.Handler, method, target string) (rec *httptest.ResponseRecorder) {
	t.Helper()
	rec = httptest.NewRecorder()
	defer func() {
		if v := recover(); v != nil {
			t.Errorf("%s %s: handler panic: %v", method, target, v)
		}
	}()
	h.ServeHTTP(rec, httptest.NewRequest(method, target, nil))
	return rec
}

func TestHelloHandler(t *testing.T) {
	tests := []struct {
		target string
		want   string
	}{
		{"/?name=Gopher", "hello, Gopher"},
		{"/?name=Việt", "hello, Việt"},
		{"/", "hello, world"},
		{"/?name=", "hello, world"},
	}
	for _, tt := range tests {
		t.Run(tt.target, func(t *testing.T) {
			rec := serve(t, HelloHandler(), "GET", tt.target)
			if rec.Code != http.StatusOK {
				t.Errorf("status = %d, want 200", rec.Code)
			}
			if got := rec.Body.String(); got != tt.want {
				t.Errorf("body = %q, want %q", got, tt.want)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "text/plain; charset=utf-8" {
				t.Errorf("Content-Type = %q", ct)
			}
		})
	}
}

func TestWriteJSON(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		rec := httptest.NewRecorder()
		err := WriteJSON(rec, http.StatusCreated, map[string]int{"id": 7})
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if rec.Code != http.StatusCreated {
			t.Errorf("status = %d, want 201", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
			t.Errorf("Content-Type = %q", ct)
		}
		if got := strings.TrimSpace(rec.Body.String()); got != `{"id":7}` {
			t.Errorf("body = %q", got)
		}
	})
	t.Run("unencodable", func(t *testing.T) {
		rec := httptest.NewRecorder()
		err := WriteJSON(rec, http.StatusOK, map[string]any{"ch": make(chan int)})
		if err == nil {
			t.Error("muốn có lỗi encode, nhận nil")
		}
		if rec.Code != http.StatusInternalServerError {
			t.Errorf("status = %d, want 500", rec.Code)
		}
		if got := strings.TrimSpace(rec.Body.String()); got != `{"error":"internal error"}` {
			t.Errorf("body = %q", got)
		}
	})
}

func TestUserRoutes(t *testing.T) {
	tests := []struct {
		method, target string
		wantCode       int
		wantBody       string // "" = không kiểm tra
	}{
		{"GET", "/users/42", 200, "user 42"},
		{"GET", "/users/abc", 400, ""},
		{"GET", "/users/-1", 400, ""},
		{"DELETE", "/users/5", 204, ""},
		{"DELETE", "/users/x", 400, ""},
		{"POST", "/users/5", 405, ""},
		{"GET", "/posts/1", 404, ""},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.target, func(t *testing.T) {
			rec := serve(t, UserRoutes(), tt.method, tt.target)
			if rec.Code != tt.wantCode {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantCode)
			}
			if tt.wantBody != "" && rec.Body.String() != tt.wantBody {
				t.Errorf("body = %q, want %q", rec.Body.String(), tt.wantBody)
			}
			if tt.wantCode == 204 && rec.Body.Len() != 0 {
				t.Errorf("204 không được có body, nhận %q", rec.Body.String())
			}
		})
	}
}

// newTestServer dựng server cho bài 4, 5.
func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ok", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "fine") })
	mux.HandleFunc("GET /fail", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	})
	mux.HandleFunc("GET /slow", func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(2 * time.Second):
			io.WriteString(w, "late")
		case <-r.Context().Done():
		}
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestFetchText(t *testing.T) {
	srv := newTestServer(t)
	tests := []struct {
		path    string
		want    string
		wantErr string // chuỗi con phải có trong lỗi; "" = không lỗi
	}{
		{"/ok", "fine", ""},
		{"/fail", "", "500"},
		{"/missing", "", "404"},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got, err := FetchText(context.Background(), srv.Client(), srv.URL+tt.path)
			if tt.wantErr == "" {
				if err != nil || got != tt.want {
					t.Errorf("got (%q, %v), want (%q, nil)", got, err, tt.want)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("err = %v, muốn lỗi chứa %q", err, tt.wantErr)
			}
		})
	}
	t.Run("ctx canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := FetchText(ctx, srv.Client(), srv.URL+"/ok"); err == nil {
			t.Error("ctx đã hủy, muốn có lỗi")
		}
	})
}

func TestGetWithTimeout(t *testing.T) {
	srv := newTestServer(t)
	t.Run("fast", func(t *testing.T) {
		got, err := GetWithTimeout(srv.URL+"/ok", time.Second)
		if err != nil || got != "fine" {
			t.Errorf("got (%q, %v), want (\"fine\", nil)", got, err)
		}
	})
	t.Run("slow", func(t *testing.T) {
		start := time.Now()
		_, err := GetWithTimeout(srv.URL+"/slow", 100*time.Millisecond)
		if err == nil {
			t.Error("muốn lỗi timeout, nhận nil")
		}
		if d := time.Since(start); d > time.Second {
			t.Errorf("mất %v, timeout không có tác dụng", d)
		}
	})
}

func TestChain(t *testing.T) {
	var mu sync.Mutex
	var log []string
	mark := func(name string) Middleware {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				log = append(log, name)
				mu.Unlock()
				next.ServeHTTP(w, r)
			})
		}
	}
	final := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		log = append(log, "h")
		mu.Unlock()
	})
	tests := []struct {
		name string
		mws  []Middleware
		want string
	}{
		{"none", nil, "h"},
		{"one", []Middleware{mark("A")}, "A,h"},
		{"three", []Middleware{mark("A"), mark("B"), mark("C")}, "A,B,C,h"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log = nil
			serve(t, Chain(final, tt.mws...), "GET", "/")
			if got := strings.Join(log, ","); got != tt.want {
				t.Errorf("thứ tự = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRecover(t *testing.T) {
	panicky := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/boom" {
			panic("boom")
		}
		io.WriteString(w, "safe")
	})
	tests := []struct {
		path     string
		wantCode int
		wantBody string
	}{
		{"/safe", 200, "safe"},
		{"/boom", 500, "internal server error"},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			rec := serve(t, Recover(panicky), "GET", tt.path)
			if rec.Code != tt.wantCode || strings.TrimSpace(rec.Body.String()) != tt.wantBody {
				t.Errorf("got (%d, %q), want (%d, %q)", rec.Code, rec.Body.String(), tt.wantCode, tt.wantBody)
			}
		})
	}
}

func TestCounterAPI(t *testing.T) {
	api := NewCounterAPI()
	steps := []struct {
		method, target string
		wantCode       int
		wantJSON       string
	}{
		{"GET", "/counters", 200, `{}`},
		{"GET", "/counters/a", 404, `{"error":"not found"}`},
		{"POST", "/counters/a", 200, `{"name":"a","value":1}`},
		{"POST", "/counters/a", 200, `{"name":"a","value":2}`},
		{"POST", "/counters/b", 200, `{"name":"b","value":1}`},
		{"GET", "/counters/a", 200, `{"name":"a","value":2}`},
		{"GET", "/counters", 200, `{"a":2,"b":1}`},
	}
	for i, st := range steps {
		t.Run(fmt.Sprintf("%d_%s_%s", i, st.method, st.target), func(t *testing.T) {
			rec := serve(t, api, st.method, st.target)
			if rec.Code != st.wantCode {
				t.Errorf("status = %d, want %d", rec.Code, st.wantCode)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q", ct)
			}
			if !jsonEqual(rec.Body.String(), st.wantJSON) {
				t.Errorf("body = %q, want %s", rec.Body.String(), st.wantJSON)
			}
		})
	}
}

// Test đồng thời qua server thật: chạy với -race để phát hiện data race.
func TestCounterAPIConcurrent(t *testing.T) {
	srv := httptest.NewServer(NewCounterAPI())
	defer srv.Close()
	const n = 50
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() {
			resp, err := srv.Client().Post(srv.URL+"/counters/hits", "application/json", nil)
			if err == nil {
				resp.Body.Close()
			}
		})
	}
	wg.Wait()
	resp, err := srv.Client().Get(srv.URL + "/counters/hits")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if want := fmt.Sprintf(`{"name":"hits","value":%d}`, n); !jsonEqual(string(b), want) {
		t.Errorf("body = %q, want %s", b, want)
	}
}

func jsonEqual(a, b string) bool {
	var x, y any
	if json.Unmarshal([]byte(a), &x) != nil || json.Unmarshal([]byte(b), &y) != nil {
		return false
	}
	return fmt.Sprint(x) == fmt.Sprint(y)
}
