// Bài 08.01 — Worker Pools
// Nguồn: https://gobyexample.com/worker-pools (mở rộng thêm)
// Chạy:  go run ./lessons/08_concurrency_patterns/01_worker_pools
//
// Mục tiêu:
//   - Dựng worker pool (nhóm worker) cổ điển: kênh jobs + kênh results + N goroutine.
//   - Biết cách đóng kênh results đúng lúc bằng WaitGroup (pattern "closer goroutine").
//   - Giữ thứ tự kết quả theo input bằng cách gắn index vào job.
//   - Xử lý lỗi từng job và dừng sớm khi cần.
package main

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"time"
)

// worker là một trong nhiều goroutine chạy song song. Nó nhận việc từ kênh jobs
// và gửi kết quả vào kênh results. Ta sleep để giả lập việc tốn thời gian.
//
// TIP: dùng kênh có hướng (directional channel) trong chữ ký hàm: `<-chan int`
// (chỉ nhận) và `chan<- int` (chỉ gửi). Trình biên dịch sẽ bắt lỗi nếu worker
// lỡ tay gửi vào jobs hay close nhầm kênh.
func worker(id int, jobs <-chan int, results chan<- int) {
	for j := range jobs { // vòng lặp kết thúc khi jobs bị close VÀ đã rút cạn
		fmt.Println("worker", id, "started  job", j)
		time.Sleep(100 * time.Millisecond) // bản gốc dùng 1s, rút ngắn cho nhanh
		fmt.Println("worker", id, "finished job", j)
		results <- j * 2
	}
}

// job/result có gắn index để ghép kết quả về đúng vị trí ban đầu.
type job struct {
	idx   int
	value int
}

type result struct {
	idx   int
	value int
	err   error
}

// process giả lập một công việc có thể lỗi.
func process(v int) (int, error) {
	if v%4 == 0 {
		return 0, fmt.Errorf("giá trị %d chia hết cho 4: %w", v, errBadInput)
	}
	return v * v, nil
}

var errBadInput = errors.New("bad input")

// orderedPool chạy fn trên mọi phần tử của inputs bằng `workers` goroutine
// và trả về slice kết quả CÙNG THỨ TỰ với inputs.
func orderedPool(inputs []int, workers int, fn func(int) (int, error)) ([]int, []error) {
	jobs := make(chan job)
	results := make(chan result)

	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() { // Go 1.25: wg.Go = Add(1) + go + defer Done()
			for j := range jobs {
				v, err := fn(j.value)
				results <- result{idx: j.idx, value: v, err: err}
			}
		})
	}

	// Producer: gửi job rồi close(jobs) để worker biết hết việc.
	go func() {
		defer close(jobs)
		for i, v := range inputs {
			jobs <- job{idx: i, value: v}
		}
	}()

	// Closer goroutine: khi mọi worker xong thì close(results)
	// để vòng `for r := range results` bên dưới kết thúc.
	go func() {
		wg.Wait()
		close(results)
	}()

	out := make([]int, len(inputs))
	errs := make([]error, len(inputs))
	for r := range results {
		out[r.idx] = r.value // ghi theo index => thứ tự được bảo toàn
		errs[r.idx] = r.err
	}
	return out, errs
}

func main() {
	/* ======================= 1. Worker pool cổ điển (gobyexample) ======================= */
	fmt.Println("==== 1. Worker pool cổ điển ====")
	const numJobs = 5
	jobs := make(chan int, numJobs)
	results := make(chan int, numJobs)

	// Khởi động 3 worker; ban đầu chúng bị block vì chưa có job.
	for w := 1; w <= 3; w++ {
		go worker(w, jobs, results)
	}

	start := time.Now()
	// Gửi 5 job rồi close để báo "hết việc".
	for j := 1; j <= numJobs; j++ {
		jobs <- j
	}
	close(jobs)

	// Thu đủ 5 kết quả. Việc này cũng đảm bảo worker đã xong.
	sum := 0
	for range numJobs {
		sum += <-results
	}
	fmt.Println("tổng kết quả:", sum) // Output: tổng kết quả: 30
	// 5 job x 100ms nhưng chỉ mất ~200ms vì 3 worker chạy song song.
	fmt.Println("thời gian ~", time.Since(start).Round(100*time.Millisecond)) // Output (ví dụ): thời gian ~ 200ms
	// Output (ví dụ) của phần log worker — thứ tự thay đổi mỗi lần chạy:
	//   worker 1 started  job 1
	//   worker 2 started  job 2
	//   worker 3 started  job 3
	//   worker 1 finished job 1
	//   worker 1 started  job 4
	//   ...

	// GOTCHA: cách "đếm đủ numJobs kết quả" chỉ chạy được khi biết trước số job.
	// Nếu không biết, dùng WaitGroup + closer goroutine như phần 2.

	/* ======================= 2. Đóng results bằng WaitGroup + giữ thứ tự ======================= */
	fmt.Println("==== 2. Pool có thứ tự + lỗi từng job ====")
	inputs := []int{1, 2, 3, 4, 5, 6, 7, 8}
	out, errs := orderedPool(inputs, 3, process)
	fmt.Println(out) // Output: [1 4 9 0 25 36 49 0]
	for i, err := range errs {
		if err != nil {
			fmt.Printf("input[%d] lỗi: %v (is bad input? %t)\n", i, err, errors.Is(err, errBadInput))
		}
	}
	// Output:
	// input[3] lỗi: giá trị 4 chia hết cho 4: bad input (is bad input? true)
	// input[7] lỗi: giá trị 8 chia hết cho 4: bad input (is bad input? true)

	// GOTCHA: kết quả từ kênh results về theo thứ tự HOÀN THÀNH, không phải
	// thứ tự gửi. Muốn giữ thứ tự phải mang index theo job (như trên).
	//
	// GOTCHA: đừng close(results) bên trong worker — có N worker, worker
	// đầu tiên close thì các worker còn lại gửi vào kênh đã đóng => panic.
	// Quy tắc: chỉ BÊN GỬI DUY NHẤT (hoặc người điều phối biết mọi bên gửi đã xong) mới close.

	/* ======================= 3. Chọn số worker ======================= */
	fmt.Println("==== 3. Chọn số worker ====")
	// - Việc nặng CPU: ~runtime.GOMAXPROCS(0) worker (thêm nữa chỉ tăng context switch).
	// - Việc chờ I/O (HTTP, DB): có thể nhiều hơn nhiều, nhưng bị giới hạn bởi tài nguyên
	//   phía sau (connection pool, rate limit của API...).
	fmt.Println("GOMAXPROCS =", runtime.GOMAXPROCS(0)) // Output (ví dụ): GOMAXPROCS = 8

	// TIP: kênh jobs không cần buffer lớn. Unbuffered tạo "backpressure" (áp lực ngược):
	// producer chỉ gửi được khi có worker rảnh, không tích tụ hàng triệu job trong RAM.
	//
	// TIP: worker pool vs "mỗi việc một goroutine + semaphore": goroutine rẻ nên
	// cách thứ hai thường đơn giản hơn (xem bài 10). Worker pool hợp khi mỗi worker
	// giữ tài nguyên đắt (connection, buffer) để tái sử dụng giữa các job.
	//
	// GOTCHA: nếu consumer dừng đọc results sớm (vd. gặp lỗi đầu tiên rồi return),
	// các worker sẽ block mãi mãi ở `results <- ...` => goroutine leak (rò rỉ).
	// Cách chữa: dùng context để hủy (bài 07, 08) hoặc luôn rút cạn results.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Đổi số worker ở phần 1 thành 1 rồi 5, quan sát thời gian chạy thay đổi thế nào.
//   2. Viết lại orderedPool để dừng ngay khi gặp lỗi đầu tiên (gợi ý: thêm kênh done).
//   3. Biến orderedPool thành generic: func Pool[T, R any](in []T, n int, fn func(T) (R, error)).
