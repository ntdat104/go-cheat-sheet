// Bài 07.01 — Goroutines
// Nguồn: https://gobyexample.com/goroutines (mở rộng thêm)
// Chạy:  go run ./lessons/07_concurrency_basics/01_goroutines
//
// Mục tiêu:
//   - Biết cách khởi chạy goroutine bằng từ khoá `go` (với hàm có tên và hàm ẩn danh).
//   - Hiểu goroutine khác OS thread thế nào, GOMAXPROCS là gì.
//   - Hiểu: khi main() return, MỌI goroutine khác bị giết ngay lập tức.
//   - Hiểu vì sao dùng time.Sleep để "chờ" là SAI, và cách đúng: sync.WaitGroup / channel.
package main

import (
	"fmt"
	"runtime"
	"sync"
)

// f in ra 3 dòng, kèm tên người gọi để ta phân biệt chạy trực tiếp hay trong goroutine.
func f(from string) {
	for i := range 3 { // Go 1.22: range over int
		fmt.Println(from, ":", i)
	}
}

func main() {
	/* ======================= 1. Gọi đồng bộ vs goroutine ======================= */
	fmt.Println("==== 1. Gọi đồng bộ vs goroutine ====")

	// Gọi hàm bình thường: chạy đồng bộ (synchronous), xong mới đi tiếp.
	f("direct")
	// Output:
	// direct : 0
	// direct : 1
	// direct : 2

	// `go f(...)` khởi chạy f trong một goroutine mới — chạy đồng thời (concurrently)
	// với goroutine đang gọi. Câu lệnh `go` trả về NGAY, không chờ f chạy xong.
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		f("goroutine")
	}()

	// Goroutine với hàm ẩn danh (anonymous function). Tham số "going" được
	// tính (evaluate) NGAY tại thời điểm câu lệnh `go`, không phải lúc goroutine chạy.
	wg.Add(1)
	go func(msg string) {
		defer wg.Done()
		fmt.Println(msg)
	}("going")

	// Bản gốc gobyexample dùng time.Sleep(time.Second) để chờ. Ở đây ta dùng
	// WaitGroup — lý do xem section 4.
	wg.Wait()
	fmt.Println("done")
	// Output (ví dụ — thứ tự giữa các goroutine KHÔNG xác định):
	// goroutine : 0
	// going
	// goroutine : 1
	// goroutine : 2
	// done

	/* ======================= 2. Goroutine vs OS thread ======================= */
	fmt.Println("==== 2. Goroutine vs OS thread ====")
	// - OS thread: do hệ điều hành quản lý, stack cố định cỡ ~1–8MB, tạo/chuyển ngữ cảnh tốn kém
	//   (phải vào kernel).
	// - Goroutine: do Go runtime quản lý, stack khởi đầu chỉ ~2KB và TỰ GIÃN khi cần,
	//   tạo rất rẻ (vài trăm ns), chuyển ngữ cảnh ở user space.
	// - Runtime dùng mô hình M:N — nhiều goroutine (G) được lập lịch (schedule) lên
	//   một số ít OS thread (M) thông qua các "processor" logic (P).
	// => Chạy 100.000 goroutine là chuyện bình thường; 100.000 thread thì không.
	var wg2 sync.WaitGroup
	const n = 100_000
	results := make([]int, n)
	for i := range n {
		wg2.Add(1)
		go func() {
			defer wg2.Done()
			results[i] = i * 2 // mỗi goroutine ghi vào ô RIÊNG → không data race
		}()
	}
	wg2.Wait()
	fmt.Println("đã chạy", n, "goroutine, results[n-1] =", results[n-1])
	// Output: đã chạy 100000 goroutine, results[n-1] = 199998

	// TIP: Từ Go 1.22, biến vòng lặp `i` là biến MỚI cho mỗi vòng lặp (per-iteration),
	// nên closure ở trên bắt đúng giá trị i. Trước Go 1.22 phải viết `i := i` hoặc
	// truyền i làm tham số — bạn vẫn sẽ gặp kiểu code cũ này trong nhiều codebase.

	/* ======================= 3. GOMAXPROCS và NumGoroutine ======================= */
	fmt.Println("==== 3. GOMAXPROCS và NumGoroutine ====")
	// GOMAXPROCS = số P = số goroutine tối đa chạy SONG SONG (parallel) thật sự cùng lúc.
	// Mặc định = số CPU logic (từ Go 1.25 còn tôn trọng giới hạn CPU của cgroup trong container).
	// runtime.GOMAXPROCS(0) chỉ ĐỌC giá trị hiện tại, không đổi.
	fmt.Println("NumCPU     =", runtime.NumCPU())       // Output (ví dụ): NumCPU     = 8
	fmt.Println("GOMAXPROCS =", runtime.GOMAXPROCS(0))  // Output (ví dụ): GOMAXPROCS = 8
	fmt.Println("goroutines =", runtime.NumGoroutine()) // Output (ví dụ): goroutines = 1
	// Concurrency (đồng thời) ≠ Parallelism (song song):
	//   - Concurrency: CẤU TRÚC chương trình thành nhiều việc độc lập đan xen nhau.
	//   - Parallelism: THỰC THI nhiều việc cùng một thời điểm trên nhiều CPU.
	// Với GOMAXPROCS=1 chương trình vẫn concurrent, chỉ là không parallel.
	// Thử: GOMAXPROCS=1 go run ./lessons/07_concurrency_basics/01_goroutines

	/* ======================= 4. main thoát → goroutine chết ======================= */
	fmt.Println("==== 4. main thoát → goroutine chết; vì sao Sleep là sai ====")
	// GOTCHA: Khi hàm main return, chương trình KẾT THÚC NGAY — các goroutine khác
	// bị huỷ giữa chừng, không chạy defer, không có cảnh báo gì cả. Ví dụ:
	//
	//     func main() {
	//         go fmt.Println("có thể không bao giờ được in")
	//     }   // main return luôn → thường không in gì
	//
	// Người mới hay "chữa cháy" bằng time.Sleep(time.Second). Đó là SAI vì:
	//   1. Ngủ quá ngắn → goroutine chưa xong (máy chậm, CI tải cao) → mất kết quả, test flaky.
	//   2. Ngủ quá dài → lãng phí thời gian vô ích.
	//   3. Sleep KHÔNG tạo quan hệ happens-before (xảy ra trước) theo memory model → đọc
	//      dữ liệu goroutine ghi vẫn là data race dù "trông có vẻ chạy đúng".
	// Cách đúng: chờ bằng cơ chế đồng bộ — sync.WaitGroup hoặc channel (bài 07.04).
	fast := make(chan string)
	go func() {
		fast <- "kết quả từ goroutine"
	}()
	fmt.Println(<-fast) // nhận từ channel = chờ đúng lúc goroutine gửi xong
	// Output: kết quả từ goroutine

	/* ======================= 5. sync.WaitGroup (cổ điển và Go 1.25) ======================= */
	fmt.Println("==== 5. sync.WaitGroup ====")
	// Kiểu cổ điển: Add trước khi `go`, Done (thường bằng defer) khi xong, Wait để chờ.
	var mu sync.Mutex
	total := 0
	var wg3 sync.WaitGroup
	for i := 1; i <= 10; i++ {
		wg3.Add(1) // GOTCHA: Add phải gọi TRƯỚC `go`, không phải bên trong goroutine
		go func() {
			defer wg3.Done()
			mu.Lock()
			total += i
			mu.Unlock()
		}()
	}
	wg3.Wait()
	fmt.Println("total =", total) // Output: total = 55

	// Go 1.25: wg.Go(f) gộp Add(1) + go + defer Done() — gọn và khó quên hơn.
	var wg4 sync.WaitGroup
	squares := make([]int, 5)
	for i := range 5 {
		wg4.Go(func() {
			squares[i] = i * i
		})
	}
	wg4.Wait()
	fmt.Println("squares =", squares) // Output: squares = [0 1 4 9 16]

	// GOTCHA: Đừng copy WaitGroup (truyền theo giá trị) — luôn dùng con trỏ *sync.WaitGroup
	// khi truyền vào hàm. `go vet` (copylocks) sẽ cảnh báo.
	// TIP: Để chờ + gom lỗi đầu tiên, dùng golang.org/x/sync/errgroup (ngoài stdlib) — sẽ gặp ở chặng 08.

	/* ======================= 6. Panic trong goroutine ======================= */
	fmt.Println("==== 6. Panic trong goroutine ====")
	// GOTCHA: panic không được recover trong BẤT KỲ goroutine nào sẽ làm sập CẢ chương trình.
	// recover() chỉ bắt được panic của chính goroutine đó → phải defer recover bên trong goroutine.
	var wg5 sync.WaitGroup
	wg5.Go(func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println("recovered:", r)
			}
		}()
		var m map[string]int
		m["x"] = 1 // panic: assignment to entry in nil map
	})
	wg5.Wait()
	// Output: recovered: assignment to entry in nil map
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Ở section 1, bỏ wg.Wait() đi. Chạy vài lần — dòng "goroutine : x" có còn in đủ không?
//   2. Chạy với GOMAXPROCS=1 và so sánh thứ tự output của section 1.
//   3. Ở section 5, bỏ mu.Lock()/Unlock() rồi chạy `go run -race ...` để xem race detector báo lỗi.
