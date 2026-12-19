// Bài 15.06 — unsafe & cgo (tổng quan)
// Nguồn: bổ sung
// Chạy:  go run ./lessons/15_mastery/06_unsafe_and_cgo_overview
//
// Mục tiêu:
//   - Dùng unsafe.Sizeof / Alignof / Offsetof để hiểu bố cục bộ nhớ của struct.
//   - Hiểu padding (đệm) và sắp xếp field để giảm kích thước struct.
//   - Biết các quy tắc an toàn khi dùng unsafe.Pointer (chỉ giới thiệu).
//   - Hiểu cgo là gì, cái giá phải trả, và khi nào nên tránh (chỉ giải thích, không build cgo).
package main

import (
	"fmt"
	"unsafe"
)

// Bad: field xếp lộn xộn → nhiều byte đệm.
// Trên kiến trúc 64-bit: bool(1) + pad(7) + int64(8) + bool(1) + pad(3) + int32(4)... (xem output)
type Bad struct {
	A bool  // offset 0, size 1
	B int64 // phải căn 8 → offset 8 (đệm 7 byte)
	C bool  // offset 16
	D int32 // căn 4 → offset 20 (đệm 3 byte)
	E bool  // offset 24, rồi đệm cuối để tổng chia hết cho 8 → 32
}

// Good: cùng field nhưng xếp từ lớn → nhỏ → ít đệm.
type Good struct {
	B int64 // 0
	D int32 // 8
	A bool  // 12
	C bool  // 13
	E bool  // 14, đệm 1 → 16
}

type Empty struct{}

func main() {
	/* ======================= 1. Sizeof các kiểu cơ bản ======================= */
	fmt.Println("==== 1. Sizeof ====")
	// unsafe.Sizeof tính lúc compile, trả về số byte của BẢN THÂN giá trị
	// (không tính dữ liệu mà con trỏ bên trong trỏ tới).
	var (
		i   int
		i32 int32
		b   bool
		s   string
		sl  []int
		m   map[string]int
		p   *int
		a   any
		arr [4]int16
	)
	fmt.Println("int    :", unsafe.Sizeof(i))        // Output (ví dụ, 64-bit): int    : 8
	fmt.Println("int32  :", unsafe.Sizeof(i32))      // Output: int32  : 4
	fmt.Println("bool   :", unsafe.Sizeof(b))        // Output: bool   : 1
	fmt.Println("string :", unsafe.Sizeof(s))        // Output (64-bit): string : 16   (con trỏ + len)
	fmt.Println("[]int  :", unsafe.Sizeof(sl))       // Output (64-bit): []int  : 24   (con trỏ + len + cap)
	fmt.Println("map    :", unsafe.Sizeof(m))        // Output (64-bit): map    : 8    (chỉ là con trỏ)
	fmt.Println("*int   :", unsafe.Sizeof(p))        // Output (64-bit): *int   : 8
	fmt.Println("any    :", unsafe.Sizeof(a))        // Output (64-bit): any    : 16   (type + data)
	fmt.Println("[4]int16:", unsafe.Sizeof(arr))     // Output: [4]int16: 8
	fmt.Println("struct{}:", unsafe.Sizeof(Empty{})) // Output: struct{}: 0
	// TIP: struct{} chiếm 0 byte → dùng cho set (map[string]struct{}) và tín hiệu
	// channel (chan struct{}).
	// GOTCHA: Sizeof("một chuỗi rất dài") vẫn là 16 — nó không đo nội dung.

	/* ======================= 2. Alignof & Offsetof — padding ======================= */
	fmt.Println("==== 2. Alignment & padding ====")
	// CPU đọc nhanh nhất khi giá trị nằm ở địa chỉ chia hết cho "alignment" của nó.
	// Compiler chèn byte đệm (padding) giữa các field để đảm bảo điều đó.
	var bad Bad
	fmt.Println("Alignof int64:", unsafe.Alignof(bad.B)) // Output (64-bit): Alignof int64: 8
	fmt.Println("Alignof int32:", unsafe.Alignof(bad.D)) // Output: Alignof int32: 4
	fmt.Printf("Bad : A@%d B@%d C@%d D@%d E@%d → size %d\n",
		unsafe.Offsetof(bad.A), unsafe.Offsetof(bad.B), unsafe.Offsetof(bad.C),
		unsafe.Offsetof(bad.D), unsafe.Offsetof(bad.E), unsafe.Sizeof(bad))
	// Output (64-bit): Bad : A@0 B@8 C@16 D@20 E@24 → size 32
	var good Good
	fmt.Printf("Good: B@%d D@%d A@%d C@%d E@%d → size %d\n",
		unsafe.Offsetof(good.B), unsafe.Offsetof(good.D), unsafe.Offsetof(good.A),
		unsafe.Offsetof(good.C), unsafe.Offsetof(good.E), unsafe.Sizeof(good))
	// Output (64-bit): Good: B@0 D@8 A@12 C@13 E@14 → size 16
	fmt.Printf("1 triệu phần tử: Bad=%d MB, Good=%d MB\n",
		unsafe.Sizeof(bad)*1_000_000>>20, unsafe.Sizeof(good)*1_000_000>>20)
	// Output (64-bit): 1 triệu phần tử: Bad=30 MB, Good=15 MB
	// TIP: Quy tắc nhanh: xếp field từ alignment lớn → nhỏ. Công cụ: fieldalignment
	// (golang.org/x/tools/go/analysis/passes/fieldalignment). Nhưng chỉ tối ưu khi có
	// HÀNG TRIỆU object — ưu tiên thứ tự field dễ đọc trong code thông thường.
	// GOTCHA: field struct{} ở CUỐI struct vẫn làm struct to thêm (để con trỏ tới nó
	// không trỏ ra ngoài object): struct{ x int64; z struct{} } có size 16.
	fmt.Println(unsafe.Sizeof(struct {
		x int64
		z struct{}
	}{})) // Output (64-bit): 16

	/* ======================= 3. unsafe.Pointer — quy tắc ======================= */
	fmt.Println("==== 3. unsafe.Pointer (chỉ giới thiệu) ====")
	// unsafe.Pointer là con trỏ "trơn", chuyển đổi qua lại được với mọi *T và uintptr.
	// Nó bỏ qua hệ thống kiểu → lỗi sẽ thành crash/hỏng bộ nhớ, không có panic đẹp.
	// Các pattern HỢP LỆ (xem `go doc unsafe.Pointer`):
	//   (1) *T1 → unsafe.Pointer → *T2 khi T1, T2 có cùng bố cục bộ nhớ.
	//   (3) Số học con trỏ: unsafe.Pointer(uintptr(p) + offset) trong CÙNG một biểu thức.
	//   (6) Go 1.17+/1.20+: unsafe.Add, unsafe.Slice, unsafe.String, unsafe.StringData,
	//       unsafe.SliceData — thay cho reflect.SliceHeader/StringHeader (đã deprecated).
	// Ví dụ an toàn: đọc bit của float64 (thực tế hãy dùng math.Float64bits).
	f := 1.0
	bits := *(*uint64)(unsafe.Pointer(&f))
	fmt.Printf("%#x\n", bits) // Output: 0x3ff0000000000000

	// Chuyển []byte → string KHÔNG copy (Go 1.20+). Chỉ an toàn khi bytes KHÔNG bao giờ
	// bị sửa sau đó, vì string trong Go phải bất biến.
	buf := []byte("xin chào")
	str := unsafe.String(unsafe.SliceData(buf), len(buf))
	fmt.Println(str) // Output: xin chào
	// GOTCHA: lưu uintptr vào biến rồi mới chuyển lại unsafe.Pointer là SAI — GC không
	// coi uintptr là tham chiếu, object có thể bị thu hồi/di chuyển (stack có thể dời).
	// GOTCHA: code dùng unsafe không được đảm bảo tương thích giữa các phiên bản Go
	// (Go 1 compatibility promise không bao gồm unsafe). `go vet` kiểm tra một số lạm dụng.

	/* ======================= 4. cgo — tổng quan (không build) ======================= */
	fmt.Println("==== 4. cgo (chỉ giải thích) ====")
	// cgo cho phép Go gọi C và ngược lại. Cú pháp (KHÔNG có trong bài này):
	//
	//   package main
	//
	//   /*
	//   #cgo LDFLAGS: -lm
	//   #include <math.h>
	//   static int add(int a, int b) { return a + b; }
	//   */
	//   import "C"          // phải đứng NGAY sau comment preamble, không có dòng trống
	//
	//   func main() {
	//       fmt.Println(C.add(1, 2), C.sqrt(2))
	//       cs := C.CString("hi")              // cấp phát bằng malloc của C
	//       defer C.free(unsafe.Pointer(cs))   // phải tự free (cần #include <stdlib.h>)
	//   }
	//
	// Cái giá:
	//   - Mỗi lần gọi C tốn ~vài chục ns (chuyển stack, báo scheduler), đắt hơn gọi hàm Go
	//     nhiều lần → tránh gọi C trong vòng lặp nóng, hãy gom việc.
	//   - Mất cross-compile dễ dàng (cần C toolchain cho target), build chậm hơn,
	//     binary không còn static thuần → CGO_ENABLED=0 cho image "scratch"/distroless.
	//   - Quy tắc truyền con trỏ (cgocheck): C không được giữ con trỏ tới bộ nhớ Go sau
	//     khi lời gọi kết thúc; dùng runtime.Pinner (Go 1.21+) hoặc cgo.Handle khi cần.
	//   - Race detector, pprof, debugger kém hiệu quả với phần C.
	// "cgo is not Go." — Rob Pike. Ưu tiên: thư viện Go thuần, hoặc chạy chương trình C
	// riêng qua os/exec. Dùng cgo khi thật cần (SQLite, thư viện đồ hoạ, driver phần cứng).
	// Kiểm tra: `go env CGO_ENABLED`; build tag `//go:build cgo` để tách code.
	fmt.Println("cgo: xem comment trong mã nguồn") // Output: cgo: xem comment trong mã nguồn
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Tạo struct {a int8; b int64; c int8; d int16} — đoán Sizeof rồi sắp xếp lại cho nhỏ nhất.
//   2. Chạy `GOARCH=386 go run ./lessons/15_mastery/06_unsafe_and_cgo_overview` (nếu
//      máy hỗ trợ) hoặc `GOARCH=386 go vet` và so sánh kích thước trên 32-bit.
//   3. Đọc `go doc unsafe.Pointer` — liệt kê 6 pattern hợp lệ.
