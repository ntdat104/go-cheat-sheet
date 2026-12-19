// Bài 14.01 — Testing & Benchmarking
// Nguồn: https://gobyexample.com/testing-and-benchmarking (mở rộng thêm)
// Chạy:  go run ./lessons/14_testing/01_testing_and_benchmarking        (in hướng dẫn)
//
//	go test -v ./lessons/14_testing/01_testing_and_benchmarking        (chạy test)
//	go test -bench . -benchmem ./lessons/14_testing/01_testing_and_benchmarking
//
// Mục tiêu:
//   - Viết test với package testing: hàm TestXxx(t *testing.T), t.Errorf vs t.Fatalf.
//   - Viết test kiểu table-driven + subtest t.Run (idiom số 1 của Go).
//   - Viết benchmark BenchmarkXxx(b *testing.B) dùng b.Loop() (Go 1.24+).
//   - Biết các cờ go test hay dùng: -v, -run, -bench, -benchmem, -count, -cover, -race.
//
// File trong thư mục:
//
//	intutils.go   — code cần test (IntMin, JoinPlus, JoinBuilder)
//	main_test.go  — test + benchmark (đọc kỹ comment trong file này!)
//	main.go       — file này: chỉ in hướng dẫn + demo nhanh hàm.
package main

import "fmt"

func main() {
	/* ======================= 1. Hàm cần test ======================= */
	fmt.Println("==== 1. Hàm cần test ====")
	fmt.Println(IntMin(2, -2))                                // Output: -2
	fmt.Println(JoinBuilder([]string{"a", "b", "c"}))         // Output: a,b,c
	fmt.Println(JoinPlus([]string{"a", "b", "c"}) == "a,b,c") // Output: true

	/* ======================= 2. Quy ước của go test ======================= */
	fmt.Println("==== 2. Quy ước ====")
	rules := []string{
		"File test kết thúc bằng _test.go (không được build vào binary thật).",
		"Test:      func TestXxx(t *testing.T)      — Xxx bắt đầu bằng chữ HOA.",
		"Benchmark: func BenchmarkXxx(b *testing.B)",
		"Example:   func ExampleXxx()  + comment // Output: (bài 14.02)",
		"Fuzz:      func FuzzXxx(f *testing.F)      (bài 14.02)",
		"Test cùng package (white-box) hoặc package xxx_test (black-box, chỉ thấy API public).",
	}
	for _, r := range rules {
		fmt.Println(" -", r)
	}

	/* ======================= 3. Lệnh hay dùng ======================= */
	fmt.Println("==== 3. Lệnh hay dùng ====")
	fmt.Println("  PKG=./lessons/14_testing/01_testing_and_benchmarking")
	pkg := "$PKG"
	cmds := [][2]string{
		{"go test " + pkg, "chạy toàn bộ test (im lặng nếu PASS)"},
		{"go test -v " + pkg, "verbose: in từng test/subtest"},
		{"go test -run 'TableDriven/0,1' -v " + pkg, "chỉ chạy subtest khớp regex (dấu / tách cấp)"},
		{"go test -bench . " + pkg, "chạy test + mọi benchmark"},
		{"go test -run '^$' -bench Join -benchmem " + pkg, "chỉ benchmark, kèm số alloc"},
		{"go test -bench . -count 6 " + pkg + " > new.txt", "lặp 6 lần để so sánh bằng benchstat"},
		{"go test -cover " + pkg, "đo độ phủ (coverage)"},
		{"go test -race ./...", "phát hiện data race"},
		{"go test -count=1 ./...", "bỏ qua cache kết quả test"},
		{"go test -shuffle=on ./...", "xáo thứ tự test để lộ phụ thuộc ngầm"},
	}
	for _, c := range cmds {
		fmt.Printf("  %-52s # %s\n", c[0], c[1])
	}

	/* ======================= 4. Đọc kết quả benchmark ======================= */
	fmt.Println("==== 4. Đọc kết quả benchmark ====")
	fmt.Println("  BenchmarkJoin/builder-100-10   1000000   1053 ns/op   1016 B/op   7 allocs/op")
	legend := []string{
		"BenchmarkJoin/builder-100 : tên benchmark / tên sub-benchmark (b.Run)",
		"-10                       : GOMAXPROCS lúc chạy",
		"1000000                   : số vòng lặp đã chạy (b.N sau khi b.Loop kết thúc)",
		"1053 ns/op                : thời gian trung bình MỘT vòng lặp",
		"1016 B/op                 : byte cấp phát mỗi vòng (-benchmem hoặc b.ReportAllocs)",
		"7 allocs/op               : số lần cấp phát heap mỗi vòng",
	}
	for _, l := range legend {
		fmt.Println("    " + l)
	}
	// Output (ví dụ): số đo thật phụ thuộc máy (đây là Apple M4).

	// TIP: so sánh hiệu năng trước/sau bằng golang.org/x/perf/cmd/benchstat
	//      (công cụ ngoài stdlib, cài bằng go install khi cần).
	// GOTCHA: benchmark chạy trên laptop có nhiễu (pin, nhiệt, app khác) — luôn
	//      chạy -count nhiều lần và nhìn độ lệch, đừng tin một lần chạy.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Thêm case {0, 0, 0} vào TestIntMinTableDriven và chạy go test -v.
//   2. Cố ý làm sai IntMin (đổi < thành >) — xem thông báo lỗi của từng subtest.
//   3. Viết BenchmarkJoin với size 10_000 và so sánh plus vs builder.
