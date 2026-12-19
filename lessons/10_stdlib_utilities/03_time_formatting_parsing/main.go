// Bài 10.03 — Định dạng & phân tích thời gian (Format / Parse)
// Nguồn: https://gobyexample.com/time-formatting-parsing (mở rộng thêm)
// Chạy:  go run ./lessons/10_stdlib_utilities/03_time_formatting_parsing
//
// Mục tiêu:
//   - Hiểu "layout theo ví dụ" của Go: thời điểm tham chiếu Mon Jan 2 15:04:05 MST 2006.
//   - Thuộc mẹo nhớ 1 2 3 4 5 6 7 (01/02 03:04:05PM '06 -0700).
//   - Dùng các hằng layout có sẵn: RFC3339, DateTime, DateOnly, TimeOnly, Kitchen...
//   - Parse đúng múi giờ (Parse vs ParseInLocation) và xử lý lỗi parse.
package main

import (
	"fmt"
	"time"
)

func main() {
	p := fmt.Println

	/* ======================= 1. Ví dụ gốc gobyexample ======================= */
	p("==== 1. gobyexample ====")
	t := time.Now()
	p(t.Format(time.RFC3339)) // Output (ví dụ): 2026-12-19T10:15:30+07:00

	// Parse dùng CÙNG layout với Format.
	t1, e := time.Parse(time.RFC3339, "2012-11-01T22:08:41+00:00")
	p(t1) // Output: 2012-11-01 22:08:41 +0000 +0000
	_ = e

	// Layout tuỳ chỉnh: viết lại THỜI ĐIỂM THAM CHIẾU theo đúng hình dạng bạn muốn.
	p(t.Format("3:04PM"))                           // Output (ví dụ): 10:15AM
	p(t.Format("Mon Jan _2 15:04:05 2006"))         // Output (ví dụ): Sat Dec 19 10:15:30 2026
	p(t.Format("2006-01-02T15:04:05.999999-07:00")) // Output (ví dụ): 2026-12-19T10:15:30.123456+07:00

	form := "3 04 PM"
	t2, _ := time.Parse(form, "8 41 PM")
	p(t2) // Output: 0000-01-01 20:41:00 +0000 UTC   (thiếu ngày → năm 0, tháng 1, ngày 1)

	// Với dạng số thuần, có thể dùng Printf với các thành phần.
	fmt.Printf("%d-%02d-%02dT%02d:%02d:%02d-00:00\n",
		t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second())
	// Output (ví dụ): 2026-12-19T10:15:30-00:00

	// Parse trả error mô tả rõ khi input sai.
	ansic := "Mon Jan _2 15:04:05 2006"
	_, e = time.Parse(ansic, "8:41PM")
	p(e) // Output: parsing time "8:41PM" as "Mon Jan _2 15:04:05 2006": cannot parse "8:41PM" as "Mon"

	/* ======================= 2. Mẹo nhớ layout: 1 2 3 4 5 6 7 ======================= */
	p("\n==== 2. Reference time: 1 2 3 4 5 6 7 ====")
	// Thời điểm tham chiếu là: Mon Jan 2 15:04:05 MST 2006  (múi -0700)
	// Viết theo kiểu Mỹ tháng/ngày giờ:phút:giây năm múi giờ:
	//
	//     01/02 03:04:05PM '06 -0700
	//      1   2  3  4  5     6   7
	//   tháng ngày giờ phút giây năm múi giờ (-07)
	//
	// Bảng thành phần (component):
	//   Năm:    2006, 06
	//   Tháng:  01, 1, Jan, January
	//   Ngày:   02, 2, _2 (đệm space), 002 (ngày trong năm, Go 1.20+)
	//   Thứ:    Mon, Monday
	//   Giờ:    15 (24h), 03, 3 (12h) + PM/pm
	//   Phút:   04, 4      Giây: 05, 5
	//   Lẻ:     .000 (cố định 3 số), .999 (bỏ số 0 cuối), ,000 cũng được
	//   Múi:    MST, -0700, -07:00, Z0700, Z07:00 (in "Z" nếu là UTC)
	ref := time.Date(2026, 3, 7, 14, 5, 9, 120_000_000, time.UTC)
	layouts := []string{
		"2006-01-02 15:04:05",
		"02/01/2006",                // kiểu Việt Nam ngày/tháng/năm
		"2/1/06 3:04PM",             // không đệm số 0
		"Monday, 02 January 2006",   //
		"15:04:05.000",              // luôn 3 chữ số
		"15:04:05.999",              // bỏ số 0 thừa
		"2006-01-02T15:04:05Z07:00", // = RFC3339
		"20060102",                  // dạng gọn cho tên file
		"Ngày 2 tháng 1 năm 2006",   // chữ tự do được giữ nguyên
		"day 002 of 2006",           // ngày trong năm
	}
	for _, l := range layouts {
		fmt.Printf("%-28q → %s\n", l, ref.Format(l))
	}
	// Output:
	// "2006-01-02 15:04:05"        → 2026-03-07 14:05:09
	// "02/01/2006"                 → 07/03/2026
	// "2/1/06 3:04PM"              → 7/3/26 2:05PM
	// "Monday, 02 January 2006"    → Saturday, 07 March 2026
	// "15:04:05.000"               → 14:05:09.120
	// "15:04:05.999"               → 14:05:09.12
	// "2006-01-02T15:04:05Z07:00"  → 2026-03-07T14:05:09Z
	// "20060102"                   → 20260307
	// "Ngày 2 tháng 1 năm 2006"    → Ngày 7 tháng 3 năm 2026
	// "day 002 of 2006"            → day 066 of 2026

	// GOTCHA: viết nhầm layout kiểu "YYYY-MM-DD" hay "2006-02-01" sẽ KHÔNG báo lỗi mà ra kết quả sai.
	p(ref.Format("YYYY-MM-DD")) // Output: YYYY-MM-DD   (không có thành phần nào được nhận diện)
	// `go vet` (analyzer timeformat) bắt được lỗi "2006-02-01" khi layout là hằng số;
	// ở đây gán qua biến để minh hoạ hậu quả.
	swapped := "2006-02-01"
	p(ref.Format(swapped)) // Output: 2026-07-03   ← tháng và ngày bị đảo!
	// GOTCHA: "15" là giờ 24h, "03"/"3" là giờ 12h; dùng "03" mà quên "PM" sẽ mất thông tin.
	// GOTCHA: chữ số trong text tự do trùng thành phần layout cũng bị thay ("1" = tháng, "2" = ngày...).
	p(ref.Format("Ca 1 - phòng 2")) // Output: Ca 3 - phòng 7
	// (Go đủ thông minh để không thay "Mon" trong "Monitor" vì sau nó là chữ thường.)
	p(ref.Format("Monitor")) // Output: Monitor

	/* ======================= 3. Hằng layout có sẵn ======================= */
	p("\n==== 3. Predefined layouts ====")
	for _, l := range []struct{ name, layout string }{
		{"RFC3339", time.RFC3339},
		{"RFC3339Nano", time.RFC3339Nano},
		{"DateTime", time.DateTime}, // Go 1.20
		{"DateOnly", time.DateOnly}, // Go 1.20
		{"TimeOnly", time.TimeOnly}, // Go 1.20
		{"Kitchen", time.Kitchen},
		{"RFC1123", time.RFC1123}, // HTTP header dùng http.TimeFormat (luôn GMT)
		{"ANSIC", time.ANSIC},
	} {
		fmt.Printf("%-12s %s\n", l.name, ref.Format(l.layout))
	}
	// Output:
	// RFC3339      2026-03-07T14:05:09Z
	// RFC3339Nano  2026-03-07T14:05:09.12Z
	// DateTime     2026-03-07 14:05:09
	// DateOnly     2026-03-07
	// TimeOnly     14:05:09
	// Kitchen      2:05PM
	// RFC1123      Sat, 07 Mar 2026 14:05:09 UTC
	// ANSIC        Sat Mar  7 14:05:09 2026
	// TIP: API/JSON/log → RFC3339 (chuẩn ISO 8601, có múi giờ, sắp xếp được như chuỗi khi cùng múi).

	/* ======================= 4. Parse và múi giờ ======================= */
	p("\n==== 4. Parse & time zones ====")
	// Parse: input KHÔNG có thông tin múi giờ → coi là UTC.
	a, _ := time.Parse(time.DateTime, "2026-12-19 09:00:00")
	p(a) // Output: 2026-12-19 09:00:00 +0000 UTC
	// ParseInLocation: input không có múi giờ → hiểu theo Location truyền vào. Hay dùng cho form nhập liệu.
	vn := time.FixedZone("ICT", 7*3600)
	b, _ := time.ParseInLocation(time.DateTime, "2026-12-19 09:00:00", vn)
	p(b, "→ UTC:", b.UTC()) // Output: 2026-12-19 09:00:00 +0700 ICT → UTC: 2026-12-19 02:00:00 +0000 UTC
	p(a.Equal(b))           // Output: false  (lệch 7 tiếng!)

	// Input CÓ offset → offset đó được tôn trọng.
	c, _ := time.Parse(time.RFC3339, "2026-12-19T09:00:00+07:00")
	p(c.Equal(b)) // Output: true

	// Parse phần lẻ giây: layout có ".000" yêu cầu đúng 3 số; nhưng sau giây, Parse chấp nhận
	// phần lẻ bất kỳ ngay cả khi layout không có.
	d, err := time.Parse(time.DateTime, "2026-12-19 09:00:00.123456")
	p(d.Nanosecond(), err) // Output: 123456000 <nil>

	/* ======================= 5. Lỗi parse ======================= */
	p("\n==== 5. Parse errors ====")
	for _, in := range []string{"2026-13-01", "2026-02-30", "19/12/2026", "2026-1-5"} {
		_, err := time.Parse(time.DateOnly, in)
		p(err)
	}
	// Output:
	// parsing time "2026-13-01": month out of range
	// parsing time "2026-02-30": day out of range
	// parsing time "19/12/2026" as "2006-01-02": cannot parse "19/12/2026" as "2006"
	// parsing time "2026-1-5" as "2006-01-02": cannot parse "1-5" as "01"
	// TIP: chấp nhận nhiều định dạng → thử lần lượt một danh sách layout, trả về layout đầu tiên parse được.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. In thời gian hiện tại theo dạng "Thứ Bảy, 19/12/2026 lúc 10:15" (tự map Weekday sang tiếng Việt).
//   2. Parse "07/03/2026 14:05" (ngày/tháng/năm) theo giờ Việt Nam rồi in ở RFC3339 UTC.
//   3. Tìm layout để in "2026-W51" (năm ISO + tuần ISO) — có làm được bằng Format không? (gợi ý: ISOWeek)
