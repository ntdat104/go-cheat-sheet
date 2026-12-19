// Bài 03.04 — Closures
// Nguồn: https://gobyexample.com/closures (mở rộng thêm)
// Chạy:  go run ./lessons/03_functions/04_closures
//
// Mục tiêu:
//   - Hiểu hàm ẩn danh (anonymous function) và closure "bắt" biến bên ngoài.
//   - Biết closure giữ tham chiếu tới biến, không phải bản sao giá trị.
//   - Tránh bẫy closure trong vòng lặp + goroutine (và hiểu Go 1.22 đã sửa gì).
//   - Dùng closure làm generator, middleware, và hàm như first-class value.
package main

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// intSeq trả về một hàm. Hàm trả về "đóng gói" (closes over) biến i,
// nên mỗi lần gọi, i vẫn còn sống và tăng dần.
func intSeq() func() int {
	i := 0
	return func() int {
		i++
		return i
	}
}

func main() {
	/* ======================= 1. Closure cơ bản ======================= */
	fmt.Println("==== 1. Closure cơ bản ====")
	// nextInt là một hàm; nó giữ biến i của riêng nó, được cập nhật mỗi lần gọi.
	nextInt := intSeq()
	fmt.Println(nextInt()) // Output: 1
	fmt.Println(nextInt()) // Output: 2
	fmt.Println(nextInt()) // Output: 3

	// Mỗi lần gọi intSeq tạo một biến i MỚI => trạng thái độc lập.
	newInts := intSeq()
	fmt.Println(newInts()) // Output: 1

	/* ======================= 2. Bắt biến theo tham chiếu ======================= */
	fmt.Println("==== 2. Bắt biến theo tham chiếu ====")
	x := 10
	show := func() int { return x }
	x = 20                // thay đổi SAU khi tạo closure
	fmt.Println(show())   // Output: 20  (closure thấy giá trị mới nhất)
	inc := func() { x++ } // closure cũng GHI được biến bên ngoài
	inc()
	inc()
	fmt.Println(x) // Output: 22

	// Muốn "chụp" giá trị tại thời điểm tạo: truyền qua tham số hoặc copy ra biến mới.
	snap := x
	frozen := func() int { return snap }
	x = 100
	fmt.Println(frozen()) // Output: 22

	// GOTCHA: closure giữ biến sống (escape lên heap) cho tới khi closure bị thu hồi.
	// Closure giữ tham chiếu tới dữ liệu lớn => dữ liệu đó không được GC.

	/* ======================= 3. Closure trong vòng lặp ======================= */
	fmt.Println("==== 3. Closure trong vòng lặp ====")
	// Go 1.22+: mỗi lần lặp có biến i riêng => mỗi closure bắt một i khác nhau.
	var printers []func() string
	for i := range 3 {
		printers = append(printers, func() string { return fmt.Sprint(i) })
	}
	for _, p := range printers {
		fmt.Print(p(), " ")
	}
	fmt.Println() // Output: 0 1 2
	// (Trước Go 1.22 kết quả là "3 3 3" với vòng for i := 0; i < 3; i++.)

	// GOTCHA: Nếu biến được khai báo NGOÀI vòng lặp thì mọi closure vẫn dùng chung.
	var shared []func() int
	n := 0
	for range 3 {
		n++
		shared = append(shared, func() int { return n })
	}
	fmt.Println(shared[0](), shared[1](), shared[2]()) // Output: 3 3 3

	// Closure + goroutine: an toàn với biến vòng lặp từ Go 1.22, nhưng vẫn cần đồng bộ
	// khi ghi vào dữ liệu dùng chung.
	var (
		mu      sync.Mutex
		wg      sync.WaitGroup
		results = make([]int, 5)
		total   int
	)
	for i := range 5 {
		wg.Go(func() {
			results[i] = i * i // mỗi goroutine ghi ô riêng => không race
			mu.Lock()
			total += i // biến dùng chung => phải khóa
			mu.Unlock()
		})
	}
	wg.Wait()
	fmt.Println(results, total) // Output: [0 1 4 9 16] 10

	/* ======================= 4. Closure làm generator ======================= */
	fmt.Println("==== 4. Closure làm generator ====")
	fib := fibGen()
	for range 8 {
		fmt.Print(fib(), " ")
	}
	fmt.Println() // Output: 0 1 1 2 3 5 8 13

	// Generator kèm "trạng thái kết thúc" (giống iterator thủ công).
	next := sliceIter([]string{"a", "b"})
	for v, ok := next(); ok; v, ok = next() {
		fmt.Print(v, " ")
	}
	fmt.Println() // Output: a b
	// TIP: Go 1.23 có iterator chuẩn (iter.Seq) dựa trên closure — xem chặng 05.

	/* ======================= 5. Closure làm middleware / decorator ======================= */
	fmt.Println("==== 5. Closure làm middleware / decorator ====")
	// Bọc một hàm để thêm hành vi (log, đo thời gian, retry...) mà không sửa hàm gốc.
	upper := func(s string) string { return strings.ToUpper(s) }
	logged := withLog("upper", upper)
	fmt.Println(logged("go"))
	// Output:
	// [upper] gọi với "go"
	// GO
	// Chuỗi middleware: áp dụng từ phải sang trái.
	h := chain(upper, exclaim, trimmed) // trimmed -> exclaim -> upper
	fmt.Println(h("  hello  "))         // Output: HELLO!

	// Đếm số lần gọi bằng closure.
	counted, count := withCounter(upper)
	counted("a")
	counted("b")
	fmt.Println("số lần gọi:", count()) // Output: số lần gọi: 2

	// Đo thời gian bằng closure + defer — idiom rất phổ biến.
	func() {
		defer timeTrack("tác vụ")()
		time.Sleep(10 * time.Millisecond)
	}()
	// Output (ví dụ): tác vụ mất 10.1ms

	/* ======================= 6. Hàm là first-class value ======================= */
	fmt.Println("==== 6. Hàm là first-class value ====")
	// Lưu hàm trong map: bảng dispatch thay cho switch dài.
	ops := map[string]func(int, int) int{
		"+": func(a, b int) int { return a + b },
		"*": func(a, b int) int { return a * b },
	}
	fmt.Println(ops["+"](3, 4), ops["*"](3, 4)) // Output: 7 12

	// Closure tạo "hàm chuyên biệt" (partial application).
	adder := func(n int) func(int) int { return func(x int) int { return x + n } }
	add5 := adder(5)
	fmt.Println(add5(10)) // Output: 15

	// TIP: Method value cũng là closure: bắt receiver vào hàm.
	var sb strings.Builder
	write := sb.WriteString // method value
	write("xin ")
	write("chào")
	fmt.Println(sb.String()) // Output: xin chào
}

func fibGen() func() int {
	a, b := 0, 1
	return func() int {
		r := a
		a, b = b, a+b
		return r
	}
}

func sliceIter[T any](s []T) func() (T, bool) {
	i := 0
	return func() (T, bool) {
		if i >= len(s) {
			var zero T
			return zero, false
		}
		v := s[i]
		i++
		return v, true
	}
}

func withLog(name string, f func(string) string) func(string) string {
	return func(s string) string {
		fmt.Printf("[%s] gọi với %q\n", name, s)
		return f(s)
	}
}

func trimmed(s string) string { return strings.TrimSpace(s) }
func exclaim(s string) string { return s + "!" }

// chain(f, g, h)(x) = f(g(h(x))).
func chain(fs ...func(string) string) func(string) string {
	return func(s string) string {
		for i := len(fs) - 1; i >= 0; i-- {
			s = fs[i](s)
		}
		return s
	}
}

func withCounter(f func(string) string) (func(string) string, func() int) {
	calls := 0
	return func(s string) string { calls++; return f(s) },
		func() int { return calls }
}

// timeTrack trả về một hàm để dùng với defer: `defer timeTrack("x")()`.
// `defer timeTrack("x")()`: timeTrack chạy NGAY khi gặp defer (ghi lại start),
// còn hàm nó trả về mới được hoãn tới lúc kết thúc.
// GOTCHA: quên cặp () cuối (`defer timeTrack("x")`) thì timeTrack bị hoãn tới cuối,
// hàm trả về bị bỏ đi => không đo/in được gì.
func timeTrack(name string) func() {
	start := time.Now()
	return func() {
		fmt.Printf("%s mất %v\n", name, time.Since(start).Round(100*time.Microsecond))
	}
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Viết hàm memoize(f func(int) int) func(int) int dùng map bên trong closure.
//   2. Viết generator trả về số nguyên tố tiếp theo mỗi lần gọi.
//   3. Viết middleware withRetry(n int, f func() error) func() error.
