// Bài 15.01 — Packages & Modules
// Nguồn: bổ sung
// Chạy:  go run ./lessons/15_mastery/01_packages_and_modules
//
// Mục tiêu:
//   - Hiểu package, quy tắc exported (Viết Hoa) / unexported (viết thường).
//   - Biết thư mục internal/ giới hạn ai được import.
//   - Nắm thứ tự khởi tạo: package được import → biến package → init() → main().
//   - Thuộc các lệnh module: go mod init/tidy, go get, go.sum, go work.
package main

import (
	"fmt"
	"strings"

	// Import path = module path (trong go.mod) + đường dẫn thư mục.
	// Module của repo là "go-cheat-sheet" nên:
	"go-cheat-sheet/lessons/15_mastery/01_packages_and_modules/internal/geometry"
	// Có thể đặt alias khi trùng tên hoặc tên quá dài:
	//   geo "go-cheat-sheet/.../internal/geometry"
	// Blank import `_ "pkg"` chỉ để chạy init() của pkg (vd: driver database,
	// image/png đăng ký decoder).
)

// Biến package của main cũng khởi tạo trước init() của main,
// nhưng SAU khi toàn bộ package được import đã khởi tạo xong.
var mainVar = recordMain("main: var mainVar")

var mainOrder []string

func recordMain(s string) string {
	mainOrder = append(mainOrder, s)
	return s
}

func init() {
	mainOrder = append(mainOrder, "main: init()")
}

func main() {
	/* ======================= 1. Package & exported identifiers ======================= */
	fmt.Println("==== 1. Package & exported identifiers ====")
	r := geometry.NewRect(3, 4, "khung ảnh")
	fmt.Println(r.Width, r.Height, r.Label()) // Output: 3 4 khung ảnh
	fmt.Println(r.Area(), r.Perimeter())      // Output: 12 14
	// r.label            // lỗi compile: r.label undefined (cannot refer to unexported field)
	// geometry.round(1)  // lỗi compile: undefined: geometry.round

	var shapes = []geometry.Shape{r, geometry.Circle{Radius: 1}}
	for _, s := range shapes {
		fmt.Printf("%T area=%.2f\n", s, s.Area())
	}
	// Output:
	// geometry.Rect area=12.00
	// geometry.Circle area=3.14

	// GOTCHA: struct literal không key `geometry.Rect{3, 4, "x"}` từ package khác
	// sẽ lỗi vì có field unexported. Luôn dùng keyed literal hoặc constructor.
	r2 := geometry.Rect{Width: 1, Height: 2} // label = "" (zero value)
	fmt.Printf("%q\n", r2.Label())           // Output: ""

	/* ======================= 2. Thứ tự khởi tạo ======================= */
	fmt.Println("==== 2. Thứ tự khởi tạo ====")
	// Quy tắc:
	//   1. Các package được import khởi tạo trước (theo đồ thị phụ thuộc, mỗi package
	//      chỉ khởi tạo MỘT lần dù được import nhiều nơi).
	//   2. Trong một package: biến package (theo thứ tự phụ thuộc) → các hàm init()
	//      (theo thứ tự file truyền cho compiler — thường là alphabet — và thứ tự
	//      xuất hiện trong file).
	//   3. Cuối cùng main.main().
	for _, s := range geometry.InitOrder {
		fmt.Println(s)
	}
	for _, s := range mainOrder {
		fmt.Println(s)
	}
	// Output:
	// geometry: var a
	// geometry: var b (phụ thuộc a)
	// geometry: init() #1 (a=1, b=2)
	// geometry: init() #2
	// main: var mainVar
	// main: init()
	_ = mainVar

	// TIP: hạn chế init(). Nó chạy ngầm, khó test, khó xử lý lỗi. Ưu tiên
	// khởi tạo tường minh trong main hoặc constructor. init() hợp lý cho việc
	// đăng ký (registry) hoặc tính bảng tra cứu tĩnh.

	/* ======================= 3. internal/ ======================= */
	fmt.Println("==== 3. internal/ ====")
	// Quy tắc: package ở ".../a/internal/x" chỉ được import bởi code nằm trong ".../a/".
	// Ở đây "a" = lessons/15_mastery/01_packages_and_modules nên main.go này import được,
	// còn lessons/15_mastery/02_reflection thì KHÔNG.
	fmt.Println("internal giúp tách code mà không cam kết public API")
	// Output: internal giúp tách code mà không cam kết public API

	/* ======================= 4. Bố cục project phổ biến ======================= */
	fmt.Println("==== 4. Bố cục project phổ biến ====")
	layout := []string{
		"myapp/",
		"├── go.mod            module github.com/me/myapp",
		"├── go.sum            checksum của dependency (commit vào git!)",
		"├── cmd/myapp/main.go package main — điểm vào",
		"├── internal/store/   code riêng, không ai bên ngoài import được",
		"└── pkg/ hoặc api/    (tuỳ chọn) code cho phép bên ngoài dùng",
	}
	fmt.Println(strings.Join(layout, "\n"))
	// TIP: Đừng bắt chước "golang-standards/project-layout" một cách máy móc.
	// Project nhỏ: một package ở root là đủ. Tên package ngắn, chữ thường,
	// không gạch dưới, không số nhiều: `user` chứ không `users`, `utils`, `common`.

	/* ======================= 5. Lệnh module (tham khảo) ======================= */
	fmt.Println("==== 5. Lệnh module ====")
	cmds := [][2]string{
		{"go mod init github.com/me/app", "tạo go.mod (module path + phiên bản go)"},
		{"go get example.com/pkg@v1.2.3", "thêm/nâng/hạ dependency (ghi vào go.mod)"},
		{"go get example.com/pkg@none", "gỡ dependency"},
		{"go get -u ./...", "nâng mọi dependency lên minor/patch mới nhất"},
		{"go get -tool golang.org/x/tools/cmd/stringer", "Go 1.24+: khai báo tool trong go.mod"},
		{"go mod tidy", "thêm thứ thiếu, xoá thứ thừa trong go.mod/go.sum"},
		{"go mod download", "tải dependency vào module cache"},
		{"go mod why -m example.com/pkg", "vì sao module này được cần tới"},
		{"go mod graph", "in đồ thị phụ thuộc"},
		{"go mod vendor", "copy dependency vào ./vendor"},
		{"go list -m all", "liệt kê toàn bộ module trong build"},
		{"go work init ./a ./b", "workspace: phát triển nhiều module cùng lúc (go.work)"},
		{"go work use ./c", "thêm module vào workspace"},
	}
	for _, c := range cmds {
		fmt.Printf("  %-46s # %s\n", c[0], c[1])
	}

	// Ghi chú quan trọng:
	//   - go.mod: `module`, `go 1.25.0` (phiên bản ngôn ngữ tối thiểu), `toolchain`,
	//     `require`, `replace` (trỏ dependency sang thư mục local / fork), `exclude`,
	//     `retract` (tác giả rút lại version lỗi), `tool` (Go 1.24+).
	//   - go.sum: hash của từng version module → đảm bảo build tái lập & chống giả mạo.
	//     Luôn commit cả go.mod và go.sum. KHÔNG sửa go.sum bằng tay.
	//   - Semantic import versioning: từ v2 trở lên, module path phải có hậu tố /v2:
	//     `module github.com/me/lib/v2` và import "github.com/me/lib/v2/x".
	//   - Minimal Version Selection (MVS): Go chọn version THẤP NHẤT thỏa mọi yêu cầu,
	//     không tự lấy "latest" → build ổn định.
	//   - GOPROXY (mặc định proxy.golang.org), GOPRIVATE=github.com/mycorp/* cho repo nội bộ,
	//     GOFLAGS=-mod=mod|vendor|readonly.
	//   - go.work KHÔNG nên commit cho thư viện (chỉ dùng phát triển local);
	//     dùng `GOWORK=off` để tắt tạm.
	// GOTCHA: `replace` trong go.mod của dependency bị BỎ QUA — chỉ go.mod của
	// main module mới có hiệu lực.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Thêm file internal/geometry/z_extra.go có hàm init() in ra gì đó, đoán xem nó
//      chạy trước hay sau init() #2.
//   2. Tạo thư mục lessons/15_mastery/02_reflection/tmp/main.go và thử import
//      package geometry ở trên — đọc lỗi compiler về internal.
//   3. Chạy `go doc ./lessons/15_mastery/01_packages_and_modules/internal/geometry`
//      và `go list -deps ./lessons/15_mastery/01_packages_and_modules`.
