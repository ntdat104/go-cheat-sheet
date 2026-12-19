// Bài 10.01 — Thời gian (time.Time, time.Duration, Location)
// Nguồn: https://gobyexample.com/time (mở rộng thêm)
// Chạy:  go run ./lessons/10_stdlib_utilities/01_time
//
// Mục tiêu:
//   - Tạo time.Time bằng time.Now / time.Date; trích xuất năm, tháng, ngày, thứ...
//   - So sánh (Before/After/Equal/Compare), tính khoảng cách (Sub, Since, Until) và cộng trừ (Add, AddDate).
//   - Làm việc với Duration: hằng số, chuyển đơn vị, Truncate/Round.
//   - Hiểu múi giờ (Location), đồng hồ đơn điệu (monotonic clock) và vì sao không dùng == để so sánh Time.
package main

import (
	"fmt"
	"time"
	_ "time/tzdata" // nhúng CSDL múi giờ vào binary → LoadLocation chạy được cả trên máy/container thiếu tzdata
)

func main() {
	p := fmt.Println

	/* ======================= 1. Ví dụ gốc gobyexample ======================= */
	p("==== 1. time.Now & time.Date ====")
	now := time.Now()
	p(now) // Output (ví dụ): 2026-12-19 10:15:30.123456 +0700 +07 m=+0.000012345
	// "m=+0.0000..." là số đọc đồng hồ đơn điệu (monotonic) — xem mục 5.

	// time.Date(năm, tháng, ngày, giờ, phút, giây, nano giây, Location).
	then := time.Date(2009, 11, 17, 20, 34, 58, 651387237, time.UTC)
	p(then) // Output: 2009-11-17 20:34:58.651387237 +0000 UTC

	p(then.Year())       // Output: 2009
	p(then.Month())      // Output: November   (kiểu time.Month có String())
	p(then.Day())        // Output: 17
	p(then.Hour())       // Output: 20
	p(then.Minute())     // Output: 34
	p(then.Second())     // Output: 58
	p(then.Nanosecond()) // Output: 651387237
	p(then.Location())   // Output: UTC
	p(then.Weekday())    // Output: Tuesday

	p(then.Before(now)) // Output: true
	p(then.After(now))  // Output: false
	p(then.Equal(now))  // Output: false

	// Sub trả về Duration giữa hai thời điểm.
	diff := now.Sub(then)
	p(diff)               // Output (ví dụ): 149429h40m31.472068763s
	p(diff.Hours())       // Output (ví dụ): 149429.67540890796
	p(diff.Minutes())     // Output (ví dụ): 8.965780524534478e+06
	p(diff.Seconds())     // Output (ví dụ): 5.379468314720688e+08
	p(diff.Nanoseconds()) // Output (ví dụ): 537946831472068763

	p(then.Add(diff))  // Output (ví dụ): = now (theo UTC)
	p(then.Add(-diff)) // Output (ví dụ): lùi lại một khoảng diff trước then

	/* ======================= 2. Thành phần khác & Compare ======================= */
	p("\n==== 2. More components & Compare ====")
	t := time.Date(2026, time.December, 19, 9, 30, 0, 0, time.UTC)
	y, w := t.ISOWeek()
	p(t.YearDay(), y, w) // Output: 353 2026 51
	yy, mm, dd := t.Date()
	p(yy, mm, dd) // Output: 2026 December 19
	// Compare (Go 1.20) trả -1/0/+1 — dùng trực tiếp cho slices.SortFunc.
	p(t.Compare(then), then.Compare(t), t.Compare(t)) // Output: 1 -1 0
	p(time.Time{}.IsZero(), time.Time{})              // Output: true 0001-01-01 00:00:00 +0000 UTC

	/* ======================= 3. Duration ======================= */
	p("\n==== 3. Duration ====")
	// Duration là int64 nano giây. Dùng hằng số nhân với số.
	d := 90*time.Minute + 30*time.Second
	p(d, d.Minutes(), int64(d))               // Output: 1h30m30s 90.5 5430000000000
	p(time.Duration(1500) * time.Millisecond) // Output: 1.5s
	// GOTCHA: `n * time.Second` với n kiểu int sẽ lỗi biên dịch (mismatched types) → time.Duration(n) * time.Second.
	n := 3
	p(time.Duration(n) * time.Second) // Output: 3s

	pd, err := time.ParseDuration("1h15m30.5s")
	p(pd, err)                                       // Output: 1h15m30.5s <nil>
	p(pd.Truncate(time.Minute), pd.Round(time.Hour)) // Output: 1h15m0s 1h0m0s

	/* ======================= 4. Cộng trừ lịch: AddDate ======================= */
	p("\n==== 4. AddDate & normalisation ====")
	p(t.AddDate(0, 1, 0).Format(time.DateOnly))   // Output: 2027-01-19
	p(t.AddDate(0, 0, -19).Format(time.DateOnly)) // Output: 2026-11-30
	// GOTCHA: Go chuẩn hoá ngày tràn: 31/01 + 1 tháng = "31/02" → 03/03.
	jan31 := time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC)
	p(jan31.AddDate(0, 1, 0).Format(time.DateOnly)) // Output: 2026-03-03
	// Mẹo lấy ngày cuối tháng: ngày 0 của tháng sau.
	lastFeb := time.Date(2028, 3, 0, 0, 0, 0, 0, time.UTC)
	p(lastFeb.Format(time.DateOnly)) // Output: 2028-02-29  (năm nhuận)

	// Truncate theo ngày: chỉ đúng với UTC! Với múi giờ khác nên dựng lại bằng time.Date.
	p(t.Truncate(24 * time.Hour)) // Output: 2026-12-19 00:00:00 +0000 UTC
	startOfDay := func(t time.Time) time.Time {
		y, m, d := t.Date()
		return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
	}
	p(startOfDay(t.Add(5 * time.Hour))) // Output: 2026-12-19 00:00:00 +0000 UTC

	/* ======================= 5. Múi giờ (Location) ======================= */
	p("\n==== 5. Locations ====")
	hcm, err := time.LoadLocation("Asia/Ho_Chi_Minh")
	if err != nil {
		panic(err)
	}
	ny, _ := time.LoadLocation("America/New_York")
	meeting := time.Date(2026, 12, 19, 9, 0, 0, 0, hcm)
	p(meeting)        // Output: 2026-12-19 09:00:00 +0700 +07
	p(meeting.In(ny)) // Output: 2026-12-18 21:00:00 -0500 EST
	p(meeting.UTC())  // Output: 2026-12-19 02:00:00 +0000 UTC
	// Cùng một THỜI ĐIỂM, chỉ khác cách hiển thị:
	p(meeting.Equal(meeting.In(ny))) // Output: true
	// GOTCHA: == so sánh cả Location và monotonic → false dù cùng thời điểm. Luôn dùng Equal.
	p(meeting == meeting.In(ny)) // Output: false

	fixed := time.FixedZone("ICT", 7*60*60)     // múi giờ cố định, không cần tzdata
	p(time.Date(2026, 1, 1, 0, 0, 0, 0, fixed)) // Output: 2026-01-01 00:00:00 +0700 ICT
	// TIP: lưu trữ/so sánh bằng UTC; chỉ chuyển sang giờ địa phương khi HIỂN THỊ.

	/* ======================= 6. Monotonic clock & đo thời gian ======================= */
	p("\n==== 6. Measuring elapsed time ====")
	// time.Now() chứa cả "wall clock" (giờ treo tường, có thể bị chỉnh NTP) và
	// "monotonic clock" (chỉ tăng). Sub/Since giữa hai Now() dùng monotonic → không bị âm khi đổi giờ hệ thống.
	start := time.Now()
	sum := 0
	for i := range 1_000_000 {
		sum += i
	}
	elapsed := time.Since(start)                           // = time.Now().Sub(start)
	p("sum:", sum, "elapsed < 1s:", elapsed < time.Second) // Output: sum: 499999500000 elapsed < 1s: true
	p(elapsed)                                             // Output (ví dụ): 312.5µs
	deadline := time.Now().Add(2 * time.Second)
	p(time.Until(deadline) > time.Second) // Output: true
	// Round(0) bỏ phần monotonic (ví dụ trước khi so sánh/serialise).
	p(now.Round(0).Equal(now)) // Output: true
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Tính số ngày còn lại đến Tết Dương lịch 2027 (theo giờ Hà Nội).
//   2. Viết hàm trả về ngày cuối cùng của tháng cho một time.Time bất kỳ.
//   3. Đổi 1 giờ chiều ở Tokyo sang giờ London và giờ Việt Nam.
