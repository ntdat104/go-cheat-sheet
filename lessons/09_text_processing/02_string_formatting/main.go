// Bài 09.02 — Định dạng chuỗi nâng cao (verbs, width, flags, Stringer, Formatter)
// Nguồn: https://gobyexample.com/string-formatting (mở rộng thêm)
// Chạy:  go run ./lessons/09_text_processing/02_string_formatting
//
// Mục tiêu:
//   - Hoàn thiện bảng verb: %b %o %x %X %e %g %q %U %x-trên-string, và cờ (flag) + - # 0 space.
//   - Điều khiển width/precision để in bảng thẳng cột; width động bằng `*`; chỉ số đối số %[n].
//   - Tuỳ biến cách một kiểu được in: fmt.Stringer, fmt.GoStringer, fmt.Formatter.
//   - Đọc hiểu thông báo lỗi định dạng như %!d(string=x) và bẫy đệ quy trong String().
//
// Bài 01 đã có %v %+v %#v %T %d %f %s %t %c %p — bài này chỉ nhắc lại phần gốc gobyexample
// rồi đi sâu vào những gì bài 01 chưa có.
package main

import (
	"fmt"
	"os"
	"strings"
)

type point struct {
	x, y int
}

/* ---------- Các kiểu minh hoạ Stringer / GoStringer / Formatter ---------- */

// Celsius cài fmt.Stringer: String() string.
// %v, %s, Println... sẽ tự gọi String().
type Celsius float64

func (c Celsius) String() string { return fmt.Sprintf("%.1f°C", float64(c)) }

// Level là enum kiểu int có String() — mẫu rất hay gặp (log level, trạng thái...).
type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
)

func (l Level) String() string {
	switch l {
	case LevelDebug:
		return "DEBUG"
	case LevelInfo:
		return "INFO"
	case LevelWarn:
		return "WARN"
	}
	return fmt.Sprintf("Level(%d)", int(l)) // ép về int để tránh đệ quy vào String()
}

// Secret cài cả Stringer và GoStringer — để KHÔNG lộ mật khẩu ra log,
// kể cả khi ai đó in bằng %#v.
type Secret string

func (Secret) String() string   { return "******" }
func (Secret) GoString() string { return `Secret("******")` }

// Money cài fmt.Formatter: toàn quyền xử lý mọi verb và flag.
type Money struct {
	Cents    int64
	Currency string
}

func (m Money) Format(f fmt.State, verb rune) {
	switch verb {
	case 'v', 's':
		s := fmt.Sprintf("%d.%02d %s", m.Cents/100, m.Cents%100, m.Currency)
		// Tôn trọng width & flag '-' do người gọi truyền vào (ví dụ %-15v).
		if w, ok := f.Width(); ok && len(s) < w {
			pad := strings.Repeat(" ", w-len(s))
			if f.Flag('-') {
				s += pad
			} else {
				s = pad + s
			}
		}
		fmt.Fprint(f, s)
	case 'd':
		fmt.Fprintf(f, "%d", m.Cents)
	default:
		// Giống cách fmt báo verb không hỗ trợ.
		fmt.Fprintf(f, "%%!%c(Money=%d)", verb, m.Cents)
	}
}

// BadStringer minh hoạ bẫy đệ quy vô hạn (KHÔNG gọi hàm này trong main).
type BadStringer struct{ Name string }

// GOTCHA: Sprintf("%v", b) bên trong String() lại gọi String() → đệ quy vô hạn → stack overflow.
// Cách sửa: in từng field, hoặc chuyển sang kiểu khác không có method: type plain BadStringer.
func (b BadStringer) String() string {
	type plain BadStringer // kiểu mới không kế thừa method String
	return fmt.Sprintf("Bad%+v", plain(b))
}

func main() {
	/* ======================= 1. Ví dụ gốc gobyexample ======================= */
	fmt.Println("==== 1. gobyexample ====")
	p := point{1, 2}
	fmt.Printf("struct1: %v\n", p)  // Output: struct1: {1 2}
	fmt.Printf("struct2: %+v\n", p) // Output: struct2: {x:1 y:2}
	fmt.Printf("struct3: %#v\n", p) // Output: struct3: main.point{x:1, y:2}
	fmt.Printf("type: %T\n", p)     // Output: type: main.point
	fmt.Printf("bool: %t\n", true)  // Output: bool: true
	fmt.Printf("int: %d\n", 123)    // Output: int: 123
	fmt.Printf("bin: %b\n", 14)     // Output: bin: 1110
	fmt.Printf("char: %c\n", 33)    // Output: char: !
	fmt.Printf("hex: %x\n", 456)    // Output: hex: 1c8

	fmt.Printf("float1: %f\n", 78.9)        // Output: float1: 78.900000
	fmt.Printf("float2: %e\n", 123400000.0) // Output: float2: 1.234000e+08
	fmt.Printf("float3: %E\n", 123400000.0) // Output: float3: 1.234000E+08

	fmt.Printf("str1: %s\n", "\"string\"") // Output: str1: "string"
	fmt.Printf("str2: %q\n", "\"string\"") // Output: str2: "\"string\""
	fmt.Printf("str3: %x\n", "hex this")   // Output: str3: 6865782074686973
	fmt.Printf("pointer: %p\n", &p)        // Output (ví dụ): pointer: 0xc0000ba000

	fmt.Printf("width1: |%6d|%6d|\n", 12, 345)         // Output: width1: |    12|   345|
	fmt.Printf("width2: |%6.2f|%6.2f|\n", 1.2, 3.45)   // Output: width2: |  1.20|  3.45|
	fmt.Printf("width3: |%-6.2f|%-6.2f|\n", 1.2, 3.45) // Output: width3: |1.20  |3.45  |
	fmt.Printf("width4: |%6s|%6s|\n", "foo", "b")      // Output: width4: |   foo|     b|
	fmt.Printf("width5: |%-6s|%-6s|\n", "foo", "b")    // Output: width5: |foo   |b     |

	s := fmt.Sprintf("sprintf: a %s", "string")
	fmt.Println(s) // Output: sprintf: a string
	// Fprintf ghi vào io.Writer bất kỳ — ở đây là os.Stderr (luồng lỗi, tách khỏi stdout).
	fmt.Fprintf(os.Stderr, "io: an %s\n", "error") // (in ra stderr) io: an error

	/* ======================= 2. Số nguyên: cơ số và cờ ======================= */
	fmt.Println("\n==== 2. Integers ====")
	n := 255
	fmt.Printf("%b | %o | %O | %x | %X\n", n, n, n, n, n) // Output: 11111111 | 377 | 0o377 | ff | FF
	fmt.Printf("%#b | %#o | %#x | %#X\n", n, n, n, n)     // Output: 0b11111111 | 0377 | 0xff | 0XFF
	fmt.Printf("|%+d|%+d|\n", 5, -5)                      // Output: |+5|-5|   (+ luôn in dấu)
	fmt.Printf("|% d|% d|\n", 5, -5)                      // Output: | 5|-5|   (space: chừa chỗ cho dấu)
	fmt.Printf("|%05d|%-5d|%5d|\n", 42, 42, 42)           // Output: |00042|42   |   42|
	fmt.Printf("|%08b|\n", 5)                             // Output: |00000101|  (hay dùng cho bitmask)
	// %c và %U cho rune (Unicode code point).
	fmt.Printf("%c %U %#U\n", 'ệ', 'ệ', 'ệ') // Output: ệ U+1EC7 U+1EC7 'ệ'

	/* ======================= 3. Số thực ======================= */
	fmt.Println("\n==== 3. Floats ====")
	x := 1234.5678
	fmt.Printf("%f | %.2f | %8.2f | %-8.2f| %08.2f\n", x, x, x, x, x)
	// Output: 1234.567800 | 1234.57 |  1234.57 | 1234.57 | 01234.57
	fmt.Printf("%e | %.2e | %E\n", x, x, x) // Output: 1.234568e+03 | 1.23e+03 | 1.234568E+03
	// %g chọn tự động giữa %f và %e, bỏ số 0 thừa — gọn nhất cho số "bất kỳ".
	fmt.Printf("%g | %g | %g\n", x, 1e21, 0.000001) // Output: 1234.5678 | 1e+21 | 1e-06
	fmt.Printf("%.3g\n", x)                         // Output: 1.23e+03  (precision của %g = số chữ số có nghĩa)
	a, b := 0.1, 0.2
	fmt.Printf("%v\n", a+b) // Output: 0.30000000000000004
	// (Viết thẳng 0.1+0.2 sẽ in 0.3 vì hằng số được tính chính xác lúc biên dịch!)
	// GOTCHA: float nhị phân không biểu diễn chính xác 0.1 → đừng dùng float cho tiền; dùng int (cents).

	/* ======================= 4. Chuỗi và byte ======================= */
	fmt.Println("\n==== 4. Strings & bytes ====")
	str := "Xin chào\n"
	// Precision của %s = số RUNE tối đa được in (an toàn với UTF-8, khác với slicing str[:n] theo byte).
	fmt.Printf("%.6s|\n", str)               // Output: Xin ch|
	fmt.Printf("%.7s|\n", str)               // Output: Xin chà|
	fmt.Printf("|%-10.3s|\n", str)           // Output: |Xin       |  (kết hợp width + precision)
	fmt.Printf("%q\n", str)                  // Output: "Xin chào\n"
	fmt.Printf("%+q\n", str)                 // Output: "Xin chào\n"  (+ : chỉ dùng ASCII)
	fmt.Printf("%#q\n", "raw")               // Output: `raw`  (# : dùng backtick nếu được)
	fmt.Printf("%x\n", "Go")                 // Output: 476f
	fmt.Printf("% x\n", "Go!")               // Output: 47 6f 21  (space: cách nhau giữa các byte)
	fmt.Printf("% X\n", []byte{1, 171, 255}) // Output: 01 AB FF
	fmt.Printf("%q\n", []string{"a b", "c"}) // Output: ["a b" "c"]  (%q rất tiện để debug khoảng trắng)
	fmt.Printf("%q\n", 'x')                  // Output: 'x'

	/* ======================= 5. Width động & chỉ số đối số ======================= */
	fmt.Println("\n==== 5. Dynamic width & arg index ====")
	// `*` lấy width/precision từ đối số.
	fmt.Printf("|%*d|%-*d|\n", 6, 7, 4, 8) // Output: |     7|8   |
	fmt.Printf("|%.*f|\n", 3, 3.14159)     // Output: |3.142|
	// %[n] dùng lại đối số thứ n (đếm từ 1) — không phải truyền lặp.
	fmt.Printf("%[1]d = %[1]b = %#[1]x\n", 10)    // Output: 10 = 1010 = 0xa
	fmt.Printf("%[2]s %[1]s\n", "world", "hello") // Output: hello world

	// Bảng thẳng cột: tính width của cột dài nhất rồi dùng `*`.
	items := []struct {
		Name  string
		Price float64
	}{{"Phở", 45000}, {"Bánh mì", 25000}, {"Cà phê sữa đá", 29000}}
	maxw := 0
	for _, it := range items {
		maxw = max(maxw, len([]rune(it.Name)))
	}
	for _, it := range items {
		// GOTCHA: width của %s đếm theo RUNE, nên tiếng Việt có dấu vẫn thẳng cột
		// (trừ ký tự tổ hợp / emoji / CJK chiếm 2 ô — khi đó dùng text/tabwriter hoặc thư viện ngoài).
		fmt.Printf("%-*s %10.0f\n", maxw, it.Name, it.Price)
	}
	// Output:
	// Phở                45000
	// Bánh mì            25000
	// Cà phê sữa đá      29000

	/* ======================= 6. Composite: map, slice, pointer, nil ======================= */
	fmt.Println("\n==== 6. Composite values ====")
	m := map[string]int{"b": 2, "a": 1, "c": 3}
	fmt.Println(m)                                                            // Output: map[a:1 b:2 c:3]  (fmt SẮP XẾP key khi in map → output ổn định)
	fmt.Printf("%v | %d | %x\n", []int{10, 11}, []int{10, 11}, []int{10, 11}) // Output: [10 11] | [10 11] | [a b]
	pp := &point{3, 4}
	fmt.Printf("%v %+v\n", pp, pp) // Output: &{3 4} &{x:3 y:4}
	var ip *int
	var e error
	fmt.Printf("%v %v %d\n", ip, e, []int(nil))  // Output: <nil> <nil> []
	fmt.Printf("%#v %#v\n", []int(nil), []int{}) // Output: []int(nil) []int{}  (%#v phân biệt nil vs rỗng)

	/* ======================= 7. Stringer / GoStringer / Formatter ======================= */
	fmt.Println("\n==== 7. Stringer, GoStringer, Formatter ====")
	t := Celsius(36.6)
	fmt.Println(t)                                   // Output: 36.6°C
	fmt.Printf("%v | %s | %.2f\n", t, t, float64(t)) // Output: 36.6°C | 36.6°C | 36.60
	// GOTCHA: %v/%s gọi String(); còn %d (và %x, %o...) trên kiểu số vẫn in GIÁ TRỊ SỐ gốc.
	lv := LevelWarn
	fmt.Printf("%v | %s | %d\n", lv, lv, lv) // Output: WARN | WARN | 2

	pw := Secret("hunter2")
	fmt.Printf("%v | %s | %#v\n", pw, pw, pw) // Output: ****** | ****** | Secret("******")
	type Login struct {
		User string
		Pass Secret
	}
	fmt.Printf("%+v\n", Login{"tí", "hunter2"}) // Output: {User:tí Pass:******}  (Stringer áp dụng cả với field lồng)

	price := Money{Cents: 129900, Currency: "VND"}
	fmt.Printf("[%v]\n", price)    // Output: [1299.00 VND]
	fmt.Printf("[%15v]\n", price)  // Output: [    1299.00 VND]
	fmt.Printf("[%-15s]\n", price) // Output: [1299.00 VND    ]
	fmt.Printf("%d\n", price)      // Output: 129900
	fmt.Printf("%x\n", price)      // Output: %!x(Money=129900)

	fmt.Println(BadStringer{"ok"}) // Output: Bad{Name:ok}

	// TIP: Method String() nên dùng receiver giá trị (value receiver) để cả T và *T đều in đẹp.
	// Nếu khai báo trên *T, fmt.Println(t) với t là giá trị sẽ KHÔNG gọi String().

	/* ======================= 8. Lỗi định dạng ======================= */
	fmt.Println("\n==== 8. Format errors ====")
	// fmt không panic khi sai verb — nó nhúng thông báo lỗi vào output. `go vet` bắt được hết các lỗi này.
	// Ở đây format nằm trong biến (không phải hằng) nên vet không kiểm tra được — cố ý để xem lỗi.
	cases := []struct {
		format string
		args   []any
	}{
		{"%d", []any{"x"}},  // Output: %!d(string=x)       — sai kiểu
		{"%d %d", []any{1}}, // Output: 1 %!d(MISSING)      — thiếu đối số
		{"%d", []any{1, 2}}, // Output: 1%!(EXTRA int=2)    — thừa đối số
		{"%z", []any{1}},    // Output: %!z(int=1)          — verb không tồn tại
		{"%s", []any{nil}},  // Output: %!s(<nil>)
	}
	for _, c := range cases {
		fmt.Println(fmt.Sprintf(c.format, c.args...))
	}
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. In số 3735928559 ở dạng hex HOA có tiền tố 0X, và dạng nhị phân 32 bit đệm số 0.
//   2. Đổi String() của Celsius sang pointer receiver (func (c *Celsius) String()) — fmt.Println(t) in gì?
//   3. Thêm case 'q' cho Money.Format để in "1299.00 VND" có dấu nháy kép.
