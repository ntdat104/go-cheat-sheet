// Bài 09.03 — Các hàm xử lý chuỗi (package strings)
// Nguồn: https://gobyexample.com/string-functions (mở rộng thêm)
// Chạy:  go run ./lessons/09_text_processing/03_string_functions
//
// Mục tiêu:
//   - Thuộc "bản đồ" package strings: so sánh, tìm kiếm, tách/ghép, đổi hoa thường, thay thế, cắt gọt.
//   - Dùng strings.Builder để nối chuỗi hiệu quả; strings.Cut/CutPrefix/CutSuffix thay cho Index + slicing.
//   - Biết các iterator Go 1.24 (Lines, SplitSeq, FieldsSeq) để duyệt mà không cấp phát slice.
//   - Biết package bytes có API song song cho []byte.
//   - Hiểu string là chuỗi BYTE (UTF-8), không phải chuỗi ký tự.
package main

import (
	"bytes"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// p là alias ngắn cho fmt.Println — y như ví dụ gốc của gobyexample.
var p = fmt.Println

func main() {
	s := " Hello, GoLang! "

	/* ======================= 0. Ví dụ gốc gobyexample ======================= */
	// Lưu ý: đây là các HÀM của package strings, không phải method của string,
	// nên luôn truyền chuỗi cần xử lý làm đối số đầu tiên.
	fmt.Println("==== 0. gobyexample ====")
	p("Contains:  ", strings.Contains("test", "es"))        // Output: Contains:   true
	p("Count:     ", strings.Count("test", "t"))            // Output: Count:      2
	p("HasPrefix: ", strings.HasPrefix("test", "te"))       // Output: HasPrefix:  true
	p("HasSuffix: ", strings.HasSuffix("test", "st"))       // Output: HasSuffix:  true
	p("Index:     ", strings.Index("test", "e"))            // Output: Index:      1
	p("Join:      ", strings.Join([]string{"a", "b"}, "-")) // Output: Join:       a-b
	p("Repeat:    ", strings.Repeat("a", 5))                // Output: Repeat:     aaaaa
	p("Replace:   ", strings.Replace("foo", "o", "0", -1))  // Output: Replace:    f00   (-1 = thay tất cả)
	p("Replace:   ", strings.Replace("foo", "o", "0", 1))   // Output: Replace:    f0o
	p("Split:     ", strings.Split("a-b-c-d-e", "-"))       // Output: Split:      [a b c d e]
	p("ToLower:   ", strings.ToLower("TEST"))               // Output: ToLower:    test
	p("ToUpper:   ", strings.ToUpper("test"))               // Output: ToUpper:    TEST

	fmt.Println("\n==== 1. Comparison ====")
	// Compare hiếm khi cần — dùng ==, <, > trực tiếp nhanh và dễ đọc hơn.
	fmt.Println(strings.Compare("a", "b"))     // -1
	fmt.Println(strings.EqualFold("Go", "go")) // true (so sánh không phân biệt hoa thường, theo Unicode)
	// TIP: dùng EqualFold thay vì ToLower(a) == ToLower(b) — không cấp phát chuỗi mới.

	fmt.Println("\n==== 2. Contains & Searching ====")
	fmt.Println(strings.Contains(s, "Go"))                 // true
	fmt.Println(strings.ContainsAny("team", "i"))          // false
	fmt.Println(strings.ContainsRune("gopher", 'p'))       // true
	fmt.Println(strings.HasPrefix("gopher", "go"))         // true
	fmt.Println(strings.HasSuffix("filename.txt", ".txt")) // true
	fmt.Println(strings.Index("hello", "l"))               // 2
	fmt.Println(strings.IndexAny("team", "aeiou"))         // 1
	fmt.Println(strings.IndexByte("hello", 'o'))           // 4
	fmt.Println(strings.IndexRune("héllo", 'é'))           // 1
	fmt.Println(strings.LastIndex("hello", "l"))           // 3
	fmt.Println(strings.LastIndexAny("hello", "ol"))       // 4
	fmt.Println(strings.LastIndexByte("hello", 'l'))       // 3
	// Bổ sung: ContainsFunc / IndexFunc nhận hàm điều kiện trên từng rune.
	fmt.Println(strings.ContainsFunc("abc1", unicode.IsDigit)) // true
	fmt.Println(strings.IndexFunc("abc1", unicode.IsDigit))    // 3
	// GOTCHA: Index trả về vị trí BYTE, không phải vị trí ký tự.
	fmt.Println(strings.Index("héllo", "l")) // 3 (vì 'é' chiếm 2 byte)

	fmt.Println("\n==== 3. Splitting & Joining ====")
	fmt.Println(strings.Split("a,b,c", ","))          // [a b c]
	fmt.Println(strings.SplitN("a,b,c", ",", 2))      // [a b,c]
	fmt.Println(strings.SplitAfter("a,b,c", ","))     // [a, b, c]
	fmt.Println(strings.SplitAfterN("a,b,c", ",", 2)) // [a, b,c]
	fmt.Println(strings.Fields("  foo bar  baz "))    // [foo bar baz]
	fmt.Println(strings.FieldsFunc("a,b;c", func(r rune) bool {
		return r == ',' || r == ';'
	})) // [a b c]
	fmt.Println(strings.Join([]string{"a", "b", "c"}, "-")) // a-b-c
	// GOTCHA: Split chuỗi rỗng trả về slice CÓ 1 phần tử rỗng, không phải slice rỗng.
	fmt.Println(len(strings.Split("", ",")))       // 1
	fmt.Println(len(strings.Fields("")))           // 0  ← Fields mới cho slice rỗng
	fmt.Printf("%q\n", strings.Split("a,,b", ",")) // ["a" "" "b"]  (giữ phần tử rỗng)

	fmt.Println("\n==== 4. Case Conversion ====")
	fmt.Println(strings.ToLower("GoLang")) // golang
	fmt.Println(strings.ToUpper("GoLang")) // GOLANG
	fmt.Println(strings.ToTitle("go"))     // GO
	// *Special: quy tắc hoa/thường riêng của từng ngôn ngữ (ví dụ chữ i có chấm của tiếng Thổ Nhĩ Kỳ).
	fmt.Println(strings.ToLowerSpecial(unicode.TurkishCase, "İSTANBUL")) // istanbul
	fmt.Println(strings.ToUpperSpecial(unicode.TurkishCase, "istanbul")) // İSTANBUL
	fmt.Println(strings.ToTitleSpecial(unicode.TurkishCase, "istanbul")) // İSTANBUL
	fmt.Println(strings.ToUpper("tiếng việt"))                           // TIẾNG VIỆT (Unicode-aware)
	// TIP: strings.Title đã deprecated; dùng golang.org/x/text/cases nếu cần "Title Case" đúng chuẩn.

	fmt.Println("\n==== 5. Counting ====")
	fmt.Println(strings.Count("cheese", "e")) // 3
	// GOTCHA: Count với sep rỗng trả về (số rune + 1).
	fmt.Println(strings.Count("five", "")) // 5

	fmt.Println("\n==== 6. Replacement ====")
	fmt.Println(strings.Replace("oink oink oink", "oink", "moo", 2)) // moo moo oink
	fmt.Println(strings.ReplaceAll("foo", "o", "e"))                 // fee
	// Map áp dụng hàm cho từng rune; trả về rune âm để XOÁ rune đó.
	fmt.Println(strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) {
			return unicode.ToUpper(r)
		}
		return r
	}, "Hello, Go!")) // HELLO, GO!

	fmt.Println("\n==== 7. Trimming ====")
	fmt.Println(strings.Trim("!!hello!!", "!"))    // hello
	fmt.Println(strings.TrimSpace("  hello  "))    // hello
	fmt.Println(strings.TrimPrefix("hello", "he")) // llo
	fmt.Println(strings.TrimSuffix("hello", "lo")) // hel
	fmt.Println(strings.TrimLeft("xxHi", "x"))     // Hi
	fmt.Println(strings.TrimRight("Hi!!", "!"))    // Hi
	fmt.Println(strings.TrimFunc("123abc456", func(r rune) bool {
		return unicode.IsDigit(r)
	})) // abc
	fmt.Println(strings.TrimLeftFunc("123abc", unicode.IsDigit))  // abc
	fmt.Println(strings.TrimRightFunc("abc123", unicode.IsDigit)) // abc
	// GOTCHA kinh điển: TrimLeft/TrimRight nhận một TẬP KÝ TỰ (cutset), không phải tiền tố!
	fmt.Println(strings.TrimLeft("golang", "go"))   // lang   (cắt mọi 'g','o' ở đầu)
	fmt.Println(strings.TrimLeft("google", "go"))   // le     ← bất ngờ!
	fmt.Println(strings.TrimPrefix("google", "go")) // ogle   ← thường đây mới là ý bạn

	fmt.Println("\n==== 8. Repetition ====")
	fmt.Println(strings.Repeat("ab", 3)) // ababab

	fmt.Println("\n==== 9. Builder & Reader ====")
	var b strings.Builder
	b.WriteString("Hello")
	b.WriteRune(',')
	b.WriteString(" Go")
	fmt.Println(b.String()) // Hello, Go

	r := strings.NewReader("Hello Reader")
	buf := make([]byte, 5)
	n, _ := r.Read(buf)
	fmt.Println(string(buf[:n])) // Hello

	// Bổ sung: Grow cấp phát trước dung lượng khi biết trước kích thước → tránh cấp phát lại nhiều lần.
	words := []string{"go", "is", "fun"}
	var sb strings.Builder
	sb.Grow(16)
	for i, w := range words {
		if i > 0 {
			sb.WriteByte(' ')
		}
		sb.WriteString(w)
	}
	fmt.Println(sb.String(), sb.Len()) // go is fun 9
	// Builder là một io.Writer → dùng được với fmt.Fprintf.
	fmt.Fprintf(&sb, "!%d", 2025)
	fmt.Println(sb.String()) // go is fun!2025
	// GOTCHA: nối chuỗi bằng += trong vòng lặp là O(n²) vì string bất biến (immutable) — dùng Builder.
	// GOTCHA: KHÔNG copy một Builder đã dùng (truyền theo giá trị) — sẽ panic; hãy truyền *strings.Builder.

	fmt.Println("\n==== 10. Replacer ====")
	// NewReplacer thay nhiều cặp trong MỘT lượt quét; an toàn để dùng đồng thời từ nhiều goroutine.
	replacer := strings.NewReplacer("<", "&lt;", ">", "&gt;")
	fmt.Println(replacer.Replace("a<b>c")) // a&lt;b&gt;c

	fmt.Println("\n==== 11. Other Utilities ====")
	fmt.Println(strings.Clone("hello")) // hello
	before, after, found := strings.Cut("a=b", "=")
	fmt.Println(before, after, found) // a b true
	// Bổ sung (Go 1.20): CutPrefix / CutSuffix — vừa kiểm tra vừa cắt, gọn hơn HasPrefix + TrimPrefix.
	if rest, ok := strings.CutPrefix("Bearer abc.def", "Bearer "); ok {
		fmt.Println("token:", rest) // token: abc.def
	}
	name, ok := strings.CutSuffix("report.csv", ".csv")
	fmt.Println(name, ok) // report true

	/* ======================= 12. Iterator Go 1.24 ======================= */
	// Các hàm *Seq trả về iter.Seq[string] — duyệt bằng for range mà KHÔNG tạo slice trung gian.
	fmt.Println("\n==== 12. Iterators (Go 1.24) ====")
	for part := range strings.SplitSeq("a-b-c", "-") {
		fmt.Print(part, " ")
	}
	fmt.Println() // Output: a b c
	for f := range strings.FieldsSeq("  x  y   z ") {
		fmt.Print("[", f, "]")
	}
	fmt.Println() // Output: [x][y][z]
	// Lines giữ nguyên ký tự "\n" ở cuối mỗi dòng.
	for line := range strings.Lines("dòng 1\ndòng 2\ndòng 3") {
		fmt.Printf("%q ", line)
	}
	fmt.Println() // Output: "dòng 1\n" "dòng 2\n" "dòng 3"

	/* ======================= 13. String = bytes UTF-8 ======================= */
	fmt.Println("\n==== 13. Bytes vs runes ====")
	vn := "Việt"
	fmt.Println(len(vn), utf8.RuneCountInString(vn)) // 6 4  (len đếm BYTE; 'ệ' chiếm 3 byte)
	fmt.Println(vn[1], string(vn[1]))                // 105 i
	fmt.Println(string([]rune(vn)[2]))               // ệ    (muốn lấy ký tự thứ i → chuyển sang []rune)
	for i, r := range "Gö" {
		fmt.Print(i, ":", string(r), " ") // range trên string duyệt theo RUNE, i là vị trí byte
	}
	fmt.Println() // Output: 0:G 1:ö
	// GOTCHA: cắt vn[:3] có thể cắt đôi một ký tự nhiều byte → chuỗi UTF-8 hỏng.
	fmt.Println(utf8.ValidString(vn[:3])) // false ("Vi" + byte đầu của "ệ")

	/* ======================= 14. Package bytes (API song song) ======================= */
	// Hầu như mọi hàm trong strings đều có bản tương ứng trong bytes cho []byte.
	// Dùng bytes khi dữ liệu vốn là []byte (đọc file, network) để khỏi chuyển đổi qua lại.
	fmt.Println("\n==== 14. bytes package ====")
	data := []byte("  Hello, Bytes!  ")
	fmt.Println(bytes.Contains(data, []byte("Bytes")))            // true
	fmt.Printf("%s\n", bytes.ToUpper(bytes.TrimSpace(data)))      // HELLO, BYTES!
	fmt.Printf("%q\n", bytes.Split([]byte("a,b,c"), []byte(","))) // ["a" "b" "c"]
	fmt.Println(bytes.Equal([]byte("go"), []byte("go")))          // true
	// bytes.Buffer: giống Builder nhưng đọc được nữa (io.Reader + io.Writer).
	var bb bytes.Buffer
	bb.WriteString("buffer ")
	bb.Write([]byte("data"))
	fmt.Println(bb.String(), bb.Len()) // buffer data 11
	// TIP: chỉ cần xây string → strings.Builder (không copy khi gọi String()).
	//      Cần vừa ghi vừa đọc, hoặc làm việc với []byte → bytes.Buffer.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Viết hàm đảo ngược chuỗi tiếng Việt "Xin chào" cho đúng (gợi ý: []rune).
//   2. Dùng strings.FieldsSeq đếm số từ của một đoạn văn mà không tạo slice.
//   3. Thử strings.TrimLeft("aaabca", "a") và strings.TrimPrefix("aaabca", "a") — giải thích khác biệt.
