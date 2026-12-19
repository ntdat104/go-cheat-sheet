//go:build !solution

// Package utilities chứa bài tập chặng 10 — Tiện ích thư viện chuẩn
// (time, epoch, format/parse thời gian, random, strconv, net/url, sha256/hmac, base64/hex).
//
// Cách làm: sửa các hàm trong file này rồi chạy
//
//	go test ./exercises/10_stdlib_utilities/
//
// Lời giải mẫu ở solution.go (go test -tags solution ./exercises/10_stdlib_utilities/).
package utilities

import "time"

// Bài 1 (dễ) — ParseIntList phân tích danh sách số nguyên hệ 10 cách nhau bởi dấu phẩy.
//   - Bỏ khoảng trắng quanh mỗi số: " 1, 2 ,3 " → [1 2 3].
//   - Chuỗi rỗng hoặc chỉ toàn khoảng trắng → slice rỗng (len 0), err nil.
//   - Phần tử rỗng ("1,,2") hoặc không phải số ("1,x") → trả lỗi.
//   - Số có số 0 đứng đầu vẫn là hệ 10: "010" → 10.
//
// Gợi ý: strings.Split, strings.TrimSpace, strconv.Atoi (hoặc ParseInt base 10).
func ParseIntList(s string) ([]int, error) {
	// TODO: viết code ở đây
	return nil, nil
}

// Bài 2 (dễ) — FormatVN định dạng t (giữ nguyên Location của t) theo kiểu Việt Nam:
//
//	"<Thứ>, DD/MM/YYYY HH:MM"   (giờ 24h, có đệm số 0)
//
// với <Thứ> là: "Chủ Nhật", "Thứ Hai", "Thứ Ba", "Thứ Tư", "Thứ Năm", "Thứ Sáu", "Thứ Bảy".
//
// Ví dụ: FormatVN(time.Date(2026, 12, 19, 9, 5, 0, 0, time.UTC)) == "Thứ Bảy, 19/12/2026 09:05"
// Gợi ý: t.Weekday() là chỉ số 0 (Chủ Nhật)..6; layout "02/01/2006 15:04".
func FormatVN(t time.Time) string {
	// TODO: viết code ở đây
	return ""
}

// Bài 3 (trung bình) — BusinessDaysBetween đếm số ngày làm việc (Thứ Hai..Thứ Sáu)
// trong khoảng ngày [start, end) — tính start, KHÔNG tính end. Chỉ xét phần NGÀY
// (năm-tháng-ngày theo Location của từng giá trị), bỏ qua giờ phút.
//   - end <= start (theo ngày) → 0.
//
// Ví dụ: từ Thứ Sáu 2026-12-18 đến Thứ Ba 2026-12-22 → 2 (Thứ Sáu, Thứ Hai).
// Gợi ý: chuẩn hoá về time.Date(y, m, d, 0, 0, 0, 0, time.UTC) rồi lặp AddDate(0, 0, 1).
func BusinessDaysBetween(start, end time.Time) int {
	// TODO: viết code ở đây
	return 0
}

// Bài 4 (trung bình) — SetQueryParam đặt (ghi đè) tham số key=value trong query của rawURL,
// giữ nguyên các tham số khác, và trả về URL mới. Query kết quả được mã hoá bằng
// url.Values.Encode (key sắp xếp tăng dần). Fragment (#...) được giữ nguyên.
//   - rawURL không parse được, hoặc không phải URL tuyệt đối (thiếu scheme hoặc host) → lỗi.
//
// Ví dụ: SetQueryParam("https://x.io/s?q=go&page=1#top", "page", "2")
//
//	== "https://x.io/s?page=2&q=go#top"
//
// Gợi ý: url.Parse, u.Query(), Set, u.RawQuery = q.Encode(), u.String().
func SetQueryParam(rawURL, key, value string) (string, error) {
	// TODO: viết code ở đây
	return "", nil
}

// Bài 5 (trung bình) — ShuffledCopy trả về một BẢN SAO đã xáo trộn của items,
// dùng nguồn ngẫu nhiên có seed để kết quả lặp lại được:
//   - Cùng items + cùng seed → luôn cùng kết quả. Seed khác → (gần như chắc chắn) khác.
//   - KHÔNG được sửa slice items gốc.
//   - items rỗng → slice rỗng (len 0).
//
// Gợi ý: rand.New(rand.NewPCG(seed, seed)) của math/rand/v2, slices.Clone, r.Shuffle.
func ShuffledCopy(items []string, seed uint64) []string {
	// TODO: viết code ở đây
	return nil
}

// Bài 6 (trung bình) — SignHMAC trả về chữ ký HMAC-SHA256 của message với secret, dạng hex chữ thường (64 ký tự).
//
// Ví dụ: SignHMAC("key", "The quick brown fox jumps over the lazy dog") ==
//
//	"f7bc83f430538424b13298e6aa6fb143ef4d59a14946175997479dbc2d1a3cd8"
func SignHMAC(secret, message string) string {
	// TODO: viết code ở đây
	return ""
}

// VerifyHMAC (thuộc bài 6) trả về true nếu sigHex là chữ ký đúng của message.
//   - sigHex không phải hex hợp lệ → false.
//   - Chấp nhận cả hex chữ HOA.
//   - So sánh bằng hmac.Equal (constant-time), KHÔNG dùng ==.
func VerifyHMAC(secret, message, sigHex string) bool {
	// TODO: viết code ở đây
	return false
}

// Bài 7 (khó) — ParseFlexibleDate phân tích s theo một trong các định dạng sau (thử lần lượt):
//
//	time.RFC3339            "2026-12-19T09:05:00+07:00"   (có offset → dùng offset trong chuỗi)
//	time.DateTime           "2026-12-19 09:05:00"
//	"2006-01-02 15:04"      "2026-12-19 09:05"
//	time.DateOnly           "2026-12-19"
//	"02/01/2006"            "19/12/2026"                  (kiểu Việt Nam ngày/tháng/năm)
//	unix seconds            "1797650100"                  (chuỗi toàn chữ số, ≥ 9 ký tự)
//
// Các định dạng KHÔNG có offset được hiểu theo loc. Unix seconds trả về time.Unix(n, 0).In(loc).
// Bỏ khoảng trắng hai đầu trước khi parse. Không khớp định dạng nào → lỗi.
//
// Gợi ý: time.ParseInLocation với danh sách layout; strconv.ParseInt cho unix.
func ParseFlexibleDate(s string, loc *time.Location) (time.Time, error) {
	// TODO: viết code ở đây
	return time.Time{}, nil
}

// Bài 8 (khó, tổng hợp) — MakeToken / ParseToken: một "mini JWT".
//
// MakeToken tạo token dạng  <payload>.<signature>  trong đó:
//   - payload   = base64.RawURLEncoding( JSON {"sub":"<sub>","exp":<exp.Unix()>} )
//     (đúng thứ tự key sub rồi exp, không khoảng trắng — json.Marshal một struct là ra đúng).
//   - signature = base64.RawURLEncoding( HMAC-SHA256(secret, <payload>) )  — ký trên CHUỖI payload đã encode.
func MakeToken(sub string, exp time.Time, secret []byte) string {
	// TODO: viết code ở đây
	return ""
}

// ParseToken kiểm tra token và trả về sub. Trả lỗi nếu:
//   - không đúng dạng 2 phần ngăn cách bởi đúng một dấu ".";
//   - signature không decode được hoặc sai (so sánh constant-time);
//   - payload không decode được (base64 hoặc JSON);
//   - token đã hết hạn: now >= exp (so sánh theo giây Unix: now.Unix() >= exp).
func ParseToken(token string, now time.Time, secret []byte) (string, error) {
	// TODO: viết code ở đây
	return "", nil
}
