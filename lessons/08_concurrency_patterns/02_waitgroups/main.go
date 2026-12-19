// Bài 08.02 — WaitGroups
// Nguồn: https://gobyexample.com/waitgroups (mở rộng thêm)
// Chạy:  go run ./lessons/08_concurrency_patterns/02_waitgroups
//
// Mục tiêu:
//   - Dùng sync.WaitGroup để chờ một nhóm goroutine kết thúc.
//   - Dùng wg.Go (Go 1.25) — cách mới, gọn và khó sai hơn Add/Done.
//   - Nắm 3 quy tắc vàng của cách cũ: Add TRƯỚC khi spawn, defer Done, truyền *WaitGroup.
//   - Biết WaitGroup không truyền lỗi — và cách gom lỗi thủ công.
package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// worker là hàm sẽ chạy trong mỗi goroutine.
func worker(id int) {
	fmt.Printf("Worker %d starting\n", id)
	time.Sleep(50 * time.Millisecond) // giả lập việc tốn thời gian (bản gốc: 1s)
	fmt.Printf("Worker %d done\n", id)
}

// legacyWorker là kiểu viết trước Go 1.25: nhận *sync.WaitGroup và tự gọi Done.
//
// GOTCHA: WaitGroup PHẢI truyền bằng con trỏ. Truyền bằng giá trị (wg sync.WaitGroup)
// là sao chép bộ đếm => Done() giảm bộ đếm của BẢN SAO, Wait() ở main chờ mãi
// => deadlock. `go vet` (copylocks) sẽ cảnh báo "passes lock by value".
func legacyWorker(id int, wg *sync.WaitGroup, out []int) {
	defer wg.Done() // defer để Done chạy kể cả khi hàm return sớm/panic
	out[id] = id * id
}

func main() {
	/* ======================= 1. wg.Go — bản gốc gobyexample (Go 1.25+) ======================= */
	fmt.Println("==== 1. wg.Go (Go 1.25+) ====")
	var wg sync.WaitGroup // zero value dùng được ngay

	for i := 1; i <= 5; i++ {
		// wg.Go(f) = wg.Add(1) + go func(){ defer wg.Done(); f() }()
		// Từ Go 1.22, mỗi vòng lặp có biến i RIÊNG => closure bắt i an toàn.
		wg.Go(func() {
			worker(i)
		})
	}
	wg.Wait() // block tới khi mọi goroutine khởi chạy bằng wg.Go đã return
	fmt.Println("tất cả worker đã xong")
	// Output (ví dụ) — thứ tự khác nhau mỗi lần chạy:
	//   Worker 5 starting
	//   Worker 3 starting
	//   ...
	//   Worker 3 done
	//   tất cả worker đã xong

	// GOTCHA: hàm truyền vào wg.Go "must not panic" (theo doc). Panic trong goroutine
	// làm sập cả chương trình; muốn an toàn thì tự recover bên trong f.

	/* ======================= 2. Cách cũ: Add / Done / Wait ======================= */
	fmt.Println("==== 2. Add / Done / Wait ====")
	out := make([]int, 5)
	var wg2 sync.WaitGroup
	for i := range 5 {
		wg2.Add(1) // GỌI ADD TRƯỚC KHI `go`, ở goroutine cha
		go legacyWorker(i, &wg2, out)
	}
	wg2.Wait()
	fmt.Println(out) // Output: [0 1 4 9 16]

	// GOTCHA: gọi wg.Add(1) BÊN TRONG goroutine con là race: main có thể chạy tới
	// wg.Wait() khi bộ đếm vẫn = 0 và return ngay, trước khi con kịp Add.
	//   SAI:  go func() { wg.Add(1); defer wg.Done(); ... }()
	//   ĐÚNG: wg.Add(1); go func() { defer wg.Done(); ... }()
	//
	// TIP: biết trước số lượng thì Add một lần: wg.Add(len(items)).
	//
	// GOTCHA: Done() nhiều hơn Add() => panic "sync: negative WaitGroup counter".

	// Ghi vào các phần tử KHÁC NHAU của cùng một slice từ nhiều goroutine là an toàn
	// (mỗi out[i] là một vùng nhớ riêng). Nhưng append vào cùng slice thì KHÔNG an toàn.

	/* ======================= 3. WaitGroup không truyền lỗi — gom lỗi thủ công ======================= */
	fmt.Println("==== 3. Gom lỗi ====")
	tasks := []string{"a", "bad", "c", "worse"}
	errs := make([]error, len(tasks)) // mỗi goroutine ghi vào ô riêng => không cần mutex
	var wg3 sync.WaitGroup
	for i, t := range tasks {
		wg3.Go(func() {
			if len(t) > 2 {
				errs[i] = fmt.Errorf("task %q thất bại", t)
			}
		})
	}
	wg3.Wait()
	// errors.Join (Go 1.20) gộp nhiều lỗi, bỏ qua nil.
	fmt.Println(errors.Join(errs...))
	// Output:
	// task "bad" thất bại
	// task "worse" thất bại

	// TIP: muốn "lỗi đầu tiên + hủy phần còn lại" thì dùng errgroup (bài 10).

	/* ======================= 4. Chờ có timeout ======================= */
	fmt.Println("==== 4. Wait có timeout ====")
	// WaitGroup không có WaitTimeout. Mẹo: Wait trong goroutine rồi close một kênh.
	var wg4 sync.WaitGroup
	wg4.Go(func() { time.Sleep(200 * time.Millisecond) })
	done := make(chan struct{})
	go func() {
		wg4.Wait()
		close(done)
	}()
	select {
	case <-done:
		fmt.Println("xong kịp")
	case <-time.After(50 * time.Millisecond):
		fmt.Println("timeout: thôi không chờ nữa") // Output: timeout: thôi không chờ nữa
	}
	// GOTCHA: timeout chỉ là thôi CHỜ; goroutine bên trong vẫn chạy tiếp.
	// Muốn thực sự dừng nó phải có cơ chế hủy (context — bài 07).
	<-done // ở đây ta chờ cho gọn để không bỏ dở goroutine khi demo

	/* ======================= 5. Tái sử dụng WaitGroup ======================= */
	fmt.Println("==== 5. Tái sử dụng ====")
	// Có thể dùng lại một WaitGroup cho nhiều "đợt", miễn là Add/Go của đợt mới
	// xảy ra SAU khi Wait của đợt trước đã return.
	var wg5 sync.WaitGroup
	for round := 1; round <= 2; round++ {
		total := 0
		var mu sync.Mutex
		for i := range 4 {
			wg5.Go(func() {
				mu.Lock()
				total += i
				mu.Unlock()
			})
		}
		wg5.Wait()
		fmt.Println("đợt", round, "total =", total)
	}
	// Output:
	// đợt 1 total = 6
	// đợt 2 total = 6
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Đổi chữ ký legacyWorker thành nhận `wg sync.WaitGroup` (giá trị) rồi chạy `go vet` — đọc cảnh báo.
//   2. Chuyển wg2.Add(1) vào trong goroutine và chạy `go run -race` vài lần — có lúc out còn số 0.
//   3. Ở phần 3, thay errs[i] = ... bằng append vào một slice chung và chạy với -race.
