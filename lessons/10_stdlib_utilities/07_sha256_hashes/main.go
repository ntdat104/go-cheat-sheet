// Bài 10.07 — Hàm băm SHA-256, HMAC và so sánh constant-time
// Nguồn: https://gobyexample.com/sha256-hashes (mở rộng thêm)
// Chạy:  go run ./lessons/10_stdlib_utilities/07_sha256_hashes
//
// Mục tiêu:
//   - Tính SHA-256 bằng hash.Hash (New/Write/Sum) và bằng hàm tiện lợi sha256.Sum256.
//   - Băm dữ liệu dạng stream (file lớn) với io.Copy; biết các hàm băm khác (sha512, md5...).
//   - Dùng HMAC-SHA256 để ký/xác thực message (webhook, API signature).
//   - So sánh bí mật bằng hmac.Equal / subtle.ConstantTimeCompare để chống timing attack.
//   - Biết: KHÔNG dùng SHA-256 trần để lưu mật khẩu.
package main

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"io"
	"strings"
)

// sign tính chữ ký HMAC-SHA256 của message bằng key, trả về dạng hex.
func sign(key, message []byte) string {
	mac := hmac.New(sha256.New, key)
	mac.Write(message)
	return hex.EncodeToString(mac.Sum(nil))
}

// verify kiểm tra chữ ký hex nhận được. Dùng hmac.Equal để so sánh trong thời gian hằng số.
func verify(key, message []byte, sigHex string) bool {
	got, err := hex.DecodeString(sigHex)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, key)
	mac.Write(message)
	return hmac.Equal(got, mac.Sum(nil))
}

func main() {
	/* ======================= 1. Ví dụ gốc gobyexample ======================= */
	fmt.Println("==== 1. sha256.New ====")
	s := "sha256 this string"

	// Tạo hash mới; Write nhận []byte nên phải chuyển string → []byte.
	h := sha256.New()
	h.Write([]byte(s))

	// Sum(b) nối kết quả băm vào b và trả về; thường truyền nil.
	bs := h.Sum(nil)

	fmt.Println(s)         // Output: sha256 this string
	fmt.Printf("%x\n", bs) // Output: 1af1dfa857bf1d8814fe1af8983c18080019922e557f15a8a0d3db739d77aacb
	// SHA-256 luôn ra 32 byte = 64 ký tự hex, bất kể input dài bao nhiêu.
	fmt.Println(len(bs), h.Size(), h.BlockSize()) // Output: 32 32 64

	/* ======================= 2. Sum256 và tính chất của hash ======================= */
	fmt.Println("\n==== 2. Sum256 & properties ====")
	// Hàm tiện lợi trả về MẢNG [32]byte (không phải slice) → dùng làm key của map được.
	sum := sha256.Sum256([]byte(s))
	fmt.Println(hex.EncodeToString(sum[:]) == hex.EncodeToString(bs)) // Output: true

	// Đổi 1 ký tự → hash khác hoàn toàn (hiệu ứng thác lũ - avalanche effect).
	fmt.Printf("%x\n", sha256.Sum256([]byte("hello"))) // Output: 2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824
	fmt.Printf("%x\n", sha256.Sum256([]byte("hellp"))) // Output: fdd7585e08c4e2afd71dcabdb4636c89d557a3f42db9e2040c8bbd1708aa4ce7
	// Chuỗi rỗng cũng có hash.
	fmt.Printf("%x\n", sha256.Sum256(nil)) // Output: e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855

	// Write nhiều lần = Write một lần nội dung nối lại.
	h2 := sha256.New()
	h2.Write([]byte("sha256 "))
	h2.Write([]byte("this string"))
	fmt.Println(hex.EncodeToString(h2.Sum(nil)) == hex.EncodeToString(bs)) // Output: true
	// GOTCHA: băm "ab"+"c" và "a"+"bc" cho cùng kết quả → khi băm nhiều trường, hãy thêm
	// dấu phân cách hoặc độ dài (ví dụ "len:field|len:field") để tránh va chạm do ghép chuỗi.

	/* ======================= 3. Băm dạng stream ======================= */
	fmt.Println("\n==== 3. Streaming ====")
	// hash.Hash là io.Writer → io.Copy từ file/HTTP body mà không cần nạp hết vào RAM.
	big := strings.NewReader(strings.Repeat("Go! ", 1_000_000)) // 4 MB giả lập file lớn
	hs := sha256.New()
	n, _ := io.Copy(hs, big)
	fmt.Printf("%d bytes → %x\n", n, hs.Sum(nil)[:8]) // Output: 4000000 bytes → 6ca7467362834a27
	// TIP: checksum file tải về: so sánh với giá trị SHA-256 nhà phát hành công bố.

	// Các hàm băm khác cùng interface hash.Hash.
	s512 := sha512.Sum512([]byte("go"))               // mảng không "addressable" khi là giá trị trả về → gán biến rồi mới cắt [:]
	fmt.Printf("sha512: %x...\n", s512[:8])           // Output: sha512: 2f273778835c6467...
	fmt.Printf("md5:    %x\n", md5.Sum([]byte("go"))) // Output: md5:    34d1f91fb2e514b8576fab1a75a89a6b
	// GOTCHA: MD5 và SHA-1 đã bị phá (tìm được va chạm) → chỉ dùng cho checksum không bảo mật.

	/* ======================= 4. HMAC: xác thực message ======================= */
	fmt.Println("\n==== 4. HMAC-SHA256 ====")
	// Hash trần chỉ đảm bảo TOÀN VẸN (integrity) — ai cũng tính được hash.
	// HMAC trộn thêm KHOÁ BÍ MẬT → chỉ người có khoá mới tạo được chữ ký hợp lệ (authenticity).
	// Ứng dụng: chữ ký webhook (GitHub, Stripe), ký URL tạm, JWT HS256.
	key := []byte("super-secret-key")
	body := []byte(`{"event":"paid","amount":150000}`)
	sig := sign(key, body)
	fmt.Println(sig) // Output: 26177f5d47a4b759da925721182387f87cf7ed6dd408ca0eed4c0ec75641e6ea

	fmt.Println(verify(key, body, sig))                                  // Output: true
	fmt.Println(verify(key, []byte(`{"event":"paid","amount":1}`), sig)) // Output: false (body bị sửa)
	fmt.Println(verify([]byte("wrong-key"), body, sig))                  // Output: false (sai khoá)
	// GOTCHA: đừng tự chế sha256(key + message) — dễ bị length-extension attack. Dùng hmac.

	/* ======================= 5. So sánh constant-time ======================= */
	fmt.Println("\n==== 5. Constant-time comparison ====")
	// So sánh bằng == hoặc bytes.Equal dừng ngay ở byte khác đầu tiên → thời gian phản hồi
	// tiết lộ "đúng được bao nhiêu byte" → kẻ tấn công dò từng byte (timing attack).
	// Các hàm dưới đây luôn so sánh HẾT độ dài, thời gian không phụ thuộc nội dung.
	token := []byte("3f9a1c")
	fmt.Println(subtle.ConstantTimeCompare(token, []byte("3f9a1c"))) // Output: 1
	fmt.Println(subtle.ConstantTimeCompare(token, []byte("3f9a1d"))) // Output: 0
	fmt.Println(subtle.ConstantTimeCompare(token, []byte("3f")))     // Output: 0  (khác độ dài → trả 0 ngay; độ dài không phải bí mật)
	fmt.Println(hmac.Equal(token, []byte("3f9a1c")))                 // Output: true
	// TIP: muốn che cả độ dài, so sánh hash của hai giá trị: ConstantTimeCompare(sha256(a), sha256(b)).

	/* ======================= 6. Mật khẩu ======================= */
	// GOTCHA: KHÔNG lưu mật khẩu bằng sha256(password) — GPU thử hàng tỷ hash/giây.
	// Dùng thuật toán chậm có salt: bcrypt, scrypt, argon2 (golang.org/x/crypto) hoặc
	// crypto/pbkdf2 (stdlib từ Go 1.24).
	fmt.Println("\n==== 6. Passwords: dùng bcrypt/argon2/pbkdf2, không dùng sha256 trần ====")
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Viết hàm tính SHA-256 của một file trong os.MkdirTemp (gợi ý: os.Open + io.Copy).
//   2. Thêm timestamp vào message được ký và từ chối chữ ký cũ hơn 5 phút (chống replay).
//   3. Đổi sha256.New thành sha512.New trong sign/verify — chữ ký dài bao nhiêu ký tự hex?
