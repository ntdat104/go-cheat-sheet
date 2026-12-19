// Bài 04.01 — Pointers (con trỏ)
// Nguồn: https://gobyexample.com/pointers (mở rộng thêm)
// Chạy:  go run ./lessons/04_types/01_pointers
//
// Mục tiêu:
//   - Hiểu Go luôn truyền theo giá trị (pass by value) và pointer giúp "chia sẻ" dữ liệu.
//   - Thành thạo & (lấy địa chỉ), * (dereference — truy cập giá trị tại địa chỉ), new(T).
//   - Nhận diện nil pointer và tránh panic "nil pointer dereference".
//   - Biết khi nào NÊN và KHÔNG NÊN dùng pointer; Go không có pointer arithmetic.
package main

import "fmt"

// zeroval nhận tham số kiểu int => Go sao chép giá trị vào ival.
// Gán ival = 0 chỉ đổi bản sao, biến của hàm gọi không bị ảnh hưởng.
func zeroval(ival int) {
	ival = 0
}

// zeroptr nhận *int — một pointer (con trỏ) tới int.
// *iptr = 0 là "dereference": đi tới địa chỉ mà iptr trỏ tới và ghi 0 vào đó.
func zeroptr(iptr *int) {
	*iptr = 0
}

type point struct {
	X, Y int
}

// newPoint trả về pointer tới biến cục bộ. Trong C điều này là lỗi (dangling pointer),
// nhưng Go có garbage collector + escape analysis: compiler thấy p "thoát" khỏi hàm
// nên cấp phát p trên heap. Hoàn toàn an toàn.
func newPoint(x, y int) *point {
	p := point{X: x, Y: y}
	return &p
}

// move sửa struct qua pointer. Với pointer tới struct, p.X tự động là (*p).X.
func move(p *point, dx, dy int) {
	p.X += dx
	p.Y += dy
}

// safeLen minh hoạ cách phòng thủ với nil pointer.
func safeLen(s *string) int {
	if s == nil {
		return 0
	}
	return len(*s)
}

// ptr là helper generic phổ biến để lấy pointer tới một literal
// (vì không viết được &5 hay &"abc").
func ptr[T any](v T) *T { return &v }

func main() {
	/* ======================= 1. Truyền giá trị vs truyền pointer ======================= */
	fmt.Println("==== 1. Truyền giá trị vs truyền pointer ====")
	i := 1
	fmt.Println("initial:", i) // Output: initial: 1

	zeroval(i)
	fmt.Println("zeroval:", i) // Output: zeroval: 1

	// &i cho địa chỉ bộ nhớ của i, tức là một *int trỏ tới i.
	zeroptr(&i)
	fmt.Println("zeroptr:", i) // Output: zeroptr: 0

	// Pointer có thể in ra được — là địa chỉ hex.
	fmt.Println("pointer:", &i) // Output (ví dụ): pointer: 0xc000012345

	/* ======================= 2. & và * ======================= */
	fmt.Println("==== 2. & và * ====")
	x := 10
	p := &x                          // p có kiểu *int
	fmt.Printf("type of p: %T\n", p) // Output: type of p: *int
	fmt.Println(*p)                  // Output: 10
	*p = 20                          // ghi qua pointer
	fmt.Println(x)                   // Output: 20

	pp := &p // pointer tới pointer (**int) — hiếm khi cần trong Go
	**pp = 30
	fmt.Println(x) // Output: 30

	/* ======================= 3. new(T) ======================= */
	fmt.Println("==== 3. new(T) ====")
	// new(T) cấp phát một T có zero value và trả về *T.
	n := new(int)
	fmt.Println(*n) // Output: 0
	*n = 42
	fmt.Println(*n) // Output: 42

	// Với struct, &T{...} phổ biến hơn new(T) vì khởi tạo field được luôn.
	a := new(point)
	b := &point{X: 1, Y: 2}
	fmt.Println(*a, *b) // Output: {0 0} {1 2}

	// TIP: helper ptr(v) hữu ích khi struct có field kiểu *int/*string (ví dụ JSON optional).
	age := ptr(18)
	fmt.Println(*age) // Output: 18

	/* ======================= 4. Pointer tới struct ======================= */
	fmt.Println("==== 4. Pointer tới struct ====")
	pt := newPoint(1, 1)
	move(pt, 2, 3)
	fmt.Println(*pt) // Output: {3 4}
	fmt.Println(pt)  // Output: &{3 4}  (fmt in &{...} cho pointer tới struct)

	// Hai pointer bằng nhau (==) khi trỏ cùng địa chỉ, KHÔNG phải khi giá trị bằng nhau.
	q1, q2 := &point{1, 2}, &point{1, 2}
	fmt.Println(q1 == q2, *q1 == *q2) // Output: false true

	/* ======================= 5. nil pointer ======================= */
	fmt.Println("==== 5. nil pointer ====")
	var np *point          // zero value của mọi pointer là nil
	fmt.Println(np == nil) // Output: true

	var s *string
	fmt.Println(safeLen(s)) // Output: 0
	str := "xin chào"
	fmt.Println(safeLen(&str)) // Output: 9  (len tính theo byte: 8 ký tự nhưng "à" chiếm 2 byte)

	// GOTCHA: dereference nil pointer => panic: runtime error: invalid memory address
	// or nil pointer dereference. Ta bắt panic chỉ để minh hoạ (recover học ở chặng 06).
	func() {
		defer func() {
			fmt.Println("recovered:", recover() != nil) // Output: recovered: true
		}()
		fmt.Println(np.X) // panic tại đây
	}()

	/* ======================= 6. Không có pointer arithmetic ======================= */
	fmt.Println("==== 6. Không có pointer arithmetic ====")
	// Trong C có thể viết p++ để nhảy sang phần tử tiếp theo. Go KHÔNG cho phép:
	//   p++        // compile error: invalid operation
	//   p + 1      // compile error
	// Điều này giúp Go an toàn bộ nhớ. (Package unsafe có thể làm được nhưng chỉ dành cho
	// code cấp thấp đặc biệt — đừng dùng trong code ứng dụng.)
	arr := [3]int{10, 20, 30}
	second := &arr[1] // lấy địa chỉ phần tử thì được
	*second = 99
	fmt.Println(arr) // Output: [10 99 30]

	/* ======================= 7. Khi nào dùng pointer? ======================= */
	fmt.Println("==== 7. Khi nào dùng pointer? ====")
	// NÊN dùng pointer khi:
	//   1) Hàm/method cần THAY ĐỔI dữ liệu của bên gọi.
	//   2) Struct lớn, sao chép tốn kém (vài trăm byte trở lên, gọi nhiều lần).
	//   3) Cần biểu diễn "không có giá trị" (nil) — ví dụ field optional *int.
	//   4) Struct chứa thứ KHÔNG được sao chép: sync.Mutex, sync.WaitGroup...
	//
	// KHÔNG cần pointer khi:
	//   - Slice, map, channel, function: bản thân chúng đã là "header" tham chiếu tới dữ liệu
	//     bên dưới. Truyền *[]int hay *map[...] gần như không bao giờ cần.
	//   - Kiểu nhỏ bất biến (int, string, time.Time, struct nhỏ): truyền giá trị đơn giản và
	//     thường nhanh hơn vì tránh cấp phát heap.
	m := map[string]int{}
	addKey(m)      // không cần &m
	fmt.Println(m) // Output: map[go:1]

	// GOTCHA: string trong Go là bất biến; *string KHÔNG giúp tiết kiệm bộ nhớ vì
	// truyền string chỉ sao chép header 16 byte (pointer + len).

	// GOTCHA: pointer tới phần tử slice có thể "lạc" sau append nếu slice cấp phát lại mảng mới.
	sl := make([]int, 1, 1)
	first := &sl[0]
	sl = append(sl, 2) // vượt capacity => mảng mới
	*first = 100       // ghi vào mảng CŨ
	fmt.Println(sl)    // Output: [0 2]
}

func addKey(m map[string]int) { m["go"] = 1 }

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Viết hàm swap(a, b *int) đổi giá trị hai biến. Gọi với swap(&x, &y).
//   2. Bỏ kiểm tra nil trong safeLen rồi gọi safeLen(nil) — quan sát panic.
//   3. Đổi move thành nhận point (không pointer) — điểm có còn di chuyển không? Tại sao?
