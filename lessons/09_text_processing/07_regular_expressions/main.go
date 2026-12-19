// Bài 09.07 — Biểu thức chính quy (regexp)
// Nguồn: https://gobyexample.com/regular-expressions (mở rộng thêm)
// Chạy:  go run ./lessons/09_text_processing/07_regular_expressions
//
// Mục tiêu:
//   - Dùng MatchString, Compile/MustCompile và họ hàm Find*/FindAll*/Submatch/Index.
//   - Khai báo regexp ở package level bằng MustCompile (biên dịch một lần, dùng mãi).
//   - Thay thế với ReplaceAllString ($1, ${name}), ReplaceAllFunc; tách chuỗi với Split.
//   - Hiểu engine RE2: thời gian tuyến tính, KHÔNG có backtracking/lookahead/backreference.
package main

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
)

// Package-level regexp: MustCompile panic nếu pattern sai → lỗi lộ ngay khi khởi động chương trình.
// *regexp.Regexp an toàn khi dùng đồng thời từ nhiều goroutine.
// TIP: dùng raw string `...` cho pattern để khỏi phải escape `\` hai lần.
var (
	emailRe = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	dateRe  = regexp.MustCompile(`(?P<year>\d{4})-(?P<month>\d{2})-(?P<day>\d{2})`)
	spaceRe = regexp.MustCompile(`\s+`)
)

func main() {
	/* ======================= 1. Ví dụ gốc gobyexample ======================= */
	fmt.Println("==== 1. gobyexample ====")
	// Kiểm tra pattern có khớp chuỗi không (biên dịch pattern mỗi lần gọi → chỉ dùng cho việc lẻ tẻ).
	match, _ := regexp.MatchString("p([a-z]+)ch", "peach")
	fmt.Println(match) // Output: true

	// Compile trả về *Regexp đã tối ưu, kèm error nếu pattern sai.
	r, _ := regexp.Compile("p([a-z]+)ch")
	fmt.Println(r.MatchString("peach"))                   // Output: true
	fmt.Println(r.FindString("peach punch"))              // Output: peach
	fmt.Println("idx:", r.FindStringIndex("peach punch")) // Output: idx: [0 5]

	// Submatch: trả về cả match toàn bộ lẫn từng nhóm (group) trong ngoặc.
	fmt.Println(r.FindStringSubmatch("peach punch"))      // Output: [peach ea]
	fmt.Println(r.FindStringSubmatchIndex("peach punch")) // Output: [0 5 1 3]

	// Biến thể All: áp dụng cho mọi match; tham số n = số match tối đa (-1 = tất cả).
	fmt.Println(r.FindAllString("peach punch pinch", -1)) // Output: [peach punch pinch]
	fmt.Println("all:", r.FindAllStringSubmatchIndex("peach punch pinch", -1))
	// Output: all: [[0 5 1 3] [6 11 7 9] [12 17 13 15]]
	fmt.Println(r.FindAllString("peach punch pinch", 2)) // Output: [peach punch]

	// Bỏ chữ "String" khỏi tên hàm → làm việc với []byte.
	fmt.Println(r.Match([]byte("peach"))) // Output: true

	r = regexp.MustCompile("p([a-z]+)ch")
	fmt.Println("regexp:", r) // Output: regexp: p([a-z]+)ch

	fmt.Println(r.ReplaceAllString("a peach", "<fruit>")) // Output: a <fruit>
	in := []byte("a peach")
	out := r.ReplaceAllFunc(in, bytes.ToUpper)
	fmt.Println(string(out)) // Output: a PEACH

	/* ======================= 2. Anchor và validate ======================= */
	fmt.Println("\n==== 2. Anchors & validation ====")
	// GOTCHA: MatchString tìm match Ở BẤT KỲ ĐÂU trong chuỗi. Muốn validate toàn bộ chuỗi
	// phải có ^...$ (hoặc \A...\z).
	digits := regexp.MustCompile(`\d+`)
	fmt.Println(digits.MatchString("abc123xyz")) // Output: true  ← có lẽ không phải ý bạn
	onlyDigits := regexp.MustCompile(`^\d+$`)
	fmt.Println(onlyDigits.MatchString("abc123xyz"), onlyDigits.MatchString("123")) // Output: false true

	for _, e := range []string{"dev@go.dev", "bad@", "a.b+tag@mail.co"} {
		fmt.Printf("%-16s %v\n", e, emailRe.MatchString(e))
	}
	// Output:
	// dev@go.dev       true
	// bad@             false
	// a.b+tag@mail.co  true
	// TIP: regex email chỉ để lọc thô; muốn chuẩn RFC hơn dùng net/mail.ParseAddress.

	/* ======================= 3. Named groups ======================= */
	fmt.Println("\n==== 3. Named groups ====")
	m := dateRe.FindStringSubmatch("deadline: 2026-12-19")
	fmt.Println(m)                                                                // Output: [2026-12-19 2026 12 19]
	fmt.Println(dateRe.SubexpNames())                                             // Output: [ year month day]
	fmt.Println("month =", m[dateRe.SubexpIndex("month")])                        // Output: month = 12
	fmt.Println(dateRe.ReplaceAllString("2026-12-19", "$3/$2/$1"))                // Output: 19/12/2026
	fmt.Println(dateRe.ReplaceAllString("2026-12-19", "${day}.${month}.${year}")) // Output: 19.12.2026
	// GOTCHA: "$1x" bị hiểu là nhóm tên "1x" (không tồn tại → rỗng). Viết "${1}x".
	fmt.Printf("%q\n", dateRe.ReplaceAllString("2026-12-19", "$1x")) // Output: ""
	fmt.Println(dateRe.ReplaceAllString("2026-12-19", "${1}x"))      // Output: 2026x
	// ReplaceAllLiteralString: KHÔNG diễn giải $ trong chuỗi thay thế.
	fmt.Println(dateRe.ReplaceAllLiteralString("2026-12-19", "$1")) // Output: $1

	/* ======================= 4. FindAll với submatch & Split ======================= */
	fmt.Println("\n==== 4. FindAllStringSubmatch, Split ====")
	kv := regexp.MustCompile(`(\w+)=(\w+)`)
	for _, g := range kv.FindAllStringSubmatch("a=1, b=2,c=3", -1) {
		fmt.Printf("%s→%s ", g[1], g[2])
	}
	fmt.Println() // Output: a→1 b→2 c→3

	fmt.Printf("%q\n", spaceRe.Split("go   is\t\tfun\n", -1)) // Output: ["go" "is" "fun" ""]
	fmt.Printf("%q\n", spaceRe.ReplaceAllString("  quá   nhiều   khoảng  trắng ", " "))
	// Output: " quá nhiều khoảng trắng "
	// TIP: việc đơn giản như vậy, strings.Fields + strings.Join nhanh hơn regex nhiều.

	// ReplaceAllStringFunc: tính chuỗi thay thế bằng hàm.
	price := regexp.MustCompile(`\d+k`)
	fmt.Println(price.ReplaceAllStringFunc("phở 45k, trà 5k", func(s string) string {
		return strings.TrimSuffix(s, "k") + ".000đ"
	})) // Output: phở 45.000đ, trà 5.000đ

	/* ======================= 5. Flag, Unicode, QuoteMeta ======================= */
	fmt.Println("\n==== 5. Flags, Unicode, QuoteMeta ====")
	ci := regexp.MustCompile(`(?i)golang`)                    // (?i) = không phân biệt hoa thường
	fmt.Println(ci.FindAllString("GoLang golang GOLANG", -1)) // Output: [GoLang golang GOLANG]
	// (?s): '.' khớp cả '\n'; (?m): ^ $ khớp đầu/cuối từng dòng.
	multi := regexp.MustCompile(`(?m)^#\s*(.+)$`)
	fmt.Println(multi.FindAllStringSubmatch("# Title\ntext\n# Next", -1)) // Output: [[# Title Title] [# Next Next]]

	// \p{L} = mọi chữ cái Unicode (kể cả tiếng Việt). \w chỉ là [0-9A-Za-z_] (ASCII)!
	fmt.Println(regexp.MustCompile(`\w+`).FindAllString("Việt Nam", -1))    // Output: [Vi t Nam]
	fmt.Println(regexp.MustCompile(`\p{L}+`).FindAllString("Việt Nam", -1)) // Output: [Việt Nam]

	// QuoteMeta escape mọi ký tự đặc biệt — bắt buộc khi đưa input người dùng vào pattern.
	user := "1+1=2?"
	safe := regexp.MustCompile(regexp.QuoteMeta(user))
	fmt.Println(regexp.QuoteMeta(user), safe.MatchString("is 1+1=2?")) // Output: 1\+1=2\? true

	// Greedy vs lazy: `.*` tham lam (lấy dài nhất), `.*?` lười (lấy ngắn nhất).
	html := "<b>a</b><b>b</b>"
	fmt.Println(regexp.MustCompile(`<b>.*</b>`).FindString(html))  // Output: <b>a</b><b>b</b>
	fmt.Println(regexp.MustCompile(`<b>.*?</b>`).FindString(html)) // Output: <b>a</b>

	/* ======================= 6. RE2: không backtracking ======================= */
	fmt.Println("\n==== 6. RE2 ====")
	// Go dùng cú pháp RE2: đảm bảo thời gian chạy TUYẾN TÍNH theo độ dài input.
	// → Không bị tấn công ReDoS (catastrophic backtracking) như PCRE/Java/JS.
	// Đổi lại, KHÔNG hỗ trợ: backreference \1, lookahead (?=...), lookbehind (?<=...).
	for _, pat := range []string{`(a)\1`, `foo(?=bar)`, `(?<=x)y`} {
		_, err := regexp.Compile(pat)
		fmt.Println(err)
	}
	// Output:
	// error parsing regexp: invalid escape sequence: `\1`
	// error parsing regexp: invalid or unsupported Perl syntax: `(?=`
	// error parsing regexp: invalid named capture: `(?<=x)y`   (Go hiểu (?<name>...) là named group)

	// Pattern "ác mộng" với engine backtracking vẫn chạy tức thì trong Go:
	evil := regexp.MustCompile(`^(a+)+$`)
	fmt.Println(evil.MatchString(strings.Repeat("a", 5000) + "!")) // Output: false (ngay lập tức)

	// Ngữ nghĩa leftmost-first (giống Perl) mặc định; CompilePOSIX dùng leftmost-longest.
	fmt.Println(regexp.MustCompile(`a|ab`).FindString("ab"))      // Output: a
	fmt.Println(regexp.MustCompilePOSIX(`a|ab`).FindString("ab")) // Output: ab

	// GOTCHA: đừng gọi regexp.MustCompile/MatchString bên trong vòng lặp nóng (hot loop) —
	// mỗi lần gọi là một lần biên dịch. Biên dịch một lần ở package level.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Viết regex bắt số điện thoại VN dạng 0xxxxxxxxx hoặc +84xxxxxxxxx (9 chữ số sau đầu số).
//   2. Dùng ReplaceAllStringFunc để viết hoa chữ cái đầu mỗi từ (kể cả tiếng Việt có dấu).
//   3. Trích tất cả hashtag (#golang, #việt_nam) từ một đoạn văn bằng \p{L}.
