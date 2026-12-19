# Quy ước của repo (Conventions)

Tài liệu này mô tả cấu trúc chuẩn của mỗi bài học, bài tập và README chặng.
Mọi nội dung mới thêm vào repo nên tuân theo quy ước này để việc học nhất quán.

## 1. Cấu trúc thư mục

```
lessons/NN_stage/MM_lesson_name/main.go      # bài học chạy được: go run ./lessons/NN_stage/MM_lesson_name
lessons/NN_stage/README.md                   # tóm tắt lý thuyết + gotchas + câu hỏi tự kiểm tra
exercises/NN_stage/exercises.go              # đề bài (//go:build !solution) — bạn sửa file này
exercises/NN_stage/solution.go               # lời giải  (//go:build solution) — chỉ xem khi đã làm xong
exercises/NN_stage/exercises_test.go         # test chấm điểm, dùng chung cho cả đề và lời giải
projects/                                    # capstone project tổng hợp
docs/                                        # cheatsheet, quy ước
```

- `NN`, `MM` là số 2 chữ số để sắp xếp đúng thứ tự học.
- Tên thư mục dùng `snake_case` tiếng Anh, khớp slug của gobyexample (`range-over-channels` → `range_over_channels`).
- Bài không có trong gobyexample (bổ sung để "master" Go) ghi rõ `Nguồn: bổ sung` ở header.

## 2. Mẫu một bài học (`main.go`)

```go
// Bài 03.04 — Closures
// Nguồn: https://gobyexample.com/closures (mở rộng thêm)
// Chạy:  go run ./lessons/03_functions/04_closures
//
// Mục tiêu:
//   - Hiểu hàm ẩn danh (anonymous function) và closure "bắt" biến bên ngoài.
//   - Biết closure giữ tham chiếu tới biến, không phải bản sao giá trị.
//   - Tránh bẫy closure trong vòng lặp + goroutine.
package main

import "fmt"

// intSeq trả về một hàm. Hàm trả về "đóng gói" (closes over) biến i,
// nên mỗi lần gọi, i vẫn còn sống và tăng dần.
func intSeq() func() int {
	i := 0
	return func() int {
		i++
		return i
	}
}

func main() {
	/* ======================= 1. Closure cơ bản ======================= */
	fmt.Println("==== 1. Closure cơ bản ====")
	nextInt := intSeq()
	fmt.Println(nextInt()) // Output: 1
	fmt.Println(nextInt()) // Output: 2

	// GOTCHA: ...  (bẫy thường gặp)
	// TIP: ...     (best practice / idiom)
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. ...
//   2. ...
```

Quy tắc:

1. **Header** luôn có: tiêu đề `Bài NN.MM — Tên`, `Nguồn`, `Chạy`, `Mục tiêu` (2–5 gạch đầu dòng).
2. **Chia section** bằng banner `/* ======================= N. Tiêu đề ======================= */`
   và in `fmt.Println("==== N. Tiêu đề ====")` để output dễ đọc.
3. **Comment tiếng Việt**, giải thích *tại sao* chứ không chỉ *cái gì*. Thuật ngữ giữ tiếng Anh
   kèm giải nghĩa lần đầu: "slice (lát cắt)".
4. **`// Output: ...`** ngay sau dòng in ra kết quả xác định (deterministic).
   Kết quả không xác định (thời gian, random, thứ tự goroutine) ghi `// Output (ví dụ): ...`.
5. **`// GOTCHA:`** cho bẫy hay gặp, **`// TIP:`** cho idiom/best practice. Dùng đúng 2 tag này để dễ `grep`.
6. Kết thúc bằng khối **`// BÀI TẬP NHỎ`** gồm 1–3 thử nghiệm nhỏ.
7. Bao phủ **toàn bộ** nội dung ví dụ gốc của gobyexample, sau đó mở rộng những gì cần để dùng thực tế.
8. Chương trình phải:
   - tự kết thúc trong vài giây (`timeout 15s go run ...` phải xong), không chờ stdin;
   - không truy cập Internet (dùng `httptest`/server local thay vì website thật);
   - ghi file vào thư mục tạm (`os.MkdirTemp`) và dọn dẹp bằng `defer os.RemoveAll`;
   - chỉ dùng thư viện chuẩn (stdlib); `gofmt` sạch; `go vet` sạch.
9. Bài cần nhiều file (test, embed, package con) được phép có thêm file trong cùng thư mục.

## 3. Mẫu bài tập (`exercises/NN_stage/`)

- Package tên theo chặng, ví dụ `package basics` (tên thư mục bắt đầu bằng số nên package đặt tên riêng).
- `exercises.go` có build tag `//go:build !solution`, mỗi hàm có doc comment mô tả đề bài + ví dụ,
  thân hàm là `// TODO: viết code ở đây` và trả về zero value (KHÔNG `panic`, để test fail từng case chứ không sập cả bộ).
- `solution.go` có build tag `//go:build solution`, chữ ký hàm giống hệt, lời giải idiomatic có comment giải thích.
- `exercises_test.go` (không build tag): test table-driven với `t.Run`, thông báo lỗi rõ ràng.
- Mỗi chặng 5–8 bài, xếp từ dễ đến khó, bài cuối là bài tổng hợp.
- Bài liên quan concurrency phải chạy sạch với `-race`.

```bash
go test ./exercises/01_basics/                 # chấm bài của bạn (fail cho tới khi làm xong)
go test -tags solution ./exercises/01_basics/  # chạy lời giải mẫu (luôn pass)
```

## 4. Mẫu README của chặng (`lessons/NN_stage/README.md`)

1. `# Chặng NN — Tên chặng` + 1 đoạn "Vì sao chặng này quan trọng".
2. **Mục tiêu** sau khi học xong.
3. **Bảng bài học**: `| # | Bài | Khái niệm chính | Nguồn |` (link tới thư mục bài).
4. **Tóm tắt lý thuyết** (cheat sheet cô đọng của chặng, có code ngắn).
5. **Gotchas** — các bẫy quan trọng nhất.
6. **Câu hỏi tự kiểm tra** — mỗi câu kèm đáp án ẩn trong `<details>`.
7. **Bài tập** — link tới `exercises/NN_stage` + lệnh chạy.
8. **Checklist hoàn thành** — `- [ ]` để tự đánh dấu.
