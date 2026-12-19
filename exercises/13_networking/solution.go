//go:build solution

// Package networking — lời giải chặng 13. Chỉ xem sau khi đã tự làm!
package networking

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// Bài 1
func HelloHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		if name == "" {
			name = "world"
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "hello, %s", name)
	})
}

// Bài 2 — marshal trước để còn quyết định status.
func WriteJSON(w http.ResponseWriter, status int, v any) error {
	b, err := json.Marshal(v)
	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		io.WriteString(w, `{"error":"internal error"}`)
		return err
	}
	w.WriteHeader(status)
	_, err = w.Write(b)
	return err
}

// Bài 3
func UserRoutes() *http.ServeMux {
	parseID := func(r *http.Request) (int, bool) {
		id, err := strconv.Atoi(r.PathValue("id"))
		return id, err == nil && id > 0
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseID(r)
		if !ok {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		fmt.Fprintf(w, "user %d", id)
	})
	mux.HandleFunc("DELETE /users/{id}", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := parseID(r); !ok {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}

// Bài 4
func FetchText(ctx context.Context, c *http.Client, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	resp, err := c.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		io.Copy(io.Discard, resp.Body) // drain để tái sử dụng connection
		return "", fmt.Errorf("GET %s: unexpected status %d", url, resp.StatusCode)
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// Bài 5 — context timeout bao trùm cả việc đọc body (vì FetchText đọc body
// trước khi cancel được gọi).
func GetWithTimeout(url string, timeout time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return FetchText(ctx, http.DefaultClient, url)
}

// Middleware là kiểu chuẩn của middleware HTTP.
type Middleware func(http.Handler) http.Handler

// Bài 6 — duyệt ngược để mws[0] nằm ngoài cùng.
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

// Bài 7
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				if v == http.ErrAbortHandler {
					panic(v) // panic có chủ đích của net/http: để nó đi tiếp
				}
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// Bài 8
type CounterAPI struct {
	mu       sync.Mutex
	counters map[string]int
	mux      *http.ServeMux
}

func NewCounterAPI() *CounterAPI {
	c := &CounterAPI{counters: make(map[string]int), mux: http.NewServeMux()}
	c.mux.HandleFunc("POST /counters/{name}", c.incr)
	c.mux.HandleFunc("GET /counters/{name}", c.get)
	c.mux.HandleFunc("GET /counters", c.list)
	return c
}

func (c *CounterAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	c.mux.ServeHTTP(w, r)
}

type counterResp struct {
	Name  string `json:"name"`
	Value int    `json:"value"`
}

func (c *CounterAPI) incr(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	c.mu.Lock()
	c.counters[name]++
	v := c.counters[name]
	c.mu.Unlock() // nhả lock TRƯỚC khi ghi mạng (I/O chậm)
	WriteJSON(w, http.StatusOK, counterResp{name, v})
}

func (c *CounterAPI) get(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	c.mu.Lock()
	v, ok := c.counters[name]
	c.mu.Unlock()
	if !ok {
		WriteJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	WriteJSON(w, http.StatusOK, counterResp{name, v})
}

func (c *CounterAPI) list(w http.ResponseWriter, r *http.Request) {
	c.mu.Lock()
	snapshot := make(map[string]int, len(c.counters))
	for k, v := range c.counters {
		snapshot[k] = v
	}
	c.mu.Unlock()
	WriteJSON(w, http.StatusOK, snapshot)
}
