// Bài 02.05 — Strings and Runes
// Nguồn: https://gobyexample.com/strings-and-runes (mở rộng thêm)
// Chạy:  go run ./lessons/02_collections/05_strings_and_runes
//
// Mục tiêu:
//   - Hiểu string trong Go là chuỗi BYTE chỉ đọc (read-only), thường chứa UTF-8.
//   - Phân biệt byte (uint8) và rune (int32 — một Unicode code point).
//   - Biết len(s) là số byte; utf8.RuneCountInString(s) là số rune.
//   - Duyệt, cắt, đảo ngược chuỗi tiếng Việt đúng cách.
package main

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

func main() {
	/* ======================= 1. Ví dụ gốc gobyexample ======================= */
	fmt.Println("==== 1. Ví dụ gốc gobyexample ====")
	// s là "xin chào" bằng tiếng Thái. String literal trong Go là UTF-8.
	const s = "สวัสดี"

	// string tương đương []byte nên len cho ra số byte thô.
	fmt.Println("Len:", len(s)) // Output: Len: 18

	// Index vào string cho ra byte tại vị trí đó.
	for i := 0; i < len(s); i++ {
		fmt.Printf("%x ", s[i])
	}
	fmt.Println()
	// Output: e0 b8 aa e0 b8 a7 e0 b8 b1 e0 b8 aa e0 b8 94 e0 b8 b5

	// Đếm số rune: phải giải mã UTF-8 tuần tự nên tốn O(n).
	fmt.Println("Rune count:", utf8.RuneCountInString(s)) // Output: Rune count: 6

	// range trên string giải mã từng rune kèm offset byte.
	for idx, runeValue := range s {
		fmt.Printf("%#U starts at %d\n", runeValue, idx)
	}
	// Output:
	// U+0E2A 'ส' starts at 0
	// U+0E27 'ว' starts at 3
	// U+0E31 'ั' starts at 6
	// U+0E2A 'ส' starts at 9
	// U+0E14 'ด' starts at 12
	// U+0E35 'ี' starts at 15

	// Cách tương đương với utf8.DecodeRuneInString.
	fmt.Println("\nUsing DecodeRuneInString")
	for i, w := 0, 0; i < len(s); i += w {
		runeValue, width := utf8.DecodeRuneInString(s[i:])
		fmt.Printf("%#U starts at %d\n", runeValue, i)
		w = width
		examineRune(runeValue)
	}
	// Output: (như trên, xen kẽ "found so sua" sau mỗi 'ส')

	/* ======================= 2. byte vs rune ======================= */
	fmt.Println("==== 2. byte vs rune ====")
	var b byte = 'A' // byte = uint8
	var r rune = 'ệ' // rune = int32, dấu nháy đơn là rune literal
	fmt.Printf("%T %v %c | %T %v %c %U\n", b, b, b, r, r, r, r)
	// Output: uint8 65 A | int32 7879 ệ U+1EC7
	fmt.Println(utf8.RuneLen('A'), utf8.RuneLen('ệ'), utf8.RuneLen('😀')) // Output: 1 3 4

	/* ======================= 3. len vs RuneCountInString ======================= */
	fmt.Println("==== 3. len vs RuneCountInString ====")
	vn := "Việt Nam"
	fmt.Println(len(vn), utf8.RuneCountInString(vn), len([]rune(vn))) // Output: 10 8 8
	// GOTCHA: s[i] là BYTE, không phải ký tự thứ i.
	fmt.Println(vn[1], string(vn[1])) // Output: 105 i
	fmt.Println(vn[2])                // Output: 225  (byte đầu của 'ệ', in ra ký tự sẽ sai)
	// GOTCHA: cắt chuỗi theo byte có thể cắt đôi một rune => chuỗi UTF-8 hỏng.
	broken := vn[:3]
	fmt.Println(utf8.ValidString(broken), utf8.ValidString(vn)) // Output: false true

	// TIP: Cắt theo số ký tự: chuyển sang []rune (tốn bộ nhớ: 4 byte/rune).
	fmt.Println(string([]rune(vn)[:4])) // Output: Việt

	/* ======================= 4. String là bất biến, xây dựng chuỗi ======================= */
	fmt.Println("==== 4. String là bất biến, xây dựng chuỗi ====")
	// Muốn sửa, chuyển sang []byte hoặc []rune (copy), sửa, rồi chuyển lại.
	bs := []byte("hello")
	bs[0] = 'H'
	fmt.Println(string(bs)) // Output: Hello

	// GOTCHA: nối chuỗi bằng + trong vòng lặp tạo nhiều chuỗi tạm O(n^2).
	// TIP: dùng strings.Builder.
	var sb strings.Builder
	for i := range 3 {
		fmt.Fprintf(&sb, "[%d]", i)
	}
	sb.WriteRune('✓')
	fmt.Println(sb.String()) // Output: [0][1][2]✓

	/* ======================= 5. Các thao tác theo rune ======================= */
	fmt.Println("==== 5. Các thao tác theo rune ====")
	fmt.Println(reverse("Xin chào")) // Output: oàhc niX
	// Package unicode phân loại rune.
	text := "Go 1.26 rất Nhanh!"
	var letters, digits, upper int
	for _, ch := range text {
		switch {
		case unicode.IsDigit(ch):
			digits++
		case unicode.IsLetter(ch):
			letters++
			if unicode.IsUpper(ch) {
				upper++
			}
		}
	}
	fmt.Println(letters, digits, upper)       // Output: 10 3 2
	fmt.Println(string(unicode.ToUpper('ệ'))) // Output: Ệ

	/* ======================= 6. Chuỗi UTF-8 không hợp lệ ======================= */
	fmt.Println("==== 6. Chuỗi UTF-8 không hợp lệ ====")
	// String có thể chứa byte bất kỳ. range gặp byte lỗi sẽ trả về utf8.RuneError (U+FFFD).
	bad := "a\xffb"
	for i, ch := range bad {
		fmt.Printf("%d:%U ", i, ch)
	}
	fmt.Println()                              // Output: 0:U+0061 1:U+FFFD 2:U+0062
	fmt.Println(strings.ToValidUTF8(bad, "?")) // Output: a?b

	// GOTCHA: một "ký tự" người dùng nhìn thấy có thể gồm nhiều rune (dạng tổ hợp NFD):
	// "e" + dấu mũ kết hợp + dấu nặng kết hợp. Chuẩn hóa cần golang.org/x/text/unicode/norm.
	composed := "ệ"     // ệ (1 rune)
	decomposed := "ệ" // e + dấu nặng + dấu mũ (3 rune)
	fmt.Println(composed, decomposed, composed == decomposed,
		utf8.RuneCountInString(decomposed)) // Output: ệ ệ false 3
}

func examineRune(r rune) {
	// So sánh rune với rune literal (dấu nháy đơn) trực tiếp.
	if r == 't' {
		fmt.Println("found tee")
	} else if r == 'ส' {
		fmt.Println("found so sua")
	}
}

// reverse đảo chuỗi theo rune (đảo theo byte sẽ phá hỏng ký tự nhiều byte).
func reverse(s string) string {
	rs := []rune(s)
	for i, j := 0, len(rs)-1; i < j; i, j = i+1, j-1 {
		rs[i], rs[j] = rs[j], rs[i]
	}
	return string(rs)
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Viết hàm đảo chuỗi theo BYTE và thử với "Việt" để thấy kết quả hỏng.
//   2. Đếm nguyên âm (a, e, i, o, u) không phân biệt hoa thường trong một câu tiếng Anh.
//   3. In từng byte của "😀" dưới dạng %08b để thấy cấu trúc UTF-8 4 byte.
