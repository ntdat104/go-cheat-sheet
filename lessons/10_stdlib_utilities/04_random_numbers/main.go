// Bài 10.04 — Số ngẫu nhiên (math/rand/v2 và crypto/rand)
// Nguồn: https://gobyexample.com/random-numbers (mở rộng thêm)
// Chạy:  go run ./lessons/10_stdlib_utilities/04_random_numbers
//
// Mục tiêu:
//   - Dùng math/rand/v2: IntN, Float64, N (generic), Perm, Shuffle.
//   - Tạo nguồn có seed (PCG, ChaCha8) để kết quả LẶP LẠI được (test, mô phỏng, game).
//   - Phân biệt pseudo-random (math/rand) với cryptographically secure (crypto/rand) và
//     biết khi nào BẮT BUỘC dùng crypto/rand (token, mật khẩu, khoá...).
package main

import (
	crand "crypto/rand"
	"encoding/hex"
	"fmt"
	"math/big"
	"math/rand/v2"
	"time"
)

func main() {
	/* ======================= 1. Ví dụ gốc gobyexample ======================= */
	fmt.Println("==== 1. math/rand/v2 basics ====")
	// rand.IntN(n) trả về số nguyên ngẫu nhiên trong [0, n).
	fmt.Print(rand.IntN(100), ",")
	fmt.Print(rand.IntN(100))
	fmt.Println() // Output (ví dụ): 68,56

	// rand.Float64 trả về số thực trong [0.0, 1.0).
	fmt.Println(rand.Float64()) // Output (ví dụ): 0.8090228139659177

	// Đổi khoảng: [5.0, 10.0).
	fmt.Print((rand.Float64()*5)+5, ",")
	fmt.Print((rand.Float64() * 5) + 5)
	fmt.Println() // Output (ví dụ): 5.840125017402497,6.937056298890035

	// Muốn seed cố định → tạo Source riêng. NewPCG cần seed gồm 2 số uint64.
	s2 := rand.NewPCG(42, 1024)
	r2 := rand.New(s2)
	fmt.Print(r2.IntN(100), ",")
	fmt.Print(r2.IntN(100))
	fmt.Println() // Output: 94,49

	// Cùng seed → cùng dãy số.
	s3 := rand.NewPCG(42, 1024)
	r3 := rand.New(s3)
	fmt.Print(r3.IntN(100), ",")
	fmt.Print(r3.IntN(100))
	fmt.Println() // Output: 94,49

	// GOTCHA: các hàm top-level của math/rand/v2 (rand.IntN...) được seed ngẫu nhiên tự động
	// và KHÔNG thể seed lại. (math/rand v1 cũ có rand.Seed — đã deprecated.)
	// TIP: top-level functions an toàn khi gọi từ nhiều goroutine; còn *rand.Rand thì KHÔNG —
	// mỗi goroutine nên có *rand.Rand riêng (hoặc bảo vệ bằng mutex).

	/* ======================= 2. Khoảng [min, max] và N generic ======================= */
	fmt.Println("\n==== 2. Ranges & rand.N ====")
	r := rand.New(rand.NewPCG(1, 2)) // seed cố định để output ổn định
	// Số nguyên trong [min, max] (bao gồm cả max): min + IntN(max-min+1).
	between := func(min, max int) int { return min + r.IntN(max-min+1) }
	dice := make([]int, 10)
	for i := range dice {
		dice[i] = between(1, 6)
	}
	fmt.Println(dice) // Output: [5 4 5 5 2 1 3 3 1 2]

	// rand.N là hàm generic: dùng với mọi kiểu số nguyên, kể cả time.Duration.
	jitter := rand.N(500 * time.Millisecond)
	fmt.Println(jitter < 500*time.Millisecond) // Output: true
	// TIP: jitter ngẫu nhiên giúp tránh "thundering herd" khi nhiều client retry cùng lúc.

	// GOTCHA: IntN(0) hoặc IntN(âm) sẽ panic.

	/* ======================= 3. Perm, Shuffle, chọn ngẫu nhiên ======================= */
	fmt.Println("\n==== 3. Perm, Shuffle, pick ====")
	fmt.Println(r.Perm(5)) // Output: [0 1 4 2 3]   (hoán vị ngẫu nhiên của 0..4)

	cards := []string{"A", "K", "Q", "J", "10"}
	r.Shuffle(len(cards), func(i, j int) { cards[i], cards[j] = cards[j], cards[i] })
	fmt.Println(cards) // Output: [10 A Q J K]

	// Chọn một phần tử ngẫu nhiên.
	fmt.Println(cards[r.IntN(len(cards))]) // Output: 10

	// Chọn có trọng số (weighted): rơi đồ hiếm trong game, A/B test 90/10...
	items := []string{"thường", "hiếm", "huyền thoại"}
	weights := []int{80, 18, 2}
	pick := func() string {
		total := 0
		for _, w := range weights {
			total += w
		}
		x := r.IntN(total)
		for i, w := range weights {
			if x < w {
				return items[i]
			}
			x -= w
		}
		return items[len(items)-1]
	}
	count := map[string]int{}
	for range 10_000 {
		count[pick()]++
	}
	fmt.Println(count) // Output: map[hiếm:1841 huyền thoại:194 thường:7965]  (≈ 18% / 2% / 80%)

	// ChaCha8: nguồn có seed 32 byte, chất lượng cao hơn PCG.
	var seed [32]byte
	copy(seed[:], "go-cheat-sheet-seed-0123456789ab")
	cc := rand.New(rand.NewChaCha8(seed))
	fmt.Println(cc.IntN(1000), cc.IntN(1000)) // Output: 637 966

	/* ======================= 4. crypto/rand: khi cần bảo mật ======================= */
	fmt.Println("\n==== 4. crypto/rand ====")
	// math/rand là PSEUDO-random: đoán được nếu biết trạng thái/seed.
	// Mọi thứ liên quan bảo mật (session token, reset-password link, API key, salt, nonce, OTP)
	// PHẢI dùng crypto/rand (lấy entropy từ hệ điều hành).
	b := make([]byte, 16)
	if _, err := crand.Read(b); err != nil { // Go 1.24+: Read không bao giờ trả lỗi (crash nếu OS hỏng)
		panic(err)
	}
	fmt.Println(hex.EncodeToString(b)) // Output (ví dụ): 9f1c2a7b0e4d8f6a3b5c1d2e7f8a9b0c

	// Go 1.24: crypto/rand.Text — chuỗi ngẫu nhiên base32 (26 ký tự, ~128 bit), tiện làm token.
	fmt.Println(crand.Text()) // Output (ví dụ): XQ7M2KJH4N5PVRB6TC3WDZLEFA

	// Số nguyên ngẫu nhiên an toàn trong [0, max).
	n, _ := crand.Int(crand.Reader, big.NewInt(1_000_000))
	fmt.Printf("OTP: %06d\n", n.Int64()) // Output (ví dụ): OTP: 042917

	// Có thể dùng crypto/rand làm nguồn cho API tiện lợi của math/rand/v2? Không trực tiếp —
	// nhưng ChaCha8 seed bằng crypto/rand cho chất lượng tốt (vẫn KHÔNG dùng cho bí mật dài hạn).
	var secureSeed [32]byte
	crand.Read(secureSeed[:])
	sr := rand.New(rand.NewChaCha8(secureSeed))
	fmt.Println(sr.IntN(10) < 10) // Output: true

	// GOTCHA: đừng tạo token bằng math/rand rồi hash nó — hash không thêm entropy.
	// TIP: so sánh token bí mật bằng subtle.ConstantTimeCompare (xem bài 07).
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Viết hàm RandomPassword(n int) dùng crypto/rand chọn ký tự từ bảng chữ + số + ký hiệu.
//   2. Mô phỏng tung 2 xúc xắc 100.000 lần, in phân bố tổng 2..12 (seed cố định để lặp lại được).
//   3. Chạy chương trình 2 lần: những dòng nào thay đổi, dòng nào giữ nguyên? Vì sao?
