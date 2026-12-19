// Bài 14.02 — Kỹ thuật test nâng cao
// Nguồn: bổ sung
// Chạy:  go run ./lessons/14_testing/02_advanced_testing             (demo hàm + hướng dẫn)
//
//	go test -v ./lessons/14_testing/02_advanced_testing             (chạy test, example, fuzz seed)
//	go test -fuzz FuzzReverse -fuzztime 5s ./lessons/14_testing/02_advanced_testing
//	go test -run Golden ./lessons/14_testing/02_advanced_testing -update   (ghi lại golden file)
//
// Mục tiêu:
//   - t.Helper, t.Cleanup, t.TempDir, t.Setenv, t.Context, t.Parallel.
//   - Thư mục testdata/ và golden file (cờ -update).
//   - Example function có // Output: — vừa là tài liệu (go doc) vừa là test.
//   - Fuzzing (Go 1.18+): FuzzXxx, f.Add seed corpus, kiểm tra "tính chất".
//   - Test HTTP handler bằng httptest.NewRecorder; coverage (-cover), -race; testing/synctest.
//
// File trong thư mục:
//
//	textutil.go          — code được test (Reverse, Slugify, ParseConfig, HealthHandler)
//	advanced_test.go     — helper, cleanup, tempdir, parallel, golden, httptest, synctest
//	example_test.go      — Example functions
//	fuzz_test.go         — FuzzReverse, FuzzParseConfig
//	testdata/            — dữ liệu test + golden file (go build bỏ qua thư mục này)
package main

import (
	"fmt"
	"strings"
)

func main() {
	/* ======================= 1. Demo các hàm được test ======================= */
	fmt.Println("==== 1. Hàm được test ====")
	fmt.Println(Reverse("Xin chào"))         // Output: oàhc niX
	fmt.Println(Slugify("  Hello, World! ")) // Output: hello-world
	cfg, err := ParseConfig(strings.NewReader("name = api\nport = 9000\ntimeout = 2s"))
	fmt.Printf("%+v %v\n", cfg, err) // Output: {Name:api Port:9000 Timeout:2s} <nil>

	/* ======================= 2. Bản đồ kỹ thuật ======================= */
	fmt.Println("==== 2. Kỹ thuật & khi nào dùng ====")
	tips := [][2]string{
		{"t.Helper()", "lỗi báo đúng dòng của test gọi helper, không phải dòng trong helper"},
		{"t.Cleanup(fn)", "dọn dẹp sau test (chạy LIFO), kể cả khi test Fatal"},
		{"t.TempDir()", "thư mục tạm riêng cho test, tự xoá khi xong"},
		{"t.Setenv(k, v)", "đặt biến môi trường, tự khôi phục (không dùng chung với t.Parallel)"},
		{"t.Context()", "Go 1.24: ctx bị hủy ngay trước khi Cleanup chạy"},
		{"t.Parallel()", "chạy song song với các test Parallel khác (-parallel N)"},
		{"testdata/", "dữ liệu test; go tool bỏ qua khi build; đường dẫn tương đối tới package"},
		{"golden file", "so output với file mẫu; cập nhật bằng cờ -update"},
		{"ExampleXxx()", "tài liệu chạy được, so stdout với // Output:"},
		{"FuzzXxx(f)", "sinh input ngẫu nhiên tìm bug; `go test` thường chỉ chạy seed"},
		{"httptest", "NewRecorder test handler không cần mạng; NewServer cho client"},
		{"synctest", "Go 1.25: test code có time/goroutine với đồng hồ giả, chạy tức thì"},
	}
	for _, t := range tips {
		fmt.Printf("  %-16s %s\n", t[0], t[1])
	}

	/* ======================= 3. Lệnh coverage / race ======================= */
	fmt.Println("==== 3. Coverage & race ====")
	fmt.Println("  go test -cover ./...                         # % độ phủ từng package")
	fmt.Println("  go test -coverprofile=c.out ./... && go tool cover -html=c.out   # xem dòng nào chưa phủ")
	fmt.Println("  go test -race ./...                          # bật race detector (chậm hơn ~2-10x)")
	fmt.Println("  go test -fuzz=FuzzReverse -fuzztime=10s .    # fuzz thật (chỉ 1 package mỗi lần)")

	// GOTCHA: coverage 100% không có nghĩa là không có bug — nó chỉ nói dòng
	// đã CHẠY, không nói kết quả đã được KIỂM TRA.
	// TIP: input crash do fuzzer tìm ra được lưu vào testdata/fuzz/FuzzXxx/ —
	// hãy commit nó: từ đó nó thành regression test chạy mỗi lần `go test`.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Sửa Reverse thành đảo theo byte (dùng []byte) rồi chạy fuzz — fuzzer
//      sẽ tìm ra input làm hỏng tính chất Reverse(Reverse(s)) == s.
//   2. Thêm một dòng vào testdata/titles.txt, chạy test Golden với -update, xem diff.
//   3. Chạy go test -cover và thêm test cho nhánh chưa được phủ trong ParseConfig.
