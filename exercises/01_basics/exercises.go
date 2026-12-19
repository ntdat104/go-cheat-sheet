//go:build !solution

// Package basics chứa bài tập chặng 01 — Nền tảng (basics).
//
// Cách làm: sửa các hàm trong file này rồi chạy
//
//	go test ./exercises/01_basics/
//
// Lời giải mẫu ở solution.go (go test -tags solution ./exercises/01_basics/).
// Chỉ cần kiến thức của chặng 01: biến, hằng, for, if/else, switch, chuyển kiểu.
package basics

// Bài 1 (dễ) — Abs trả về giá trị tuyệt đối của n.
//
// Ví dụ: Abs(-5) == 5, Abs(3) == 3, Abs(0) == 0.
func Abs(n int) int {
	// TODO: viết code ở đây
	return 0
}

// Bài 2 (dễ) — FizzBuzz trả về:
//   - "FizzBuzz" nếu n chia hết cho cả 3 và 5,
//   - "Fizz" nếu chỉ chia hết cho 3,
//   - "Buzz" nếu chỉ chia hết cho 5,
//   - ngược lại là chính số đó dạng chuỗi thập phân (vd "7", "-1").
//
// Gợi ý: switch không điều kiện; chú ý thứ tự case. Dùng strconv.Itoa, KHÔNG dùng string(n).
func FizzBuzz(n int) string {
	// TODO: viết code ở đây
	return ""
}

// Bài 3 (dễ) — Grade xếp loại điểm số (thang 0–100):
//
//	90–100 → "A", 80–89 → "B", 70–79 → "C", 50–69 → "D", 0–49 → "F",
//	ngoài khoảng [0, 100] → "invalid".
//
// Gợi ý: early return cho trường hợp invalid, rồi dùng switch.
func Grade(score int) string {
	// TODO: viết code ở đây
	return ""
}

// Bài 4 (trung bình) — SumDigits trả về tổng các chữ số của n (bỏ qua dấu âm).
//
// Ví dụ: SumDigits(1234) == 10, SumDigits(-56) == 11, SumDigits(0) == 0.
// Gợi ý: vòng for kiểu "while": lấy n%10 rồi n /= 10.
func SumDigits(n int) int {
	// TODO: viết code ở đây
	return 0
}

// Bài 5 (trung bình) — IsPrime cho biết n có phải số nguyên tố không.
// Số < 2 không phải số nguyên tố.
//
// Ví dụ: IsPrime(2) == true, IsPrime(9) == false, IsPrime(97) == true.
// Gợi ý: chỉ cần thử chia tới i*i <= n.
func IsPrime(n int) bool {
	// TODO: viết code ở đây
	return false
}

// Bài 6 (trung bình) — ToInt8 chuyển n sang int8 một cách AN TOÀN:
// trả về (int8(n), true) nếu n nằm trong [-128, 127], ngược lại (0, false).
//
// Ví dụ: ToInt8(100) == (100, true), ToInt8(200) == (0, false).
// Gợi ý: so sánh với math.MinInt8 / math.MaxInt8 TRƯỚC khi chuyển kiểu
// (int8(200) sẽ âm thầm wrap thành -56).
func ToInt8(n int) (int8, bool) {
	// TODO: viết code ở đây
	return 0, false
}

// Bài 7 (khó) — CollatzSteps đếm số bước để đưa n về 1 theo quy tắc Collatz:
// nếu n chẵn thì n = n/2, nếu lẻ thì n = 3n+1.
// Trả về -1 nếu n <= 0.
//
// Ví dụ: CollatzSteps(1) == 0, CollatzSteps(6) == 8 (6→3→10→5→16→8→4→2→1).
func CollatzSteps(n int) int {
	// TODO: viết code ở đây
	return 0
}

// Bài 8 (tổng hợp) — HumanSize định dạng số byte thành chuỗi dễ đọc, dùng đơn vị nhị phân
// B, KB, MB, GB, TB (1 KB = 1024 B). Quy tắc:
//   - n < 0 → "invalid".
//   - n < 1024 → "<n> B" (số nguyên), ví dụ "512 B".
//   - Ngược lại chọn đơn vị LỚN NHẤT sao cho giá trị >= 1, in với 1 chữ số thập phân:
//     1536 → "1.5 KB", 1048576 → "1.0 MB", 5*1024^4 → "5.0 TB".
//   - TB là đơn vị lớn nhất (1024 TB → "1024.0 TB").
//
// Gợi ý: khai báo hằng KB, MB, GB, TB bằng iota (1 << (10 * iota)); chuyển sang float64
// khi chia; dùng fmt.Sprintf("%.1f %s", ...).
func HumanSize(n int64) string {
	// TODO: viết code ở đây
	return ""
}
