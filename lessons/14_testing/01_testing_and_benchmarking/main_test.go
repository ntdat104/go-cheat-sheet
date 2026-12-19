// Test của bài 14.01. Chạy:
//
//	go test -v ./lessons/14_testing/01_testing_and_benchmarking
//	go test -bench . -benchmem ./lessons/14_testing/01_testing_and_benchmarking
//
// Code đang test ở package main chỉ để demo; thực tế có thể là bất kỳ package
// nào. Test thường nằm CÙNG package với code được test.
package main

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

/* ======================= 1. Test cơ bản (bản gốc) ======================= */

// Hàm test có tên bắt đầu bằng Test và nhận *testing.T.
func TestIntMinBasic(t *testing.T) {
	ans := IntMin(2, -2)
	if ans != -2 {
		// t.Error* báo lỗi nhưng VẪN chạy tiếp phần còn lại của test.
		// t.Fatal* báo lỗi và DỪNG test ngay (dùng khi bước sau vô nghĩa nếu bước này hỏng).
		t.Errorf("IntMin(2, -2) = %d; want -2", ans)
	}
}

/* ======================= 2. Table-driven + subtest (bản gốc) ======================= */

// Viết test lặp đi lặp lại rất chán, nên idiom của Go là table-driven:
// liệt kê input/output mong đợi trong một bảng rồi duyệt một vòng lặp.
func TestIntMinTableDriven(t *testing.T) {
	var tests = []struct {
		a, b int
		want int
	}{
		{0, 1, 0},
		{1, 0, 0},
		{2, -2, -2},
		{0, -1, -1},
		{-1, 0, -1},
	}

	for _, tt := range tests {
		// t.Run tạo "subtest" — mỗi dòng bảng hiện riêng khi chạy -v,
		// và có thể chạy riêng: go test -run 'TestIntMinTableDriven/2,-2'.
		testname := fmt.Sprintf("%d,%d", tt.a, tt.b)
		t.Run(testname, func(t *testing.T) {
			ans := IntMin(tt.a, tt.b)
			if ans != tt.want {
				t.Errorf("got %d, want %d", ans, tt.want)
			}
		})
	}
	// TIP: từ Go 1.22 biến vòng lặp `tt` là biến mới mỗi vòng → không còn
	// cần `tt := tt` trước t.Run (kể cả khi subtest gọi t.Parallel()).
}

/* ======================= 3. Bảng có tên + so sánh lỗi rõ ràng ======================= */

// Mở rộng: đặt tên cho từng case, thông báo lỗi dạng "got X, want Y" kèm input.
func TestJoin(t *testing.T) {
	tests := []struct {
		name  string
		parts []string
		want  string
	}{
		{name: "empty", parts: nil, want: ""},
		{name: "one", parts: []string{"a"}, want: "a"},
		{name: "many", parts: []string{"a", "b", "c"}, want: "a,b,c"},
		{name: "unicode", parts: []string{"xin", "chào"}, want: "xin,chào"},
	}
	// Test cả hai cài đặt bằng cùng một bảng — tái sử dụng bảng là ưu điểm lớn.
	impls := map[string]func([]string) string{"plus": JoinPlus, "builder": JoinBuilder}
	for implName, join := range impls {
		for _, tt := range tests {
			t.Run(implName+"/"+tt.name, func(t *testing.T) {
				if got := join(tt.parts); got != tt.want {
					t.Errorf("%s(%q) = %q, want %q", implName, tt.parts, got, tt.want)
				}
			})
		}
	}
}

/* ======================= 4. Benchmark (bản gốc, Go 1.24 b.Loop) ======================= */

// Benchmark có tên bắt đầu bằng Benchmark và nhận *testing.B.
// Code chuẩn bị (setup) đặt TRƯỚC vòng lặp — không bị tính giờ.
func BenchmarkIntMin(b *testing.B) {
	for b.Loop() {
		// Runner tự chạy thân vòng lặp nhiều lần để ước lượng thời gian
		// của một lần chạy.
		IntMin(1, 2)
	}
	// b.Loop (Go 1.24) so với kiểu cũ `for i := 0; i < b.N; i++`:
	//   - tự reset timer ở lần gọi đầu → không cần b.ResetTimer() sau setup;
	//   - giữ "sống" kết quả lời gọi trong vòng lặp → compiler không tối ưu bỏ
	//     được (kiểu cũ phải gán vào biến toàn cục `sink`);
	//   - hàm benchmark chỉ chạy MỘT lần (setup không bị lặp lại nhiều lần).
}

// Sub-benchmark với b.Run: so sánh hai cài đặt ở nhiều kích thước input.
func BenchmarkJoin(b *testing.B) {
	for _, size := range []int{10, 100, 1000} {
		parts := make([]string, size) // setup: không bị tính giờ
		for i := range parts {
			parts[i] = strconv.Itoa(i)
		}
		b.Run("plus-"+strconv.Itoa(size), func(b *testing.B) {
			b.ReportAllocs() // in B/op, allocs/op dù không có -benchmem
			for b.Loop() {
				JoinPlus(parts)
			}
		})
		b.Run("builder-"+strconv.Itoa(size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				JoinBuilder(parts)
			}
		})
	}
}

// Kiểu cũ (trước Go 1.24) — vẫn gặp nhiều trong code hiện có.
func BenchmarkStringsJoinOldStyle(b *testing.B) {
	parts := []string{"a", "b", "c", "d"}
	b.ResetTimer() // bỏ thời gian setup ở trên
	for i := 0; i < b.N; i++ {
		_ = strings.Join(parts, ",")
	}
	// GOTCHA: với kiểu b.N, compiler có thể loại bỏ lời gọi không dùng kết quả
	// → benchmark đo ra ~0ns vô nghĩa. b.Loop giải quyết vấn đề này.
}

/* ======================= 5. Fatal vs Error, Skip, Log ======================= */

func TestHelpersDemo(t *testing.T) {
	if testing.Short() {
		// go test -short: bỏ qua test chậm/tích hợp.
		t.Skip("bỏ qua ở chế độ -short")
	}
	t.Log("t.Log chỉ hiện khi test fail hoặc chạy với -v")
	got := JoinBuilder([]string{"x"})
	if got == "" {
		t.Fatal("rỗng — dừng luôn vì các kiểm tra sau vô nghĩa")
	}
	if got != "x" {
		t.Errorf("got %q, want %q", got, "x")
	}
}
