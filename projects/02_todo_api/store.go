package main

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"sync"
	"time"
)

// Todo là một công việc cần làm.
type Todo struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ErrNotFound được trả về khi không có todo với ID yêu cầu.
// Handler kiểm tra bằng errors.Is để map sang HTTP 404.
var ErrNotFound = errors.New("todo not found")

// ListFilter lọc danh sách. Done == nil nghĩa là không lọc.
type ListFilter struct {
	Done *bool
}

// Store là interface lưu trữ — handler chỉ phụ thuộc vào interface này, nên có thể
// thay bằng PostgreSQL/SQLite sau này mà không sửa handler, và dễ fake trong test.
// Mọi method nhận context để implementation thật có thể hủy truy vấn.
type Store interface {
	List(ctx context.Context, f ListFilter) ([]Todo, error)
	Get(ctx context.Context, id int64) (Todo, error)
	Create(ctx context.Context, t Todo) (Todo, error)
	Update(ctx context.Context, t Todo) (Todo, error)
	Delete(ctx context.Context, id int64) error
}

// MemoryStore là Store trong bộ nhớ, an toàn khi dùng đồng thời
// (net/http phục vụ mỗi request trong một goroutine riêng).
type MemoryStore struct {
	mu     sync.RWMutex // nhiều reader cùng lúc, writer độc quyền
	todos  map[int64]Todo
	nextID int64
}

// NewMemoryStore tạo store rỗng.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{todos: make(map[int64]Todo), nextID: 1}
}

// List trả về các todo theo ID tăng dần.
func (s *MemoryStore) List(_ context.Context, f ListFilter) ([]Todo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Todo, 0, len(s.todos)) // không nil → JSON là [] thay vì null
	for _, t := range s.todos {
		if f.Done != nil && t.Done != *f.Done {
			continue
		}
		out = append(out, t)
	}
	slices.SortFunc(out, func(a, b Todo) int { return cmp.Compare(a.ID, b.ID) })
	return out, nil
}

// Get lấy một todo.
func (s *MemoryStore) Get(_ context.Context, id int64) (Todo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.todos[id]
	if !ok {
		return Todo{}, ErrNotFound
	}
	return t, nil // Todo là giá trị → caller nhận bản sao, không sửa được dữ liệu trong store
}

// Create gán ID mới và lưu.
func (s *MemoryStore) Create(_ context.Context, t Todo) (Todo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t.ID = s.nextID
	s.nextID++
	s.todos[t.ID] = t
	return t, nil
}

// Update ghi đè todo đã tồn tại.
func (s *MemoryStore) Update(_ context.Context, t Todo) (Todo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.todos[t.ID]; !ok {
		return Todo{}, ErrNotFound
	}
	s.todos[t.ID] = t
	return t, nil
}

// Delete xoá todo.
func (s *MemoryStore) Delete(_ context.Context, id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.todos[id]; !ok {
		return ErrNotFound
	}
	delete(s.todos, id)
	return nil
}

// Kiểm tra lúc compile rằng *MemoryStore implement Store.
var _ Store = (*MemoryStore)(nil)
