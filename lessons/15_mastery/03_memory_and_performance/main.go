// Bài 15.03 — Memory & Performance
// Nguồn: bổ sung
// Chạy:  go run ./lessons/15_mastery/03_memory_and_performance
// Xem escape analysis: go build -gcflags=-m ./lessons/15_mastery/03_memory_and_performance
//
// Mục tiêu:
//   - Hiểu stack vs heap và escape analysis của compiler.
//   - Giảm cấp phát: preallocate slice/map, strings.Builder, tránh copy lớn, sync.Pool.
//   - Đo đạc trước khi tối ưu: testing.AllocsPerRun, benchmark, pprof (CPU/heap).
//   - Hiểu GC của Go và hai núm chỉnh GOGC / GOMEMLIMIT.
package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"runtime/pprof"
	"strings"
	"sync"
	"testing"
)

/* ---------- Các hàm minh hoạ escape analysis ----------
Chạy `go build -gcflags=-m ./lessons/15_mastery/03_memory_and_performance 2>&1 | grep main.go`
để xem compiler quyết định. Output thực tế (rút gọn) cho các hàm dưới:
	moved to heap: p              ← newPointHeap: trả về &p nên p phải sống sau khi hàm kết thúc
	leaking param: s to result    ← identity: tham số "chảy" ra kết quả
	... argument does not escape  ← sumPoint: p chỉ dùng tạm, nằm trên stack
	make([]int, 8) does not escape← kích thước hằng, nhỏ → trên stack
	make([]int, n) ...            ← kích thước động: trước Go 1.25 luôn "escapes to heap";
	                                 từ Go 1.25 compiler báo "does not escape" và dùng sẵn
	                                 buffer 32 byte trên stack, n lớn hơn thì vẫn cấp phát heap
	                                 lúc runtime (vì vậy dynamicSlice(8) = 64 byte vẫn 1 alloc).
Thêm -m=2 để xem lý do chi tiết.
*/

type Point struct{ X, Y int }

//go:noinline
func newPointStack() Point { // trả về GIÁ TRỊ → copy ra ngoài, p ở stack
	p := Point{1, 2}
	return p
}

//go:noinline
func newPointHeap() *Point { // trả về CON TRỎ tới biến local → p "escape" lên heap
	p := Point{1, 2}
	return &p
}

//go:noinline
func sumPoint(p *Point) int { return p.X + p.Y } // p không escape

//go:noinline
func dynamicSlice(n int) int {
	s := make([]int, n) // kích thước động → heap nếu lớn (xem ghi chú ở trên)
	return len(s)
}

//go:noinline
func fixedSlice() int {
	s := make([]int, 8) // không escape: hằng số nhỏ, không bị giữ lại
	return len(s)
}

/* ---------- Preallocate ---------- */

var sink []int // biến global "hứng" kết quả để compiler không tối ưu mất

func appendNoPrealloc(n int) []int {
	var s []int
	for i := range n {
		s = append(s, i) // mỗi lần vượt cap → cấp phát mảng mới (gấp ~2) + copy
	}
	return s
}

func appendPrealloc(n int) []int {
	s := make([]int, 0, n) // một lần cấp phát duy nhất
	for i := range n {
		s = append(s, i)
	}
	return s
}

/* ---------- Nối chuỗi ---------- */

func concatPlus(parts []string) string {
	s := ""
	for _, p := range parts {
		s += p // string bất biến → mỗi lần += tạo chuỗi mới: O(n²)
	}
	return s
}

func concatBuilder(parts []string) string {
	var b strings.Builder
	n := 0
	for _, p := range parts {
		n += len(p)
	}
	b.Grow(n) // biết trước kích thước → 1 lần cấp phát
	for _, p := range parts {
		b.WriteString(p)
	}
	return b.String() // không copy: Builder trả thẳng buffer
}

/* ---------- Tránh copy lớn ---------- */

type Big struct{ data [64 * 1024]byte } // 64 KB

//go:noinline
func byValue(b Big) byte { return b.data[0] } // copy 64KB mỗi lần gọi

//go:noinline
func byPointer(b *Big) byte { return b.data[0] } // copy 8 byte

/* ---------- sync.Pool ---------- */

// bufPool tái sử dụng *bytes.Buffer giữa các lần gọi → giảm áp lực GC.
// Pool có thể bị GC dọn bất kỳ lúc nào → chỉ dùng cho đồ "tạm", không dùng làm cache.
var bufPool = sync.Pool{
	New: func() any { return new(bytes.Buffer) },
}

func render(name string) string {
	buf := bufPool.Get().(*bytes.Buffer)
	buf.Reset() // GOTCHA: luôn Reset, object lấy ra có thể còn dữ liệu cũ
	defer bufPool.Put(buf)
	buf.WriteString("hello, ")
	buf.WriteString(name)
	return buf.String() // String() copy dữ liệu ra → an toàn khi buf quay lại pool
}

/* ---------- Workload cho pprof ---------- */

func cpuWork() int {
	total := 0
	for i := range 3_000_000 {
		total += i % 7 * (i % 13)
	}
	return total
}

func main() {
	/* ======================= 1. Stack vs heap, escape analysis ======================= */
	fmt.Println("==== 1. Stack vs heap ====")
	// Stack: mỗi goroutine có stack riêng (bắt đầu ~8KB, tự giãn). Cấp phát = dịch con trỏ,
	//        giải phóng tự động khi hàm return → gần như miễn phí.
	// Heap:  chia sẻ, do GC quản lý → tốn chi phí cấp phát + chi phí GC quét.
	// Go KHÔNG có từ khoá quyết định stack/heap: `new`, `&T{}` vẫn có thể nằm trên stack
	// nếu compiler chứng minh nó không "thoát" (escape) khỏi hàm.
	allocs := func(f func()) float64 { return testing.AllocsPerRun(100, f) }
	fmt.Println("newPointStack allocs:", allocs(func() { _ = newPointStack() }))                // Output: newPointStack allocs: 0
	fmt.Println("newPointHeap  allocs:", allocs(func() { _ = newPointHeap() }))                 // Output: newPointHeap  allocs: 1
	fmt.Println("sumPoint      allocs:", allocs(func() { p := Point{1, 2}; _ = sumPoint(&p) })) // Output: sumPoint      allocs: 0
	fmt.Println("dynamicSlice  allocs:", allocs(func() { _ = dynamicSlice(8) }))                // Output: dynamicSlice  allocs: 1
	fmt.Println("fixedSlice    allocs:", allocs(func() { _ = fixedSlice() }))                   // Output: fixedSlice    allocs: 0
	// Nguyên nhân escape phổ biến: trả về con trỏ tới biến local, lưu vào biến global
	// / field của object heap, gửi con trỏ qua channel, closure bắt biến rồi sống lâu hơn
	// hàm, gán giá trị vào interface (any) — fmt.Println(x) thường làm x escape.
	// TIP: Đừng "tránh con trỏ" một cách mù quáng. Đo trước (AllocsPerRun, benchmark, pprof).

	/* ======================= 2. Preallocate slice/map ======================= */
	fmt.Println("==== 2. Preallocate ====")
	// Gán vào biến global `sink` để slice chắc chắn escape (giống code thật trả kết quả ra ngoài).
	fmt.Println("append không prealloc:", allocs(func() { sink = appendNoPrealloc(1000) })) // Output (ví dụ): append không prealloc: 9
	fmt.Println("append có prealloc   :", allocs(func() { sink = appendPrealloc(1000) }))   // Output: append có prealloc   : 1
	fmt.Println("map không size hint  :", allocs(func() {
		m := map[int]int{}
		for i := range 1000 {
			m[i] = i
		}
	})) // Output (ví dụ): map không size hint  : 20
	fmt.Println("map có size hint     :", allocs(func() {
		m := make(map[int]int, 1000)
		for i := range 1000 {
			m[i] = i
		}
	})) // Output (ví dụ): map có size hint     : 5
	// GOTCHA: make([]int, n) rồi append → được 2n phần tử (n số 0 ở đầu)!
	//         Dùng make([]int, 0, n) khi định append, make([]int, n) khi định gán s[i].
	// GOTCHA: sub-slice giữ cả mảng gốc → rò bộ nhớ. Muốn giữ phần nhỏ của slice lớn:
	//         small := slices.Clone(big[:10]) để mảng lớn được GC.

	/* ======================= 3. Nối chuỗi ======================= */
	fmt.Println("==== 3. strings.Builder ====")
	parts := strings.Split(strings.Repeat("ab,", 200), ",")
	fmt.Println(concatPlus(parts) == concatBuilder(parts))                      // Output: true
	fmt.Println("+= allocs     :", allocs(func() { _ = concatPlus(parts) }))    // Output (ví dụ): += allocs     : 199
	fmt.Println("Builder allocs:", allocs(func() { _ = concatBuilder(parts) })) // Output: Builder allocs: 1
	// TIP: Chuyển []byte ↔ string luôn copy (trừ một số tối ưu của compiler như
	// m[string(b)] hoặc so sánh string(b) == "x"). Làm việc với []byte thì dùng bytes.*.

	/* ======================= 4. Tránh copy lớn ======================= */
	fmt.Println("==== 4. Tránh copy lớn ====")
	big := new(Big)                            // 64KB: biến lớn thường đặt trên heap
	fmt.Println(byValue(*big), byPointer(big)) // Output: 0 0
	// byValue copy 64KB mỗi lần gọi. Tương tự: `for _, v := range []Big{...}` copy từng phần
	// tử → dùng `for i := range s { s[i]... }`. Struct nhỏ (vài field) thì truyền giá trị
	// thường NHANH hơn con trỏ (không escape, cache-friendly).

	/* ======================= 5. sync.Pool ======================= */
	fmt.Println("==== 5. sync.Pool ====")
	fmt.Println(render("pool")) // Output: hello, pool
	// Dùng cho: buffer tạm trong hot path (fmt, encoding/json, net/http đều dùng Pool).
	// GOTCHA: Không Put object quá lớn (buffer 10MB) → pool giữ bộ nhớ khổng lồ.
	// GOTCHA: Put giá trị không phải con trỏ (vd []byte) gây cấp phát khi đổi sang any;
	//         hãy pool *[]byte hoặc *bytes.Buffer.

	/* ======================= 6. pprof: CPU & heap profile ======================= */
	fmt.Println("==== 6. pprof ====")
	dir, err := os.MkdirTemp("", "pprof-demo-*")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)

	cpuPath := filepath.Join(dir, "cpu.pprof")
	cpuFile, _ := os.Create(cpuPath)
	if err := pprof.StartCPUProfile(cpuFile); err != nil { // lấy mẫu ~100 lần/giây
		panic(err)
	}
	fmt.Println("cpuWork =", cpuWork()) // Output: cpuWork = 53999951
	pprof.StopCPUProfile()
	cpuFile.Close()

	heapPath := filepath.Join(dir, "heap.pprof")
	heapFile, _ := os.Create(heapPath)
	keep := make([][]byte, 0, 100)
	for range 100 {
		keep = append(keep, make([]byte, 64*1024))
	}
	runtime.GC() // để số liệu heap cập nhật
	if err := pprof.WriteHeapProfile(heapFile); err != nil {
		panic(err)
	}
	heapFile.Close()
	runtime.KeepAlive(keep)
	for _, p := range []string{cpuPath, heapPath} {
		st, _ := os.Stat(p)
		fmt.Printf("đã ghi %s (%v byte > 0: %v)\n", filepath.Base(p), st.Size(), st.Size() > 0)
	}
	// Output (ví dụ):
	// đã ghi cpu.pprof (1234 byte > 0: true)
	// đã ghi heap.pprof (2345 byte > 0: true)
	//
	// Phân tích (bỏ `defer os.RemoveAll` để giữ file lại):
	//   go tool pprof cpu.pprof            → interactive: top, top -cum, list cpuWork, web
	//   go tool pprof -http=:8080 cpu.pprof → UI web với flame graph
	//   go tool pprof -sample_index=alloc_space heap.pprof
	// Cách phổ biến hơn:
	//   - Trong test:  go test -bench=. -benchmem -cpuprofile cpu.out -memprofile mem.out
	//   - Trong server: import _ "net/http/pprof" rồi
	//       go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30
	//       go tool pprof http://localhost:6060/debug/pprof/heap
	//     (đừng mở endpoint này ra Internet!)
	//   - PGO (Go 1.21+): đặt default.pgo (CPU profile production) cạnh main → build
	//     tối ưu theo profile, thường nhanh hơn 2–14%.

	/* ======================= 7. GC, GOGC, GOMEMLIMIT ======================= */
	fmt.Println("==== 7. GC, GOGC, GOMEMLIMIT ====")
	// GC của Go: concurrent, tri-color mark & sweep, không nén (non-moving), không phân thế hệ.
	// "Stop the world" chỉ vài chục µs. Chi phí GC ∝ lượng heap SỐNG và tần suất cấp phát.
	// GOGC=100 (mặc định): GC chạy khi heap mới cấp phát đạt 100% heap sống sau lần GC trước.
	//   GOGC=200 → ít GC hơn, tốn RAM hơn; GOGC=off → tắt GC.
	// GOMEMLIMIT=512MiB (Go 1.19+): giới hạn mềm tổng bộ nhớ → GC chạy dày hơn khi gần chạm.
	//   Hay dùng trong container: GOMEMLIMIT ≈ 90% memory limit của pod.
	//   Kết hợp GOGC=off + GOMEMLIMIT: chỉ GC khi gần giới hạn.
	old := debug.SetGCPercent(100) // trả về giá trị cũ; tương đương GOGC
	debug.SetGCPercent(old)
	fmt.Println("GOGC hiện tại:", old)                                // Output (ví dụ): GOGC hiện tại: 100
	limit := debug.SetMemoryLimit(-1)                                 // số âm = chỉ đọc, không đổi
	fmt.Println("GOMEMLIMIT mặc định là MaxInt64:", limit == 1<<63-1) // Output: GOMEMLIMIT mặc định là MaxInt64: true

	var ms runtime.MemStats
	runtime.ReadMemStats(&ms) // GOTCHA: hàm này stop-the-world, đừng gọi liên tục
	fmt.Printf("HeapAlloc=%d KB, NumGC=%d\n", ms.HeapAlloc/1024, ms.NumGC)
	// Output (ví dụ): HeapAlloc=6600 KB, NumGC=3
	// Xem log GC: GODEBUG=gctrace=1 go run ./...
	// Thư viện mới hơn cho metrics: runtime/metrics.

	// TIP: Thứ tự tối ưu: (1) thuật toán/IO đúng, (2) đo bằng benchmark + pprof,
	// (3) giảm cấp phát trong hot path, (4) mới tới micro-optimization.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Chạy `go build -gcflags=-m` và tìm dòng "moved to heap: p".
//   2. Bỏ `defer os.RemoveAll(dir)`, in đường dẫn dir, rồi `go tool pprof -top <dir>/cpu.pprof`.
//   3. Chạy với GODEBUG=gctrace=1 và đếm số dòng "gc N @..." xuất hiện.
