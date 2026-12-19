// Bài 04.04 — Interfaces
// Nguồn: https://gobyexample.com/interfaces (mở rộng thêm)
// Chạy:  go run ./lessons/04_types/04_interfaces
//
// Mục tiêu:
//   - Interface là tập chữ ký method; kiểu thoả mãn interface một cách NGẦM ĐỊNH (implicit).
//   - Làm quen interface nhỏ kinh điển: fmt.Stringer, io.Reader, io.Writer, error.
//   - Hiểu bẫy kinh điển: nil interface vs interface chứa nil pointer.
//   - Áp dụng "accept interfaces, return structs" và hiểu any = interface{}.
package main

import (
	"fmt"
	"io"
	"math"
	"strings"
)

// geometry là interface cho hình học.
type geometry interface {
	area() float64
	perim() float64
}

type rect struct {
	width, height float64
}
type circle struct {
	radius float64
}

// Để rect "implement" geometry, chỉ cần có đủ các method. KHÔNG có từ khoá `implements`.
func (r rect) area() float64  { return r.width * r.height }
func (r rect) perim() float64 { return 2*r.width + 2*r.height }

func (c circle) area() float64  { return math.Pi * c.radius * c.radius }
func (c circle) perim() float64 { return 2 * math.Pi * c.radius }

// measure làm việc với BẤT KỲ geometry nào.
func measure(g geometry) {
	fmt.Println(g)
	fmt.Println(g.area())
	fmt.Println(g.perim())
}

// detectCircle dùng type assertion (chi tiết ở bài 04.05) để biết kiểu cụ thể bên trong.
func detectCircle(g geometry) {
	if c, ok := g.(circle); ok {
		fmt.Println("circle with radius", c.radius)
	}
}

// TIP: kiểm tra tại compile time rằng kiểu thoả interface (idiom rất phổ biến):
var _ geometry = rect{}
var _ geometry = circle{}

/* ---------- fmt.Stringer ---------- */

// Stringer chỉ có 1 method: String() string. fmt tự gọi nó khi in.
type money int64 // đơn vị: đồng

func (m money) String() string { return fmt.Sprintf("%d VND", int64(m)) }

/* ---------- io.Reader tự viết ---------- */

// upperReader bọc một io.Reader khác và chuyển chữ thành HOA — mẫu "decorator" rất Go.
type upperReader struct{ src io.Reader }

func (u upperReader) Read(p []byte) (int, error) {
	n, err := u.src.Read(p)
	for i := 0; i < n; i++ {
		if p[i] >= 'a' && p[i] <= 'z' {
			p[i] -= 'a' - 'A'
		}
	}
	return n, err
}

/* ---------- Bẫy nil interface ---------- */

type myErr struct{}

func (*myErr) Error() string { return "my error" }

// badFind trả về *myErr (có thể nil) dưới dạng error => BẪY!
func badFind(fail bool) error {
	var e *myErr // nil pointer
	if fail {
		e = &myErr{}
	}
	return e // dù e == nil, error trả về KHÁC nil vì mang kiểu *myErr
}

// goodFind trả về nil tường minh khi không có lỗi.
func goodFind(fail bool) error {
	if fail {
		return &myErr{}
	}
	return nil
}

/* ---------- Accept interfaces, return structs ---------- */

// countLines nhận io.Reader (interface nhỏ nhất cần thiết) => dùng được với file, network,
// strings.Reader, bytes.Buffer, gzip.Reader... và dễ test.
func countLines(r io.Reader) (int, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return 0, err
	}
	if len(data) == 0 {
		return 0, nil
	}
	return strings.Count(string(data), "\n") + 1, nil
}

// Store là struct cụ thể; NewStore trả về *Store chứ không trả về interface.
// Bên dùng tự định nghĩa interface nhỏ họ cần (interface thuộc về phía người DÙNG).
type Store struct{ data map[string]string }

func NewStore() *Store               { return &Store{data: map[string]string{}} }
func (s *Store) Get(k string) string { return s.data[k] }
func (s *Store) Set(k, v string)     { s.data[k] = v }
func (s *Store) Delete(k string)     { delete(s.data, k) }

// getter là interface nhỏ khai báo ở phía consumer, chỉ gồm method mà greet cần.
type getter interface{ Get(k string) string }

func greet(g getter) string { return "Xin chào " + g.Get("name") }

func main() {
	/* ======================= 1. Implicit implementation ======================= */
	fmt.Println("==== 1. Implicit implementation ====")
	r := rect{width: 3, height: 4}
	c := circle{radius: 5}
	measure(r)
	// Output:
	// {3 4}
	// 12
	// 14
	measure(c)
	// Output:
	// {5}
	// 78.53981633974483
	// 31.41592653589793
	detectCircle(r) // (không in gì)
	detectCircle(c) // Output: circle with radius 5

	// Slice interface chứa nhiều kiểu cụ thể khác nhau — đa hình (polymorphism) kiểu Go.
	total := 0.0
	for _, g := range []geometry{r, c, rect{1, 1}} {
		total += g.area()
	}
	fmt.Printf("%.2f\n", total) // Output: 91.54

	/* ======================= 2. Interface nhỏ: Stringer, Reader ======================= */
	fmt.Println("==== 2. Interface nhỏ: Stringer, Reader ====")
	fmt.Println(money(50000))                   // Output: 50000 VND
	fmt.Printf("%v | %s\n", money(1), money(2)) // Output: 1 VND | 2 VND

	// io.Reader: Read(p []byte) (n int, err error). Một method thôi nhưng cả hệ sinh thái dựa vào nó.
	var src io.Reader = strings.NewReader("hello gopher")
	out, _ := io.ReadAll(upperReader{src})
	fmt.Println(string(out)) // Output: HELLO GOPHER

	// TIP: "The bigger the interface, the weaker the abstraction." — Rob Pike.
	// Interface 1–3 method dễ implement, dễ mock, dễ kết hợp (io.ReadWriter = Reader + Writer).

	/* ======================= 3. Giá trị interface: (type, value) ======================= */
	fmt.Println("==== 3. Giá trị interface: (type, value) ====")
	// Một giá trị interface gồm 2 phần: kiểu động (dynamic type) và giá trị động.
	var g geometry
	fmt.Println(g == nil) // Output: true  (cả type và value đều nil)
	fmt.Printf("%T\n", g) // Output: <nil>
	g = r
	fmt.Printf("%T %v\n", g, g) // Output: main.rect {3 4}

	// GOTCHA: gọi method trên nil interface => panic (không có kiểu để biết gọi method nào).

	/* ======================= 4. BẪY: interface chứa nil pointer ======================= */
	fmt.Println("==== 4. BẪY: interface chứa nil pointer ====")
	err := badFind(false)
	fmt.Println(err == nil) // Output: false   (!!!)
	fmt.Printf("%T\n", err) // Output: *main.myErr
	err = goodFind(false)
	fmt.Println(err == nil) // Output: true
	// GOTCHA: interface chỉ == nil khi CẢ type lẫn value là nil. Gán một (*T)(nil) vào interface
	// thì type = *T ≠ nil. Quy tắc: hàm trả về error thì `return nil` tường minh,
	// đừng bao giờ trả về biến pointer kiểu lỗi cụ thể có thể nil.

	/* ======================= 5. Accept interfaces, return structs ======================= */
	fmt.Println("==== 5. Accept interfaces, return structs ====")
	n, _ := countLines(strings.NewReader("a\nb\nc"))
	fmt.Println(n) // Output: 3

	st := NewStore()
	st.Set("name", "Gopher")
	fmt.Println(greet(st)) // Output: Xin chào Gopher
	// Test greet chỉ cần một fake nhỏ:
	fmt.Println(greet(fakeGetter{})) // Output: Xin chào Test

	/* ======================= 6. any ======================= */
	fmt.Println("==== 6. any ====")
	// any là alias của interface{} (Go 1.18+): interface rỗng, MỌI kiểu đều thoả mãn.
	var things []any = []any{1, "hai", 3.0, r, nil}
	for _, t := range things {
		fmt.Printf("%T ", t)
	}
	fmt.Println() // Output: int string float64 main.rect <nil>
	// TIP: hạn chế dùng any — mất kiểm tra kiểu ở compile time. Thường generics (chặng 05)
	// hoặc interface có method là lựa chọn tốt hơn.
}

type fakeGetter struct{}

func (fakeGetter) Get(string) string { return "Test" }

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Thêm kiểu triangle implement geometry; thêm vào slice ở section 1.
//   2. Đổi area của rect thành pointer receiver; dòng nào lỗi compile? Vì sao?
//   3. Viết countingWriter implement io.Writer đếm số byte được ghi, dùng với fmt.Fprintf.
