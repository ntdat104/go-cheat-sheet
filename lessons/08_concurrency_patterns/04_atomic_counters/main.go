// Bài 08.04 — Atomic Counters
// Nguồn: https://gobyexample.com/atomic-counters (mở rộng thêm)
// Chạy:  go run ./lessons/08_concurrency_patterns/04_atomic_counters
//
// Mục tiêu:
//   - Dùng các kiểu atomic có kiểu (typed): atomic.Int64, atomic.Uint64, atomic.Bool, atomic.Pointer[T].
//   - Hiểu vì sao `n++` từ nhiều goroutine là data race.
//   - Dùng CompareAndSwap (CAS) để cập nhật có điều kiện (vd. giữ giá trị max).
//   - Biết giới hạn: atomic chỉ an toàn cho MỘT biến; nhiều biến liên quan thì cần mutex.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// Config minh họa atomic.Pointer: hoán đổi cả cấu hình một cách nguyên tử.
type Config struct {
	Version int
	Name    string
}

// Stats nhúng biến atomic trong struct.
// TIP: atomic.Int64 có sẵn padding/căn lề 64-bit đúng cả trên kiến trúc 32-bit,
// còn int64 thường + atomic.AddInt64 thì phải tự lo căn lề — lý do nên dùng kiểu typed.
type Stats struct {
	requests atomic.Int64
	errors   atomic.Int64
}

// storeMax cập nhật max = v nếu v lớn hơn, bằng vòng lặp CAS kinh điển:
// đọc giá trị cũ, tính giá trị mới, CAS; nếu goroutine khác chen vào (CAS fail) thì thử lại.
func storeMax(m *atomic.Int64, v int64) {
	for {
		old := m.Load()
		if v <= old {
			return // không cần cập nhật
		}
		if m.CompareAndSwap(old, v) {
			return // thành công
		}
		// CAS thất bại => giá trị đã bị đổi giữa Load và CAS; lặp lại.
	}
}

func main() {
	/* ======================= 1. Bộ đếm atomic (gobyexample) ======================= */
	fmt.Println("==== 1. atomic.Uint64 ====")
	var ops atomic.Uint64 // zero value = 0, dùng ngay

	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			for range 1000 {
				ops.Add(1) // tăng nguyên tử
			}
		})
	}
	wg.Wait()
	// Load đọc nguyên tử — an toàn kể cả khi goroutine khác đang Add.
	fmt.Println("ops:", ops.Load()) // Output: ops: 50000

	// GOTCHA: nếu dùng `var ops uint64` rồi `ops++` trong goroutine, kết quả thường
	// < 50000 và thay đổi mỗi lần chạy; `go run -race` sẽ báo DATA RACE.
	// `ops++` thực chất là 3 bước: đọc - cộng - ghi; hai goroutine có thể đọc cùng giá trị.

	/* ======================= 2. API kiểu cũ vs kiểu typed ======================= */
	fmt.Println("==== 2. API kiểu cũ ====")
	var legacy int64
	atomic.AddInt64(&legacy, 5)
	fmt.Println(atomic.LoadInt64(&legacy)) // Output: 5
	// GOTCHA: với API kiểu cũ, chỉ cần MỘT chỗ truy cập thường (legacy = 0, legacy++)
	// là có data race. Kiểu typed (atomic.Int64) không cho truy cập thường => khó sai hơn.

	/* ======================= 3. Các thao tác: Store, Swap, CompareAndSwap ======================= */
	fmt.Println("==== 3. Store / Swap / CAS ====")
	var n atomic.Int64
	n.Store(10)
	old := n.Swap(20)                    // ghi giá trị mới, trả về giá trị cũ
	fmt.Println(old, n.Load())           // Output: 10 20
	fmt.Println(n.CompareAndSwap(5, 1))  // Output: false   (giá trị hiện tại là 20, không phải 5)
	fmt.Println(n.CompareAndSwap(20, 1)) // Output: true
	fmt.Println(n.Load())                // Output: 1
	fmt.Println(n.Add(-3))               // Output: -2   (Add trả về giá trị MỚI)

	/* ======================= 4. CAS loop: giữ giá trị lớn nhất ======================= */
	fmt.Println("==== 4. CAS loop: max ====")
	var maxVal atomic.Int64
	var wg2 sync.WaitGroup
	for i := range 100 {
		wg2.Go(func() { storeMax(&maxVal, int64(i*7%101)) })
	}
	wg2.Wait()
	fmt.Println("max =", maxVal.Load()) // Output: max = 100

	/* ======================= 5. atomic.Bool: chạy đúng một lần / cờ dừng ======================= */
	fmt.Println("==== 5. atomic.Bool ====")
	var started atomic.Bool
	var winners atomic.Int32
	var wg3 sync.WaitGroup
	for range 10 {
		wg3.Go(func() {
			// CompareAndSwap(false, true) chỉ thành công với ĐÚNG MỘT goroutine.
			if started.CompareAndSwap(false, true) {
				winners.Add(1)
			}
		})
	}
	wg3.Wait()
	fmt.Println("số goroutine thắng:", winners.Load()) // Output: số goroutine thắng: 1

	/* ======================= 6. atomic.Pointer[T]: hot-reload cấu hình ======================= */
	fmt.Println("==== 6. atomic.Pointer ====")
	var cfg atomic.Pointer[Config]
	cfg.Store(&Config{Version: 1, Name: "v1"})
	// Reader đọc snapshot không cần lock; writer thay cả con trỏ.
	cfg.Store(&Config{Version: 2, Name: "v2"})
	c := cfg.Load()
	fmt.Println(c.Version, c.Name) // Output: 2 v2
	// GOTCHA: KHÔNG được sửa object sau khi Store (cfg.Load().Name = "x" là race).
	// Hãy coi object là bất biến (immutable): muốn đổi thì tạo bản mới rồi Store.

	/* ======================= 7. Struct chứa atomic ======================= */
	fmt.Println("==== 7. Struct chứa atomic ====")
	var s Stats
	var wg4 sync.WaitGroup
	for i := range 20 {
		wg4.Go(func() {
			s.requests.Add(1)
			if i%5 == 0 {
				s.errors.Add(1)
			}
		})
	}
	wg4.Wait()
	fmt.Println("requests:", s.requests.Load(), "errors:", s.errors.Load()) // Output: requests: 20 errors: 4

	// GOTCHA: đọc requests rồi đọc errors là HAI thao tác riêng — giữa chúng giá trị
	// có thể đổi, nên tỉ lệ errors/requests tính lúc đang chạy có thể "lệch".
	// Cần snapshot nhất quán nhiều biến => dùng mutex (bài 05).
	//
	// GOTCHA: atomic.Int64 cũng chứa noCopy — đừng copy Stats (go vet copylocks bắt được).
	//
	// TIP: thứ tự ưu tiên thường là: channel/mutex cho logic, atomic cho bộ đếm/cờ
	// hot-path đơn giản. Atomic khó lập luận đúng sai hơn khi phối hợp nhiều biến.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Thay ops bằng `var ops uint64` + `ops++`, chạy `go run -race` và đọc báo cáo race.
//   2. Viết storeMin tương tự storeMax.
//   3. Dùng atomic.Int64 làm ID generator: NextID() trả về 1, 2, 3... an toàn đa luồng.
