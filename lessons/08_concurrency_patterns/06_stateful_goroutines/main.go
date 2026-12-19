// Bài 08.06 — Stateful Goroutines
// Nguồn: https://gobyexample.com/stateful-goroutines (mở rộng thêm)
// Chạy:  go run ./lessons/08_concurrency_patterns/06_stateful_goroutines
//
// Mục tiêu:
//   - Hiểu mô hình "một goroutine sở hữu state" (owner goroutine / actor).
//   - "Don't communicate by sharing memory; share memory by communicating."
//   - Đóng gói mô hình này thành type có API gọn, dừng được bằng context.
//   - Biết khi nào chọn mutex, khi nào chọn goroutine sở hữu state.
package main

import (
	"context"
	"fmt"
	"math/rand/v2"
	"sync"
	"sync/atomic"
	"time"
)

// readOp / writeOp đóng gói một yêu cầu và kênh để goroutine sở hữu trả lời.
type readOp struct {
	key  int
	resp chan int
}
type writeOp struct {
	key  int
	val  int
	resp chan bool
}

// ---------- Phiên bản đóng gói: Store do một goroutine sở hữu ----------

// Store che giấu kênh bên trong; người dùng chỉ thấy Get/Set như API thường.
type Store struct {
	reads  chan readOp
	writes chan writeOp
	done   chan struct{} // đóng khi goroutine sở hữu đã thoát
}

// NewStore khởi chạy goroutine sở hữu; nó thoát khi ctx bị hủy.
func NewStore(ctx context.Context) *Store {
	s := &Store{
		reads:  make(chan readOp),
		writes: make(chan writeOp),
		done:   make(chan struct{}),
	}
	go func() {
		defer close(s.done)
		state := make(map[int]int) // CHỈ goroutine này chạm vào state => không cần lock
		for {
			select {
			case r := <-s.reads:
				r.resp <- state[r.key]
			case w := <-s.writes:
				state[w.key] = w.val
				w.resp <- true
			case <-ctx.Done():
				return
			}
		}
	}()
	return s
}

// Get gửi yêu cầu đọc. Trả về false nếu store đã dừng.
func (s *Store) Get(key int) (int, bool) {
	r := readOp{key: key, resp: make(chan int, 1)} // buffer 1: owner không bao giờ bị block khi trả lời
	select {
	case s.reads <- r:
		return <-r.resp, true
	case <-s.done:
		return 0, false
	}
}

func (s *Store) Set(key, val int) bool {
	w := writeOp{key: key, val: val, resp: make(chan bool, 1)}
	select {
	case s.writes <- w:
		return <-w.resp
	case <-s.done:
		return false
	}
}

// ---------- Cùng chức năng nhưng bằng mutex, để so sánh ----------

type MutexStore struct {
	mu    sync.Mutex
	state map[int]int
}

func (m *MutexStore) Get(k int) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.state[k]
}

func (m *MutexStore) Set(k, v int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.state[k] = v
}

func main() {
	/* ======================= 1. Bản gốc gobyexample ======================= */
	fmt.Println("==== 1. Goroutine sở hữu state ====")
	var readOps, writeOps atomic.Uint64

	reads := make(chan readOp)
	writes := make(chan writeOp)
	ctx, cancel := context.WithCancel(context.Background())

	// Goroutine sở hữu state: lặp select trên reads/writes và trả lời qua resp.
	go func() {
		state := make(map[int]int)
		for {
			select {
			case read := <-reads:
				read.resp <- state[read.key]
			case write := <-writes:
				state[write.key] = write.val
				write.resp <- true
			case <-ctx.Done(): // bản gốc chạy mãi; ta thêm đường thoát
				return
			}
		}
	}()

	var wg sync.WaitGroup
	// 100 goroutine đọc.
	for range 100 {
		wg.Go(func() {
			for ctx.Err() == nil {
				read := readOp{key: rand.IntN(5), resp: make(chan int)}
				select {
				case reads <- read:
				case <-ctx.Done():
					return
				}
				<-read.resp
				readOps.Add(1)
				time.Sleep(time.Millisecond)
			}
		})
	}
	// 10 goroutine ghi.
	for range 10 {
		wg.Go(func() {
			for ctx.Err() == nil {
				write := writeOp{key: rand.IntN(5), val: rand.IntN(100), resp: make(chan bool)}
				select {
				case writes <- write:
				case <-ctx.Done():
					return
				}
				<-write.resp
				writeOps.Add(1)
				time.Sleep(time.Millisecond)
			}
		})
	}

	time.Sleep(300 * time.Millisecond) // bản gốc: 1s
	cancel()
	wg.Wait()                                 // khác bản gốc: chờ mọi goroutine thoát sạch sẽ
	fmt.Println("readOps:", readOps.Load())   // Output (ví dụ): readOps: 25000
	fmt.Println("writeOps:", writeOps.Load()) // Output (ví dụ): writeOps: 2500

	// GOTCHA: trong bản gốc, resp là kênh unbuffered và người gửi luôn chờ đọc,
	// nên ổn. Nhưng nếu người gửi có thể bỏ đi (timeout) mà resp unbuffered,
	// goroutine sở hữu sẽ block mãi khi trả lời => cả hệ thống đứng.
	// Đó là lý do Store bên dưới dùng resp buffer 1.

	/* ======================= 2. Đóng gói thành type ======================= */
	fmt.Println("==== 2. Store đóng gói ====")
	ctx2, cancel2 := context.WithCancel(context.Background())
	store := NewStore(ctx2)
	var wg2 sync.WaitGroup
	for i := range 10 {
		wg2.Go(func() { store.Set(i, i*i) })
	}
	wg2.Wait()
	v, ok := store.Get(7)
	fmt.Println(v, ok) // Output: 49 true

	cancel2()
	<-store.done // chờ owner thoát
	_, ok = store.Get(7)
	fmt.Println("sau khi dừng:", ok) // Output: sau khi dừng: false

	/* ======================= 3. So sánh với mutex ======================= */
	fmt.Println("==== 3. Mutex vs goroutine sở hữu ====")
	ms := &MutexStore{state: map[int]int{}}
	ms.Set(1, 10)
	fmt.Println(ms.Get(1)) // Output: 10

	// Khi nào dùng cái nào?
	//
	// Mutex hợp khi:
	//   - state nhỏ, thao tác ngắn (cache, counter, map đăng ký) — đơn giản, nhanh hơn;
	//   - nhiều reader (RWMutex).
	// Goroutine sở hữu (channel) hợp khi:
	//   - state gắn với vòng đời/hoạt động nền (timer, kết nối, retry, batching);
	//   - cần select đồng thời nhiều nguồn sự kiện (request, tick, ctx.Done());
	//   - cần chuyển QUYỀN SỞ HỮU dữ liệu giữa các stage (pipeline);
	//   - quản lý nhiều mutex lồng nhau dễ sai/deadlock.
	//
	// TIP: Go proverb "Don't communicate by sharing memory; share memory by
	// communicating" là hướng dẫn thiết kế, không phải luật cấm mutex. Chính
	// gobyexample kết luận: chọn cách nào khiến tính đúng đắn dễ lập luận nhất.
	//
	// GOTCHA: mỗi thao tác qua channel tốn hai lần chuyển goroutine (gửi + nhận trả lời),
	// chậm hơn mutex vài lần. Với hot path đơn giản, mutex thắng.
	//
	// GOTCHA: owner goroutine là một điểm nghẽn tuần tự (serialization point) —
	// mọi thao tác xếp hàng qua một goroutine duy nhất.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Thêm method Delete(key) và Len() vào Store.
//   2. Cho goroutine sở hữu một time.Ticker để mỗi 50ms in số key — điều mà mutex khó làm gọn.
//   3. Viết benchmark so sánh Store.Get với MutexStore.Get.
