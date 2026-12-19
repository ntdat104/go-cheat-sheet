// Bài 10.08 — Mã hoá Base64 và Hex
// Nguồn: https://gobyexample.com/base64-encoding (mở rộng thêm)
// Chạy:  go run ./lessons/10_stdlib_utilities/08_base64_encoding
//
// Mục tiêu:
//   - Encode/decode với StdEncoding và URLEncoding; bản Raw* không có padding "=".
//   - Biết khi nào dùng loại nào (JWT, URL, data URI, email/MIME).
//   - Encode dạng stream với base64.NewEncoder; dùng Append* (Go 1.22) tránh cấp phát.
//   - Dùng encoding/hex (EncodeToString, Dump) và so sánh kích thước hex vs base64.
//   - Hiểu: encoding KHÔNG phải mã hoá bảo mật (encryption).
package main

import (
	b64 "encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
)

func main() {
	/* ======================= 1. Ví dụ gốc gobyexample ======================= */
	fmt.Println("==== 1. Std vs URL encoding ====")
	// Import với tên rút gọn b64 thay cho base64 để code ngắn hơn.
	data := "abc123!?$*&()'-=@~"

	// Encoder cần []byte nên phải chuyển string → []byte.
	sEnc := b64.StdEncoding.EncodeToString([]byte(data))
	fmt.Println(sEnc) // Output: YWJjMTIzIT8kKiYoKSctPUB+

	// Decode có thể trả lỗi nếu input không hợp lệ.
	sDec, _ := b64.StdEncoding.DecodeString(sEnc)
	fmt.Println(string(sDec)) // Output: abc123!?$*&()'-=@~
	fmt.Println()

	// URL-safe: thay '+' → '-' và '/' → '_' để nhúng vào URL/tên file không cần escape.
	uEnc := b64.URLEncoding.EncodeToString([]byte(data))
	fmt.Println(uEnc) // Output: YWJjMTIzIT8kKiYoKSctPUB-
	uDec, _ := b64.URLEncoding.DecodeString(uEnc)
	fmt.Println(string(uDec)) // Output: abc123!?$*&()'-=@~

	/* ======================= 2. Padding và các biến thể Raw ======================= */
	fmt.Println("\n==== 2. Padding ====")
	// Base64 mã hoá mỗi 3 byte thành 4 ký tự; thiếu thì thêm "=" cho đủ bội số của 4.
	for _, s := range []string{"a", "ab", "abc", "abcd"} {
		fmt.Printf("%-4s std=%-8s raw=%s\n", s,
			b64.StdEncoding.EncodeToString([]byte(s)),
			b64.RawStdEncoding.EncodeToString([]byte(s)))
	}
	// Output:
	// a    std=YQ==     raw=YQ
	// ab   std=YWI=     raw=YWI
	// abc  std=YWJj     raw=YWJj
	// abcd std=YWJjZA== raw=YWJjZA
	// TIP: JWT dùng RawURLEncoding (URL-safe, KHÔNG padding).
	header := b64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	fmt.Println(header) // Output: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9

	// GOTCHA: decode sai biến thể → lỗi.
	_, err := b64.StdEncoding.DecodeString("YQ") // thiếu padding
	fmt.Println(err)                             // Output: illegal base64 data at input byte 0
	_, err = b64.StdEncoding.DecodeString(uEnc)  // chứa '-' (ký tự của URL encoding)
	fmt.Println(err)                             // Output: illegal base64 data at input byte 23
	// TIP: nhận dữ liệu không rõ nguồn → thử lần lượt các biến thể, hoặc chuẩn hoá trước.

	/* ======================= 3. Kích thước & Append ======================= */
	fmt.Println("\n==== 3. Sizes & Append ====")
	raw := make([]byte, 30)
	fmt.Println(b64.StdEncoding.EncodedLen(len(raw)), hex.EncodedLen(len(raw))) // Output: 40 60
	// Base64 tăng kích thước ~33%, hex tăng 100%.
	fmt.Println(b64.StdEncoding.DecodedLen(40)) // Output: 30  (giới hạn trên, có thể ít hơn do padding)

	// Encode vào buffer có sẵn (tránh cấp phát string).
	dst := make([]byte, b64.StdEncoding.EncodedLen(3))
	b64.StdEncoding.Encode(dst, []byte("Go!"))
	fmt.Println(string(dst)) // Output: R28h
	// Go 1.22: AppendEncode / AppendDecode nối vào slice có sẵn.
	out := b64.StdEncoding.AppendEncode([]byte("data:text/plain;base64,"), []byte("xin chào"))
	fmt.Println(string(out)) // Output: data:text/plain;base64,eGluIGNow6Bv

	/* ======================= 4. Streaming ======================= */
	fmt.Println("\n==== 4. Streaming encoder/decoder ====")
	// NewEncoder bọc một io.Writer: ghi bytes vào → base64 ra writer. PHẢI Close để flush phần dư.
	var sb strings.Builder
	enc := b64.NewEncoder(b64.StdEncoding, &sb)
	enc.Write([]byte("hello "))
	enc.Write([]byte("world"))
	enc.Close()              // GOTCHA: quên Close → thiếu vài ký tự cuối và padding
	fmt.Println(sb.String()) // Output: aGVsbG8gd29ybGQ=

	dec := b64.NewDecoder(b64.StdEncoding, strings.NewReader(sb.String()))
	plain := make([]byte, 64)
	n, _ := dec.Read(plain)
	fmt.Println(string(plain[:n])) // Output: hello world

	/* ======================= 5. Hex ======================= */
	fmt.Println("\n==== 5. encoding/hex ====")
	hx := hex.EncodeToString([]byte("Go✓"))
	fmt.Println(hx) // Output: 476fe29c93
	back, err := hex.DecodeString(hx)
	fmt.Println(string(back), err)   // Output: Go✓ <nil>
	_, err = hex.DecodeString("abc") // độ dài lẻ
	fmt.Println(err)                 // Output: encoding/hex: odd length hex string
	_, err = hex.DecodeString("zz")
	fmt.Println(err) // Output: encoding/hex: invalid byte: U+007A 'z'
	// Hex chấp nhận cả chữ hoa khi decode.
	up, _ := hex.DecodeString("FF0A")
	fmt.Println(up) // Output: [255 10]
	// fmt cũng in hex được: %x, % X.
	fmt.Printf("%x | % X\n", "Go", []byte{1, 2, 255}) // Output: 476f | 01 02 FF

	// hex.Dump: định dạng giống `hexdump -C` — rất tiện để debug giao thức nhị phân.
	fmt.Print(hex.Dump([]byte("Hello, Gopher! 0123")))
	// Output:
	// 00000000  48 65 6c 6c 6f 2c 20 47  6f 70 68 65 72 21 20 30  |Hello, Gopher! 0|
	// 00000010  31 32 33                                          |123|
	dumper := hex.Dumper(os.Stdout) // phiên bản stream
	dumper.Write([]byte{0xde, 0xad, 0xbe, 0xef})
	dumper.Close()
	// Output:
	// 00000000  de ad be ef                                       |....|

	// GOTCHA: Base64/hex chỉ là ĐỔI CÁCH BIỂU DIỄN, ai cũng decode được — không phải mã hoá bảo mật.
	// Muốn giữ bí mật → crypto/aes + cipher.NewGCM (encryption) hoặc dùng thư viện đã kiểm chứng.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Decode phần payload của JWT "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiI0MiJ9.x" (gợi ý: strings.Split + RawURLEncoding).
//   2. Viết hàm Base64 → Hex và ngược lại cho chuỗi "SGVsbG8=".
//   3. Đo kích thước khi encode 1 MB dữ liệu bằng base64 và hex.
