// Bài 08.09 — Các primitive khác của package sync
// Nguồn: bổ sung
// Chạy:  go run ./lessons/08_concurrency_patterns/09_sync_primitives
//
// Mục tiêu:
//   - sync.Once, và các helper Go 1.21: sync.OnceFunc, sync.OnceValue, sync.OnceValues.
//   - sync.Cond: chờ một điều kiện trên state được bảo vệ bởi mutex (hiếm dùng).
//   - sync.Pool: tái sử dụng object tạm để giảm áp lực GC.
//   - sync.Map: map đa luồng chuyên dụng — và khi nào KHÔNG nên dùng.
package main

import (
	"bytes"
	"fmt"
	"sort"
	"strconv"
	"sync"
	"sync/atomic"
)

// ---------- sync.Once: khởi tạo lười (lazy init) ----------

type Config struct{ DSN string }

var (
	cfgOnce sync.Once
	cfg     *Config
	loads   atomic.Int32
)

func getConfig() *Config {
	cfgOnce.Do(func() {
		loads.Add(1) // chỉ chạy đúng một lần dù bao nhiêu goroutine gọi
		cfg = &Config{DSN: "postgres://localhost/app"}
	})
	return cfg
}

// Cách Go 1.21: OnceValue gói gọn biến + Once + hàm vào một giá trị hàm.
var loadConfig = sync.OnceValue(func() *Config {
	return &Config{DSN: "postgres://localhost/app"}
})

// OnceValues cho hàm trả (giá trị, lỗi).
var parsePort = sync.OnceValues(func() (int, error) {
	return strconv.Atoi("8080")
})

// ---------- sync.Pool ----------

var bufPool = sync.Pool{
	// New được gọi khi pool rỗng.
	New: func() any { return new(bytes.Buffer) },
}

func render(name string) string {
	buf := bufPool.Get().(*bytes.Buffer)
	buf.Reset()            // GOTCHA: object lấy ra có thể còn dữ liệu cũ — luôn Reset
	defer bufPool.Put(buf) // trả lại để lần sau dùng tiếp
	buf.WriteString("hello, ")
	buf.WriteString(name)
	return buf.String() // String() tạo bản sao => an toàn sau khi Put
}

// ---------- sync.Cond: hàng đợi có giới hạn ----------

// Queue là hàng đợi chặn (blocking): Pop chờ khi rỗng.
// (Trong Go, channel có buffer làm được việc này gọn hơn; Cond chỉ đáng dùng khi
// điều kiện chờ phức tạp hoặc cần Broadcast cho nhiều goroutine.)
type Queue struct {
	mu    sync.Mutex
	cond  *sync.Cond
	items []int
}

func NewQueue() *Queue {
	q := &Queue{}
	q.cond = sync.NewCond(&q.mu) // Cond gắn với chính mutex bảo vệ state
	return q
}

func (q *Queue) Push(v int) {
	q.mu.Lock()
	q.items = append(q.items, v)
	q.mu.Unlock()
	q.cond.Signal() // đánh thức MỘT goroutine đang Wait
}

func (q *Queue) Pop() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	// GOTCHA: luôn Wait trong vòng FOR, không phải IF: khi được đánh thức, điều kiện
	// có thể đã bị goroutine khác "giành" mất (spurious/stolen wakeup).
	for len(q.items) == 0 {
		q.cond.Wait() // tự Unlock, ngủ, rồi Lock lại khi thức dậy
	}
	v := q.items[0]
	q.items = q.items[1:]
	return v
}

func main() {
	/* ======================= 1. sync.Once ======================= */
	fmt.Println("==== 1. sync.Once ====")
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() { _ = getConfig() })
	}
	wg.Wait()
	fmt.Println("số lần load:", loads.Load(), getConfig().DSN) // Output: số lần load: 1 postgres://localhost/app
	// GOTCHA: nếu hàm trong Do panic, Once vẫn coi là "đã chạy" — các lần sau KHÔNG chạy lại.
	// GOTCHA: gọi cfgOnce.Do bên trong chính hàm của Do => deadlock.

	/* ======================= 2. OnceFunc / OnceValue / OnceValues (Go 1.21) ======================= */
	fmt.Println("==== 2. OnceFunc / OnceValue / OnceValues ====")
	fmt.Println(loadConfig() == loadConfig()) // Output: true   (cùng một con trỏ)
	port, err := parsePort()
	fmt.Println(port, err) // Output: 8080 <nil>

	cleanup := sync.OnceFunc(func() { fmt.Println("dọn dẹp chạy 1 lần") })
	cleanup()
	cleanup() // không in gì
	// Output: dọn dẹp chạy 1 lần
	// TIP: khác Once.Do, nếu f panic thì hàm trả về từ OnceFunc/OnceValue sẽ panic
	// lại với cùng giá trị ở MỌI lần gọi sau — không âm thầm trả về zero value.

	/* ======================= 3. sync.Pool ======================= */
	fmt.Println("==== 3. sync.Pool ====")
	var wg2 sync.WaitGroup
	out := make([]string, 4)
	for i, name := range []string{"an", "binh", "chi", "dung"} {
		wg2.Go(func() { out[i] = render(name) })
	}
	wg2.Wait()
	fmt.Println(out) // Output: [hello, an hello, binh hello, chi hello, dung]
	// GOTCHA: Pool KHÔNG phải cache: GC có thể xóa object trong pool bất kỳ lúc nào.
	// Chỉ dùng cho object TẠM, tái tạo được (buffer, encoder...).
	// GOTCHA: đừng Put object quá lớn (vd. buffer đã phình 100MB) — nó sẽ chiếm RAM mãi.
	// TIP: chỉ dùng Pool khi profiler cho thấy allocation là nút cổ chai.

	/* ======================= 4. sync.Cond ======================= */
	fmt.Println("==== 4. sync.Cond ====")
	q := NewQueue()
	results := make(chan int, 3)
	var wg3 sync.WaitGroup
	for range 3 {
		wg3.Go(func() { results <- q.Pop() }) // 3 consumer chờ vì queue rỗng
	}
	for i := 1; i <= 3; i++ {
		q.Push(i * 10)
	}
	wg3.Wait()
	close(results)
	sum := 0
	for v := range results {
		sum += v
	}
	fmt.Println("tổng đã pop:", sum) // Output: tổng đã pop: 60
	// TIP: Broadcast() đánh thức TẤT CẢ goroutine đang Wait (vd. "đã sẵn sàng", "đóng cửa").
	// TIP: Cond không select được với ctx.Done() hay timeout — đó là lý do code Go
	// hiện đại thường ưu tiên channel (close(ch) chính là một "broadcast").

	/* ======================= 5. sync.Map ======================= */
	fmt.Println("==== 5. sync.Map ====")
	var m sync.Map // zero value dùng ngay; key/value kiểu any
	var wg4 sync.WaitGroup
	for i := range 5 {
		wg4.Go(func() { m.Store(i, i*i) })
	}
	wg4.Wait()

	v, ok := m.Load(3)
	fmt.Println(v, ok) // Output: 9 true

	actual, loaded := m.LoadOrStore(3, 999) // đã có => trả giá trị cũ, không ghi
	fmt.Println(actual, loaded)             // Output: 9 true

	m.Delete(0)
	var keys []int
	m.Range(func(k, v any) bool { // Range không theo thứ tự
		keys = append(keys, k.(int))
		return true // false để dừng sớm
	})
	sort.Ints(keys)
	fmt.Println(keys) // Output: [1 2 3 4]

	// CompareAndSwap / Swap / LoadAndDelete cũng có (Go 1.20).
	fmt.Println(m.CompareAndSwap(1, 1, 100)) // Output: true
	v1, _ := m.Load(1)
	fmt.Println(v1) // Output: 100

	// Khi nào dùng sync.Map? Theo doc, nó tối ưu cho 2 trường hợp:
	//   (1) key chỉ ghi một lần nhưng đọc rất nhiều (cache chỉ tăng thêm);
	//   (2) nhiều goroutine đọc/ghi các tập key KHÔNG giao nhau.
	// Ngoài ra, map thường + Mutex/RWMutex là lựa chọn đúng: có kiểu tĩnh, dễ đọc,
	// và cho phép thao tác nhiều key trong cùng một lock.
	// GOTCHA: sync.Map mất type safety (any) — cần type assertion khi đọc.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Cho hàm trong cfgOnce.Do panic (có recover ở ngoài), gọi getConfig lần 2 xem cfg ra sao.
//   2. Viết TypedMap[K comparable, V any] bọc sync.Map với Load/Store có kiểu.
//   3. Thay Queue dùng Cond bằng channel có buffer và so sánh độ dài code.
