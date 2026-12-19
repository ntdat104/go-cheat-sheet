// Bài 10.02 — Unix epoch (giây/mili/micro/nano giây kể từ 1970-01-01 UTC)
// Nguồn: https://gobyexample.com/epoch (mở rộng thêm)
// Chạy:  go run ./lessons/10_stdlib_utilities/02_epoch
//
// Mục tiêu:
//   - Lấy timestamp với Unix / UnixMilli / UnixMicro / UnixNano.
//   - Chuyển ngược timestamp → time.Time với time.Unix / UnixMilli / UnixMicro.
//   - Biết bẫy đơn vị (giây vs mili giây), múi giờ khi in, và giới hạn của UnixNano.
package main

import (
	"fmt"
	"math"
	"time"
)

func main() {
	/* ======================= 1. Ví dụ gốc gobyexample ======================= */
	fmt.Println("==== 1. Unix timestamps ====")
	now := time.Now()
	fmt.Println(now)             // Output (ví dụ): 2026-12-19 10:15:30.123456789 +0700 +07 m=+0.000012
	fmt.Println(now.Unix())      // Output (ví dụ): 1797650130            (giây)
	fmt.Println(now.UnixMilli()) // Output (ví dụ): 1797650130123         (mili giây)
	fmt.Println(now.UnixNano())  // Output (ví dụ): 1797650130123456789   (nano giây)

	// Chuyển ngược: time.Unix(giây, nano giây).
	fmt.Println(time.Unix(now.Unix(), 0))     // Output (ví dụ): 2026-12-19 10:15:30 +0700 +07
	fmt.Println(time.Unix(0, now.UnixNano())) // Output (ví dụ): 2026-12-19 10:15:30.123456789 +0700 +07

	/* ======================= 2. Với giá trị cố định ======================= */
	fmt.Println("\n==== 2. Fixed timestamps ====")
	// Epoch = 0 giây = 1970-01-01 00:00:00 UTC.
	fmt.Println(time.Unix(0, 0).UTC()) // Output: 1970-01-01 00:00:00 +0000 UTC

	ts := int64(1700000000)
	t := time.Unix(ts, 0).UTC()
	fmt.Println(t) // Output: 2023-11-14 22:13:20 +0000 UTC
	// GOTCHA: time.Unix trả về giờ theo múi giờ LOCAL của máy. Gọi .UTC() để output không phụ thuộc máy.

	ms := int64(1700000000123)
	fmt.Println(time.UnixMilli(ms).UTC())                   // Output: 2023-11-14 22:13:20.123 +0000 UTC
	fmt.Println(time.UnixMicro(1700000000123456).UTC())     // Output: 2023-11-14 22:13:20.123456 +0000 UTC
	fmt.Println(t.UnixMilli(), t.UnixMicro(), t.UnixNano()) // Output: 1700000000000 1700000000000000 1700000000000000000

	// Tách phần giây và phần lẻ.
	sec, frac := ms/1000, ms%1000
	fmt.Println(time.Unix(sec, frac*int64(time.Millisecond)).UTC().Equal(time.UnixMilli(ms))) // Output: true

	/* ======================= 3. Bẫy đơn vị ======================= */
	fmt.Println("\n==== 3. Unit mix-ups ====")
	// GOTCHA kinh điển: JavaScript Date.now() trả về MILI giây; nhiều API khác trả về GIÂY.
	// Nhầm đơn vị → năm 55000-something hoặc tháng 1/1970.
	jsNow := int64(1700000000123)
	fmt.Println(time.Unix(jsNow, 0).UTC().Year()) // Output: 55840  ← sai! đây là mili giây
	fmt.Println(time.Unix(ts/1000, 0).UTC())      // Output: 1970-01-20 16:13:20 +0000 UTC  ← sai chiều ngược lại

	// Heuristic đoán đơn vị theo số chữ số (10 = giây, 13 = mili, 16 = micro, 19 = nano).
	guess := func(v int64) time.Time {
		switch {
		case v > 1e17:
			return time.Unix(0, v)
		case v > 1e14:
			return time.UnixMicro(v)
		case v > 1e11:
			return time.UnixMilli(v)
		default:
			return time.Unix(v, 0)
		}
	}
	for _, v := range []int64{1700000000, 1700000000123, 1700000000123456, 1700000000123456789} {
		fmt.Println(guess(v).UTC().Format(time.RFC3339Nano))
	}
	// Output:
	// 2023-11-14T22:13:20Z
	// 2023-11-14T22:13:20.123Z
	// 2023-11-14T22:13:20.123456Z
	// 2023-11-14T22:13:20.123456789Z
	// TIP: tốt nhất là đặt tên field có đơn vị: created_at_ms, expires_in_sec.

	/* ======================= 4. Giới hạn ======================= */
	fmt.Println("\n==== 4. Limits ====")
	// UnixNano chỉ biểu diễn được khoảng năm 1678..2262 (int64 nano giây).
	maxNano := time.Unix(0, math.MaxInt64).UTC()
	fmt.Println(maxNano) // Output: 2262-04-11 23:47:16.854775807 +0000 UTC
	far := time.Date(3000, 1, 1, 0, 0, 0, 0, time.UTC)
	fmt.Println(far.Unix(), far.UnixNano()) // Output: 32503680000 -4389808147419103232  ← UnixNano tràn!
	// GOTCHA: time.Time{} (zero) .Unix() là số âm rất lớn, không phải 0.
	fmt.Println(time.Time{}.Unix()) // Output: -62135596800
	// TIP: dùng Unix()/UnixMilli() cho lưu trữ; time.Time (RFC 3339) cho JSON/API dễ đọc.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Tính "bao nhiêu ngày đã trôi qua kể từ epoch" của hôm nay.
//   2. Ngày 2038-01-19 03:14:07 UTC có gì đặc biệt với int32 (gợi ý: math.MaxInt32)?
//   3. Viết hàm parse chuỗi "1700000000.5" (giây có phần lẻ) thành time.Time.
