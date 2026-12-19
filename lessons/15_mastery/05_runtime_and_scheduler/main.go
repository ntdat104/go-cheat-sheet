// Bài 15.05 — Runtime & Scheduler
// Nguồn: bổ sung
// Chạy:  go run ./lessons/15_mastery/05_runtime_and_scheduler
//
// Mục tiêu:
//   - Hiểu mô hình G-M-P của scheduler Go.
//   - Dùng runtime.NumGoroutine, GOMAXPROCS, Gosched, NumCPU.
//   - Nắm memory model "happens-before" ở mức đủ dùng.
//   - Biết cách ghi và xem execution trace bằng runtime/trace.
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/trace"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	/* ======================= 1. Mô hình G-M-P ======================= */
	fmt.Println("==== 1. Mô hình G-M-P ====")
	// G (goroutine): đơn vị công việc, stack nhỏ (~2–8KB, tự giãn), tạo rẻ (~µs).
	// M (machine):   thread của hệ điều hành thực sự chạy code.
	// P (processor): "giấy phép" chạy Go code, giữ local run queue các G sẵn sàng.
	//                Số P = GOMAXPROCS. Một M phải giữ một P mới chạy được G.
	//
	//   [global run queue]
	//        |
	//   P0 [G G G] --M0-- CPU      P1 [G G] --M1-- CPU
	//
	// - M:N scheduling: nhiều G chạy trên ít M.
	// - Work stealing: P rảnh "ăn trộm" nửa queue của P khác → cân bằng tải.
	// - Khi G gọi syscall chặn (đọc file), M bị chặn cùng G; P được "trao" cho M khác
	//   (handoff) để các G khác vẫn chạy.
	// - Network I/O dùng netpoller (epoll/kqueue): G chờ mạng KHÔNG giữ M.
	// - Preemption: từ Go 1.14, scheduler ngắt được cả vòng lặp không gọi hàm
	//   (asynchronous preemption bằng signal) sau ~10ms.
	fmt.Println("NumCPU     :", runtime.NumCPU())             // Output (ví dụ): NumCPU     : 8
	fmt.Println("GOMAXPROCS :", runtime.GOMAXPROCS(0))        // Output (ví dụ): GOMAXPROCS : 8
	fmt.Println("GOOS/GOARCH:", runtime.GOOS, runtime.GOARCH) // Output (ví dụ): GOOS/GOARCH: darwin arm64
	fmt.Println("Version    :", runtime.Version())            // Output (ví dụ): Version    : go1.26.1

	/* ======================= 2. GOMAXPROCS ======================= */
	fmt.Println("==== 2. GOMAXPROCS ====")
	// GOMAXPROCS(0) chỉ ĐỌC; GOMAXPROCS(n>0) đặt và trả giá trị cũ.
	// Mặc định = số CPU. Go 1.25+: trên Linux tự tôn trọng CPU limit của cgroup
	// (container) và tự cập nhật khi limit đổi — trước đó phải dùng automaxprocs.
	old := runtime.GOMAXPROCS(1)
	fmt.Println("đặt GOMAXPROCS=1, hiện tại:", runtime.GOMAXPROCS(0)) // Output: đặt GOMAXPROCS=1, hiện tại: 1
	runtime.GOMAXPROCS(old)
	// GOMAXPROCS=1 vẫn có concurrency (xen kẽ) nhưng không có parallelism.
	// TIP: Hầu như không cần chỉnh tay. Chỉnh bằng biến môi trường GOMAXPROCS=4.

	/* ======================= 3. NumGoroutine & rò goroutine ======================= */
	fmt.Println("==== 3. NumGoroutine ====")
	base := runtime.NumGoroutine()
	fmt.Println("lúc đầu:", base) // Output: lúc đầu: 1
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() { // Go 1.25+: Add(1) + go + defer Done() gói gọn
			<-ctx.Done() // chặn tới khi cancel
		})
	}
	time.Sleep(10 * time.Millisecond)
	fmt.Println("đang chạy thêm:", runtime.NumGoroutine()-base) // Output: đang chạy thêm: 10
	cancel()
	wg.Wait()
	// wg.Wait trả về ngay khi Done() chạy, goroutine có thể chưa thoát hẳn → chờ chút
	// để số đếm ổn định (chỉ để minh hoạ, không phải cách đồng bộ).
	time.Sleep(10 * time.Millisecond)
	fmt.Println("sau cancel   :", runtime.NumGoroutine()-base) // Output: sau cancel   : 0
	// GOTCHA: goroutine chặn mãi (chờ channel không ai gửi) = goroutine leak — không bị GC.
	// Theo dõi NumGoroutine trong metrics; trong test có thể dùng goleak (bên thứ 3) hoặc
	// so sánh NumGoroutine trước/sau; profile /debug/pprof/goroutine cho biết chúng chặn ở đâu.

	/* ======================= 4. Gosched ======================= */
	fmt.Println("==== 4. Gosched ====")
	// runtime.Gosched() nhường P cho G khác, G hiện tại quay lại run queue.
	// Hiếm khi cần trong code thật (scheduler đã preempt), chủ yếu để minh hoạ/test.
	runtime.GOMAXPROCS(1)
	var order []string
	var mu sync.Mutex
	add := func(s string) { mu.Lock(); order = append(order, s); mu.Unlock() }
	done := make(chan struct{})
	go func() {
		add("goroutine")
		close(done)
	}()
	runtime.Gosched() // với 1 P, nhường cho goroutine kia chạy trước
	add("main")
	<-done
	runtime.GOMAXPROCS(old)
	fmt.Println(order) // Output (ví dụ): [goroutine main]
	// GOTCHA: KHÔNG dùng Gosched/Sleep để đồng bộ — kết quả trên chỉ "thường" đúng.
	// Đồng bộ thật phải dùng channel, sync, atomic.

	/* ======================= 5. Memory model: happens-before ======================= */
	fmt.Println("==== 5. Memory model ====")
	// Nếu goroutine A ghi x và goroutine B đọc x mà KHÔNG có quan hệ happens-before
	// giữa chúng → data race → hành vi không xác định (đọc giá trị cũ, rách, ...).
	// Các cạnh happens-before chính:
	//   - `go f()` happens-before f bắt đầu chạy.
	//   - Gửi vào channel happens-before lần nhận tương ứng hoàn tất.
	//   - close(ch) happens-before lần nhận trả về do channel đóng.
	//   - Với unbuffered channel: lần NHẬN happens-before lần GỬI hoàn tất.
	//   - mu.Unlock() lần n happens-before mu.Lock() lần n+1 trả về.
	//   - wg.Done() happens-before wg.Wait() trả về; once.Do(f) xong happens-before mọi Do trả về.
	//   - Thao tác sync/atomic là sequentially consistent.
	var data string
	ready := make(chan struct{})
	go func() {
		data = "đã chuẩn bị" // (1) ghi
		close(ready)         // (2) close happens-before (3)
	}()
	<-ready           // (3)
	fmt.Println(data) // Output: đã chuẩn bị    (4) chắc chắn thấy (1)

	// Sai: dùng biến bool thường làm cờ → race, compiler có thể "hoist" khiến lặp mãi.
	//   var flag bool; go func(){ data = "x"; flag = true }(); for !flag {}
	// Đúng: atomic.Bool
	var flag atomic.Bool
	var payload int
	go func() {
		payload = 42
		flag.Store(true)
	}()
	for !flag.Load() {
		runtime.Gosched()
	}
	fmt.Println(payload) // Output: 42
	// TIP: luôn chạy test với `go test -race` — race detector phát hiện vi phạm lúc runtime.

	/* ======================= 6. runtime/trace ======================= */
	fmt.Println("==== 6. runtime/trace ====")
	dir, err := os.MkdirTemp("", "trace-demo-*")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	tracePath := filepath.Join(dir, "trace.out")
	f, _ := os.Create(tracePath)
	if err := trace.Start(f); err != nil {
		panic(err)
	}
	// Task/Region giúp đánh dấu các giai đoạn trong UI trace.
	tctx, task := trace.NewTask(context.Background(), "demoTask")
	var wg2 sync.WaitGroup
	for i := range 4 {
		wg2.Go(func() {
			trace.WithRegion(tctx, fmt.Sprintf("worker-%d", i), func() {
				sum := 0
				for j := range 200_000 {
					sum += j
				}
				_ = sum
			})
		})
	}
	wg2.Wait()
	task.End()
	trace.Stop()
	f.Close()
	st, _ := os.Stat(tracePath)
	fmt.Println("trace đã ghi, có dữ liệu:", st.Size() > 0) // Output: trace đã ghi, có dữ liệu: true
	// Xem trace: go tool trace trace.out   → mở trình duyệt: timeline từng P, G, GC,
	//   syscall, độ trễ scheduler, "goroutine analysis", user tasks/regions.
	// Trong test:   go test -trace trace.out
	// Trong server: import _ "net/http/pprof" → /debug/pprof/trace?seconds=5
	// Go 1.25+: trace.FlightRecorder giữ trace vài giây gần nhất trong RAM, chỉ ghi ra
	//   khi có sự cố (vd request chậm) — rất hữu ích ở production.
	// Gỡ lỗi scheduler: GODEBUG=schedtrace=1000 in trạng thái P/M/G mỗi giây.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Bỏ cancel() ở mục 3 (và wg.Wait) rồi in NumGoroutine — đó là goroutine leak.
//   2. Chạy `GODEBUG=schedtrace=200 go run ./lessons/15_mastery/05_runtime_and_scheduler`.
//   3. Bỏ `defer os.RemoveAll(dir)`, in tracePath rồi mở bằng `go tool trace`.
