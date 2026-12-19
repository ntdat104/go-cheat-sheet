// Bài 04.05 — Type assertions, type switches & interface embedding
// Nguồn: bổ sung (gobyexample chỉ nhắc qua trong interfaces/switch)
// Chạy:  go run ./lessons/04_types/05_type_assertions_and_switches
//
// Mục tiêu:
//   - Dùng x.(T) để lấy giá trị cụ thể từ interface; dạng comma-ok để không panic.
//   - Assert sang interface khác để kiểm tra "khả năng" (capability check).
//   - Dùng type switch để rẽ nhánh theo kiểu động.
//   - Ghép interface bằng interface embedding (io.ReadWriter, io.ReadCloser...).
package main

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

type shape interface{ area() float64 }

type square struct{ side float64 }
type circle struct{ r float64 }

func (s square) area() float64 { return s.side * s.side }
func (c circle) area() float64 { return 3 * c.r * c.r } // làm tròn π=3 cho dễ đọc output

// describe dùng type switch: `switch v := x.(type)`. Trong mỗi case, v có kiểu tương ứng.
func describe(x any) string {
	switch v := x.(type) {
	case nil:
		return "nil"
	case int, int64: // nhiều kiểu trong một case => v giữ nguyên kiểu của x (any)
		return fmt.Sprintf("số nguyên %v", v)
	case string:
		return fmt.Sprintf("chuỗi dài %d", len(v)) // v là string
	case []int:
		return fmt.Sprintf("slice %d phần tử", len(v))
	case error: // có thể là interface — khớp mọi kiểu implement error
		return "lỗi: " + v.Error()
	case fmt.Stringer:
		return "stringer: " + v.String()
	default:
		return fmt.Sprintf("kiểu khác %T", v)
	}
}

type color int

func (c color) String() string { return [...]string{"đỏ", "xanh"}[c] }

/* ---------- Interface embedding ---------- */

type Reader interface{ Read() string }
type Writer interface{ Write(s string) }

// ReadWriter nhúng (embed) 2 interface: method set = hợp của cả hai.
type ReadWriter interface {
	Reader
	Writer
}

type memFile struct{ buf []string }

func (m *memFile) Read() string {
	if len(m.buf) == 0 {
		return ""
	}
	s := m.buf[0]
	m.buf = m.buf[1:]
	return s
}
func (m *memFile) Write(s string) { m.buf = append(m.buf, s) }

// Capability check: io.WriterTo là "tính năng tối ưu" tuỳ chọn. io.Copy làm đúng điều này:
// nếu src implement WriterTo thì gọi src.WriteTo(dst) thay vì copy qua buffer trung gian.
func supportsWriterTo(r io.Reader) bool {
	_, ok := r.(io.WriterTo)
	return ok
}

func main() {
	/* ======================= 1. x.(T) ======================= */
	fmt.Println("==== 1. x.(T) ====")
	var s shape = square{2}

	sq := s.(square)     // assert: "tôi chắc s đang chứa square"
	fmt.Println(sq.side) // Output: 2

	// GOTCHA: assert sai kiểu với dạng 1 giá trị => PANIC.
	func() {
		defer func() { fmt.Println("panic:", recover() != nil) }() // Output: panic: true
		_ = s.(circle)
	}()

	/* ======================= 2. comma-ok ======================= */
	fmt.Println("==== 2. comma-ok ====")
	if c, ok := s.(circle); ok {
		fmt.Println("circle", c.r)
	} else {
		fmt.Println("không phải circle, c =", c) // Output: không phải circle, c = {0}
	}
	// TIP: Khi không chắc 100%, LUÔN dùng comma-ok. Khi thất bại, biến nhận zero value của T.

	// Assert trên nil interface cũng thất bại (ok=false), không panic khi dùng comma-ok.
	var empty shape
	_, ok := empty.(square)
	fmt.Println(ok) // Output: false

	/* ======================= 3. Assert sang interface khác ======================= */
	fmt.Println("==== 3. Assert sang interface khác ====")
	// T có thể là interface: kiểm tra giá trị động có thêm method nào đó không.
	var x any = color(1)
	if st, ok := x.(fmt.Stringer); ok {
		fmt.Println("có String():", st.String()) // Output: có String(): xanh
	}
	fmt.Println(supportsWriterTo(strings.NewReader("x")))                    // Output: true
	fmt.Println(supportsWriterTo(io.LimitReader(strings.NewReader("x"), 1))) // Output: false

	/* ======================= 4. Type switch ======================= */
	fmt.Println("==== 4. Type switch ====")
	inputs := []any{nil, 42, int64(7), "xin chào", []int{1, 2}, errors.New("boom"), color(0), 3.14}
	for _, in := range inputs {
		fmt.Println(describe(in))
	}
	// Output:
	// nil
	// số nguyên 42
	// số nguyên 7
	// chuỗi dài 9   ("xin chào" = 9 byte)
	// slice 2 phần tử
	// lỗi: boom
	// stringer: đỏ
	// kiểu khác float64

	// GOTCHA: thứ tự case quan trọng! Case interface rộng (vd fmt.Stringer) đặt trước sẽ "nuốt"
	// các kiểu cụ thể phía sau. Đặt case cụ thể trước, interface sau.

	// Type switch cũng dùng được không cần biến:
	var sh shape = circle{1}
	switch sh.(type) {
	case square:
		fmt.Println("vuông")
	case circle:
		fmt.Println("tròn") // Output: tròn
	}

	/* ======================= 5. Interface embedding ======================= */
	fmt.Println("==== 5. Interface embedding ====")
	var rw ReadWriter = &memFile{}
	rw.Write("dòng 1")
	rw.Write("dòng 2")
	fmt.Println(rw.Read()) // Output: dòng 1

	// ReadWriter có thể gán cho Reader (tập method lớn hơn => thoả interface nhỏ hơn).
	var r Reader = rw
	fmt.Println(r.Read()) // Output: dòng 2

	// Stdlib dùng embedding khắp nơi:
	//   type ReadWriter interface { Reader; Writer }
	//   type ReadCloser interface { Reader; Closer }
	//   type error interface { Error() string }  (interface built-in)
	var rc io.ReadCloser = io.NopCloser(strings.NewReader("abc"))
	data, _ := io.ReadAll(rc)
	fmt.Println(string(data), rc.Close()) // Output: abc <nil>

	// TIP: Đừng lạm dụng type switch thay cho đa hình. Nếu bạn switch trên các kiểu
	// của CHÍNH MÌNH để gọi hành vi khác nhau, thường nên thêm method vào interface.
	// Type switch hợp lý khi xử lý dữ liệu "mở" như any từ JSON, AST, các loại error...
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Đưa case fmt.Stringer lên đầu trong describe — output nào thay đổi?
//   2. Thêm case map[string]any vào describe in số key.
//   3. Định nghĩa ReadWriteCloser bằng embedding và cho memFile implement nó.
