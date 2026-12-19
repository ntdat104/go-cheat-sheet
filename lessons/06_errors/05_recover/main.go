// Bài 06.05 — Recover
// Nguồn: https://gobyexample.com/recover (mở rộng thêm)
// Chạy:  go run ./lessons/06_errors/05_recover
//
// Mục tiêu:
//   - Dùng recover trong hàm defer để chặn panic và tiếp tục chạy.
//   - Chuyển panic thành error (pattern "panic -> error" ở ranh giới API).
//   - Hiểu giới hạn: recover chỉ có tác dụng trong defer, cùng goroutine.
//   - Biết pattern bảo vệ goroutine/handler như net/http làm.
package main

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
)

// mayPanic luôn panic.
func mayPanic() {
	panic("a problem")
}

// original là ví dụ gốc của gobyexample, gói trong một hàm để main tiếp tục chạy phần mở rộng.
func original() {
	// recover phải được gọi TRONG hàm defer. Khi hàm bao ngoài panic, defer được kích hoạt và
	// recover() bắt lấy panic, trả về giá trị đã truyền cho panic.
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered. Error:\n", r)
		}
	}()

	mayPanic()

	// Dòng này KHÔNG chạy: original dừng tại chỗ panic và tiếp tục trong closure defer.
	fmt.Println("After mayPanic()")
}

// safeDivide chuyển panic thành error qua named return.
func safeDivide(a, b int) (q int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("safeDivide: %v", r)
		}
	}()
	return a / b, nil
}

// Protect chạy f và trả về error nếu f panic — giữ lại lỗi gốc nếu panic(error).
func Protect(f func()) (err error) {
	defer func() {
		r := recover()
		if r == nil {
			return
		}
		if e, ok := r.(error); ok {
			err = fmt.Errorf("recovered: %w", e)
		} else {
			err = fmt.Errorf("recovered: %v", r)
		}
	}()
	f()
	return nil
}

// worker pool nhỏ: mỗi job chạy trong goroutine riêng, panic của 1 job không làm sập cả chương trình.
// GOTCHA: panic trong goroutine KHÔNG thể recover từ goroutine khác (kể cả main) — mỗi goroutine
// phải tự defer/recover. Một goroutine panic không recover => CẢ chương trình chết.
func runJobs(jobs []func()) []error {
	errs := make([]error, len(jobs))
	var wg sync.WaitGroup
	for i, job := range jobs {
		wg.Go(func() {
			errs[i] = Protect(job) // mỗi goroutine ghi vào ô riêng => không data race
		})
	}
	wg.Wait()
	return errs
}

// stackOf in vài dòng đầu stack trace lúc recover — hữu ích để log.
func stackOf() string {
	buf := make([]byte, 2048)
	n := runtime.Stack(buf, false)
	return strings.SplitN(string(buf[:n]), "\n", 2)[0]
}

func main() {
	/* ======================= 1. Ví dụ gốc ======================= */
	fmt.Println("==== 1. Ví dụ gốc ====")
	original()
	// Output:
	// Recovered. Error:
	//  a problem

	/* ======================= 2. Panic -> error ======================= */
	fmt.Println("==== 2. Panic -> error ====")
	fmt.Println(safeDivide(10, 2)) // Output: 5 <nil>
	fmt.Println(safeDivide(1, 0))  // Output: 0 safeDivide: runtime error: integer divide by zero

	err := Protect(func() { panic(errors.New("db down")) })
	fmt.Println(err) // Output: recovered: db down
	var re runtime.Error
	err = Protect(func() {
		var m map[string]int
		m["x"] = 1
	})
	fmt.Println(errors.As(err, &re)) // Output: true  (runtime panic là runtime.Error)

	/* ======================= 3. Giới hạn của recover ======================= */
	fmt.Println("==== 3. Giới hạn của recover ====")
	// recover() gọi ngoài defer, hoặc khi không có panic => trả về nil, không làm gì.
	fmt.Println(recover()) // Output: <nil>

	// GOTCHA: recover phải được gọi TRỰC TIẾP trong hàm defer. Gọi qua một hàm helper lồng
	// thêm 1 tầng (defer func(){ helper() }() mà helper gọi recover) sẽ KHÔNG bắt được.
	// Nhưng `defer helper()` thì được, vì helper chính là hàm defer.

	// Sau recover, hàm chứa defer kết thúc bình thường và trả về cho caller; không "quay lại"
	// điểm panic được.
	fmt.Println(stackOf()) // Output (ví dụ): goroutine 1 [running]:

	/* ======================= 4. Bảo vệ goroutine ======================= */
	fmt.Println("==== 4. Bảo vệ goroutine ====")
	errs := runJobs([]func(){
		func() {},
		func() { panic("job 2 hỏng") },
		func() {},
	})
	for i, e := range errs {
		fmt.Println(i, e)
	}
	// Output:
	// 0 <nil>
	// 1 recovered: job 2 hỏng
	// 2 <nil>

	// net/http làm đúng điều này: mỗi request chạy trong goroutine có recover; một handler
	// panic chỉ làm đứt kết nối đó, server vẫn sống.

	// TIP: Đừng dùng panic/recover như try/catch cho luồng điều khiển thông thường.
	// Recover hợp lý ở RANH GIỚI: top-level của goroutine, HTTP middleware, plugin/callback
	// của người dùng, hoặc parser đệ quy sâu (encoding/json dùng nội bộ rồi chuyển thành error).
	// GOTCHA: một số lỗi KHÔNG recover được: fatal error như "concurrent map writes",
	// hết bộ nhớ, deadlock "all goroutines are asleep".
	// GOTCHA: panic(nil) từ Go 1.21 trở thành *runtime.PanicNilError => recover() trả về khác nil.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Bỏ Protect trong runJobs (gọi job() trực tiếp) — điều gì xảy ra?
//   2. Viết defer func(){ helper() }() với helper gọi recover — có bắt được panic không?
//   3. Viết middleware func Recover(next func(string) string) func(string) string trả "500" khi panic.
