// Bài 08.05 — Mutexes
// Nguồn: https://gobyexample.com/mutexes (mở rộng thêm)
// Chạy:  go run ./lessons/08_concurrency_patterns/05_mutexes
//
// Mục tiêu:
//   - Bảo vệ trạng thái phức tạp (map, nhiều field) bằng sync.Mutex.
//   - Dùng sync.RWMutex khi đọc nhiều, ghi ít.
//   - Không copy mutex (go vet copylocks), luôn dùng receiver con trỏ.
//   - Giữ lock ngắn: không làm I/O, không gọi callback lạ khi đang giữ lock.
package main

import (
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"
)

// Container giữ một map các bộ đếm. Vì cập nhật từ nhiều goroutine,
// ta thêm một Mutex để đồng bộ truy cập.
//
// TIP: đặt mutex ngay TRÊN các field mà nó bảo vệ — quy ước giúp người đọc biết
// field nào cần lock.
// GOTCHA: mutex không được copy => struct chứa mutex phải truyền bằng con trỏ.
type Container struct {
	mu       sync.Mutex
	counters map[string]int
}

func (c *Container) inc(name string) {
	c.mu.Lock()
	defer c.mu.Unlock() // defer đảm bảo Unlock kể cả khi panic/return sớm
	c.counters[name]++
}

// Snapshot trả về BẢN SAO của map. Trả thẳng c.counters ra ngoài sẽ để lộ map
// cho người gọi đọc/ghi mà không có lock => race.
func (c *Container) Snapshot() map[string]int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return maps.Clone(c.counters)
}

// Cache dùng RWMutex: nhiều reader đọc đồng thời (RLock), writer độc quyền (Lock).
type Cache struct {
	mu   sync.RWMutex
	data map[string]string
}

func NewCache() *Cache { return &Cache{data: make(map[string]string)} }

func (c *Cache) Get(k string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.data[k]
	return v, ok
}

func (c *Cache) Set(k, v string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[k] = v
}

// GetOrCompute minh họa "giữ lock ngắn": tính toán đắt đỏ (I/O, gọi mạng)
// làm NGOÀI lock, chỉ lock lúc đọc/ghi map.
func (c *Cache) GetOrCompute(k string, compute func(string) string) string {
	if v, ok := c.Get(k); ok {
		return v
	}
	v := compute(k) // KHÔNG giữ lock ở đây — các Get khác vẫn chạy được

	c.mu.Lock()
	defer c.mu.Unlock()
	// Kiểm tra lại: goroutine khác có thể đã Set trong lúc ta compute.
	if existing, ok := c.data[k]; ok {
		return existing
	}
	c.data[k] = v
	return v
}

// GOTCHA: hàm này nhận Container BẰNG GIÁ TRỊ => copy cả mutex.
// `go vet` báo: "byValue passes lock by value: Container contains sync.Mutex".
// (Để file vẫn vet sạch, ta chỉ để nó trong comment.)
//
//   func byValue(c Container) { c.inc("a") }

func main() {
	/* ======================= 1. Mutex bảo vệ map (gobyexample) ======================= */
	fmt.Println("==== 1. Mutex bảo vệ map ====")
	c := Container{
		// Zero value của Mutex dùng được ngay, không cần khởi tạo.
		counters: map[string]int{"a": 0, "b": 0},
	}

	var wg sync.WaitGroup
	doIncrement := func(name string, n int) {
		for range n {
			c.inc(name)
		}
	}
	// 3 goroutine dùng chung Container; 2 trong số đó cùng tăng "a".
	wg.Go(func() { doIncrement("a", 10000) })
	wg.Go(func() { doIncrement("a", 10000) })
	wg.Go(func() { doIncrement("b", 10000) })
	wg.Wait()
	fmt.Println(c.counters) // Output: map[a:20000 b:10000]

	// GOTCHA: map trong Go KHÔNG an toàn đa luồng. Ghi đồng thời không lock thường
	// làm runtime crash với "fatal error: concurrent map writes" (không recover được).

	snap := c.Snapshot()
	snap["a"] = -1               // sửa bản sao không ảnh hưởng bản gốc
	fmt.Println(c.counters["a"]) // Output: 20000

	/* ======================= 2. RWMutex: đọc nhiều, ghi ít ======================= */
	fmt.Println("==== 2. RWMutex ====")
	cache := NewCache()
	cache.Set("lang", "go")
	var wg2 sync.WaitGroup
	hits := make([]bool, 50)
	for i := range 50 {
		wg2.Go(func() {
			_, hits[i] = cache.Get("lang") // 50 reader có thể giữ RLock cùng lúc
		})
	}
	wg2.Wait()
	fmt.Println("mọi reader đều thấy:", !slices.Contains(hits, false)) // Output: mọi reader đều thấy: true

	// TIP: RWMutex chỉ có lợi khi đọc chiếm đa số VÀ đoạn đọc đủ dài. Với đoạn rất
	// ngắn, Mutex thường còn nhanh hơn (RWMutex tốn chi phí quản lý hơn). Đo bằng benchmark.
	// GOTCHA: KHÔNG "nâng cấp" RLock lên Lock: gọi Lock khi đang giữ RLock => deadlock.
	// GOTCHA: RLock đệ quy cũng nguy hiểm: nếu có writer đang chờ giữa hai lần RLock,
	// lần RLock thứ hai sẽ chờ writer, writer chờ RLock đầu => deadlock.

	/* ======================= 3. Giữ lock ngắn ======================= */
	fmt.Println("==== 3. Giữ lock ngắn ====")
	slow := func(k string) string {
		time.Sleep(50 * time.Millisecond) // giả lập gọi DB
		return "value-of-" + k
	}
	start := time.Now()
	var wg3 sync.WaitGroup
	for _, k := range []string{"x", "y", "z", "w"} {
		wg3.Go(func() { cache.GetOrCompute(k, slow) })
	}
	wg3.Wait()
	// 4 compute chạy song song vì không giữ lock khi compute => ~50ms chứ không phải ~200ms.
	fmt.Println("mất ~", time.Since(start).Round(50*time.Millisecond)) // Output (ví dụ): mất ~ 50ms
	v, _ := cache.Get("z")
	fmt.Println(v) // Output: value-of-z

	// GOTCHA: giữ lock khi gọi callback do người khác truyền vào có thể deadlock
	// nếu callback đó lại gọi method của chính struct (sync.Mutex KHÔNG reentrant —
	// Lock hai lần trong cùng goroutine là treo).

	/* ======================= 4. Quy tắc nhanh ======================= */
	fmt.Println("==== 4. Quy tắc ====")
	// TIP: Lock(); defer Unlock() là mặc định an toàn. Chỉ Unlock thủ công khi cần
	//      nhả lock giữa chừng hàm (như GetOrCompute ở trên chia thành 2 đoạn lock).
	// TIP: Mutex nhúng trong struct chưa export (field `mu`) tốt hơn nhúng ẩn danh
	//      `sync.Mutex` — nếu nhúng ẩn danh thì Lock/Unlock bị lộ ra API công khai.
	// TIP: TryLock tồn tại (Go 1.18) nhưng doc nói "correct uses are rare" — gần như
	//      luôn là dấu hiệu thiết kế sai.
	// TIP: nhiều mutex => luôn lock theo CÙNG thứ tự ở mọi nơi để tránh deadlock.
	fmt.Println("xong")
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Bỏ c.mu.Lock()/Unlock() trong inc, chạy `go run -race .` và quan sát.
//   2. Bỏ comment hàm byValue rồi chạy `go vet` để thấy cảnh báo copylocks.
//   3. Viết benchmark so sánh Mutex và RWMutex cho tỉ lệ đọc/ghi 99/1 và 50/50.
