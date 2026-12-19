package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// MaxTitleLen là độ dài tối đa (tính theo rune) của tiêu đề.
const MaxTitleLen = 200

// maxBodyBytes giới hạn kích thước body để tránh client gửi body khổng lồ.
const maxBodyBytes = 1 << 20

// API giữ dependency của các handler. Không dùng biến global → test song song dễ dàng.
type API struct {
	store  Store
	logger *slog.Logger
	now    func() time.Time // tiêm được để test thời gian xác định
}

// NewAPI tạo API. logger nil → bỏ log.
func NewAPI(store Store, logger *slog.Logger) *API {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return &API{store: store, logger: logger, now: time.Now}
}

// Handler trả về http.Handler đầy đủ: router + middleware.
// Go 1.22+ ServeMux hỗ trợ method và wildcard trong pattern: "GET /todos/{id}".
// Gọi sai method → mux tự trả 405 kèm header Allow.
func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", a.health)
	mux.HandleFunc("GET /todos", a.listTodos)
	mux.HandleFunc("POST /todos", a.createTodo)
	mux.HandleFunc("GET /todos/{id}", a.getTodo)
	mux.HandleFunc("PUT /todos/{id}", a.replaceTodo)
	mux.HandleFunc("PATCH /todos/{id}", a.patchTodo)
	mux.HandleFunc("DELETE /todos/{id}", a.deleteTodo)
	// Middleware bọc từ trong ra ngoài: request đi qua logging → recover → mux.
	return Chain(mux, Logging(a.logger), Recover(a.logger))
}

/* ----------------------------- Handlers ----------------------------- */

func (a *API) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *API) listTodos(w http.ResponseWriter, r *http.Request) {
	var f ListFilter
	if s := r.URL.Query().Get("done"); s != "" {
		b, err := strconv.ParseBool(s)
		if err != nil {
			writeError(w, http.StatusBadRequest, "query 'done' phải là true hoặc false")
			return
		}
		f.Done = &b
	}
	todos, err := a.store.List(r.Context(), f)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, todos)
}

// createRequest/updateRequest là DTO tách khỏi model Todo: client không được tự đặt
// ID hay CreatedAt.
type createRequest struct {
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// patchRequest dùng con trỏ để phân biệt "không gửi field" (nil) với "gửi giá trị zero".
type patchRequest struct {
	Title *string `json:"title"`
	Done  *bool   `json:"done"`
}

func (a *API) createTodo(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if !a.decode(w, r, &req) {
		return
	}
	title, msg := validateTitle(req.Title)
	if msg != "" {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}
	now := a.now().UTC()
	t, err := a.store.Create(r.Context(), Todo{Title: title, Done: req.Done, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/todos/%d", t.ID))
	writeJSON(w, http.StatusCreated, t)
}

func (a *API) getTodo(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	t, err := a.store.Get(r.Context(), id)
	if err != nil {
		a.storeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (a *API) replaceTodo(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	var req createRequest
	if !a.decode(w, r, &req) {
		return
	}
	title, msg := validateTitle(req.Title)
	if msg != "" {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}
	a.modify(w, r, id, func(t *Todo) {
		t.Title, t.Done = title, req.Done
	})
}

func (a *API) patchTodo(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	var req patchRequest
	if !a.decode(w, r, &req) {
		return
	}
	var title string
	if req.Title != nil {
		var msg string
		if title, msg = validateTitle(*req.Title); msg != "" {
			writeError(w, http.StatusUnprocessableEntity, msg)
			return
		}
	}
	a.modify(w, r, id, func(t *Todo) {
		if req.Title != nil {
			t.Title = title
		}
		if req.Done != nil {
			t.Done = *req.Done
		}
	})
}

// modify đọc todo, áp dụng thay đổi, rồi ghi lại.
// Lưu ý: Get + Update không nguyên tử — hai request PATCH đồng thời có thể ghi đè
// nhau (lost update). Store thật nên có method Update(id, func(*Todo)) trong một
// transaction, hoặc dùng optimistic locking (version/ETag).
func (a *API) modify(w http.ResponseWriter, r *http.Request, id int64, change func(*Todo)) {
	t, err := a.store.Get(r.Context(), id)
	if err != nil {
		a.storeError(w, r, err)
		return
	}
	change(&t)
	t.UpdatedAt = a.now().UTC()
	t, err = a.store.Update(r.Context(), t)
	if err != nil {
		a.storeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (a *API) deleteTodo(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	if err := a.store.Delete(r.Context(), id); err != nil {
		a.storeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

/* ----------------------------- Helpers ----------------------------- */

// validateTitle trả về tiêu đề đã trim và thông báo lỗi ("" nếu hợp lệ).
func validateTitle(s string) (string, string) {
	s = strings.TrimSpace(s)
	switch {
	case s == "":
		return "", "title là bắt buộc"
	case utf8.RuneCountInString(s) > MaxTitleLen:
		return "", fmt.Sprintf("title tối đa %d ký tự", MaxTitleLen)
	}
	return s, ""
}

// parseID đọc wildcard {id} (Go 1.22 r.PathValue) và kiểm tra là số dương.
func parseID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "id không hợp lệ")
		return 0, false
	}
	return id, true
}

// decode đọc JSON body một cách chặt chẽ: giới hạn kích thước, cấm field lạ,
// chỉ cho phép đúng MỘT object JSON. Trả false nếu đã ghi response lỗi.
func (a *API) decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		switch {
		case errors.As(err, &maxErr):
			writeError(w, http.StatusRequestEntityTooLarge, "body quá lớn")
		case errors.Is(err, io.EOF):
			writeError(w, http.StatusBadRequest, "body rỗng")
		default:
			writeError(w, http.StatusBadRequest, "JSON không hợp lệ: "+err.Error())
		}
		return false
	}
	if dec.More() { // còn dữ liệu sau object đầu tiên: {"a":1}{"b":2}
		writeError(w, http.StatusBadRequest, "body chỉ được chứa một object JSON")
		return false
	}
	return true
}

func (a *API) storeError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "không tìm thấy todo")
		return
	}
	a.serverError(w, r, err)
}

// serverError log chi tiết lỗi nội bộ nhưng KHÔNG lộ ra cho client.
func (a *API) serverError(w http.ResponseWriter, r *http.Request, err error) {
	a.logger.Error("internal error", "err", err, "method", r.Method, "path", r.URL.Path)
	writeError(w, http.StatusInternalServerError, "lỗi máy chủ")
}

type errorResponse struct {
	Error string `json:"error"`
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorResponse{Error: msg})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status) // GOTCHA: Header().Set phải gọi TRƯỚC WriteHeader
	_ = json.NewEncoder(w).Encode(v)
}
