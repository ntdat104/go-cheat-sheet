package main

import (
	"log/slog"
	"net/http"
	"runtime/debug"
	"slices"
	"time"
)

// Middleware là hàm bọc một handler để thêm hành vi trước/sau nó.
type Middleware func(http.Handler) http.Handler

// Chain áp dụng middleware sao cho mws[0] là lớp NGOÀI CÙNG:
// Chain(h, A, B) == A(B(h)) → request đi qua A rồi B rồi h.
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for _, mw := range slices.Backward(mws) { // Go 1.23 iterator
		h = mw(h)
	}
	return h
}

// statusRecorder ghi lại status code và số byte mà handler đã ghi.
type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (r *statusRecorder) WriteHeader(code int) {
	if r.status == 0 {
		r.status = code
	}
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK // Write không gọi WriteHeader trước → mặc định 200
	}
	n, err := r.ResponseWriter.Write(b)
	r.bytes += n
	return n, err
}

// Unwrap cho phép http.ResponseController truy cập writer gốc (Flush, deadline...).
func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

// Logging ghi một dòng log có cấu trúc (slog) cho mỗi request.
func Logging(logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &statusRecorder{ResponseWriter: w}
			next.ServeHTTP(rec, r)
			logger.LogAttrs(r.Context(), slog.LevelInfo, "request",
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Int("status", rec.status),
				slog.Int("bytes", rec.bytes),
				slog.Duration("duration", time.Since(start)),
			)
		})
	}
}

// Recover bắt panic trong handler, log stack trace và trả 500 thay vì để
// net/http đóng kết nối. (net/http tự recover theo từng request nhưng client
// chỉ nhận được kết nối bị đóng, không có response tử tế.)
func Recover(logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if v := recover(); v != nil {
					if v == http.ErrAbortHandler { // panic có chủ đích của net/http → ném tiếp
						panic(v)
					}
					logger.Error("panic", "value", v, "path", r.URL.Path, "stack", string(debug.Stack()))
					writeError(w, http.StatusInternalServerError, "lỗi máy chủ")
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
