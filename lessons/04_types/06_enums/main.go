// Bài 04.06 — Enums (kiểu liệt kê)
// Nguồn: https://gobyexample.com/enums (mở rộng thêm)
// Chạy:  go run ./lessons/04_types/06_enums
//
// Mục tiêu:
//   - Mô phỏng enum bằng named type + const + iota.
//   - Implement fmt.Stringer để in tên enum; biết công cụ `stringer`.
//   - Các mẫu iota nâng cao: bỏ qua 0, bit flags, biểu thức.
//   - Validate giá trị enum, parse từ string, hiểu giới hạn type safety của Go.
package main

import (
	"fmt"
	"strings"
)

// ServerState có kiểu nền (underlying type) là int.
type ServerState int

// iota bắt đầu từ 0 trong mỗi khối const và tăng 1 cho mỗi dòng.
const (
	StateIdle      ServerState = iota // 0
	StateConnected                    // 1
	StateError                        // 2
	StateRetrying                     // 3
)

// stateName ánh xạ giá trị -> tên. Với nhiều giá trị hãy dùng công cụ stringer:
//
//	//go:generate stringer -type=ServerState
//
// (golang.org/x/tools/cmd/stringer — sinh code String() tự động).
var stateName = map[ServerState]string{
	StateIdle:      "idle",
	StateConnected: "connected",
	StateError:     "error",
	StateRetrying:  "retrying",
}

// String implement fmt.Stringer => fmt.Println(state) in ra tên thay vì số.
func (ss ServerState) String() string {
	if name, ok := stateName[ss]; ok {
		return name
	}
	// TIP: luôn có nhánh dự phòng cho giá trị lạ, đừng trả về chuỗi rỗng.
	return fmt.Sprintf("ServerState(%d)", int(ss))
}

// transition mô phỏng máy trạng thái (state machine) của server.
func transition(s ServerState) ServerState {
	switch s {
	case StateIdle:
		return StateConnected
	case StateConnected, StateRetrying:
		// Giả sử kiểm tra vài điều kiện ở đây...
		return StateIdle
	case StateError:
		return StateError
	default:
		panic(fmt.Errorf("unknown state: %s", s))
	}
}

/* ---------- Bỏ qua giá trị 0 ---------- */

// Color bắt đầu từ 1 để zero value (0) mang nghĩa "chưa đặt" — phát hiện quên khởi tạo.
type Color int

const (
	ColorUnknown Color = iota // 0 = chưa xác định
	ColorRed
	ColorGreen
	ColorBlue
)

var colorNames = [...]string{"unknown", "red", "green", "blue"}

func (c Color) String() string {
	if c < 0 || int(c) >= len(colorNames) {
		return "invalid"
	}
	return colorNames[c]
}

// IsValid kiểm tra enum hợp lệ — cần vì Go cho phép Color(99).
func (c Color) IsValid() bool { return c > ColorUnknown && c <= ColorBlue }

// ParseColor chuyển string -> enum (hay cần khi đọc config/JSON/CLI flag).
func ParseColor(s string) (Color, error) {
	for i, n := range colorNames {
		if i > 0 && strings.EqualFold(n, s) {
			return Color(i), nil
		}
	}
	return ColorUnknown, fmt.Errorf("invalid color %q", s)
}

/* ---------- Bit flags ---------- */

// Permission dùng iota với dịch bit: mỗi hằng là một bit riêng => kết hợp bằng |.
type Permission uint8

const (
	PermRead  Permission = 1 << iota // 1
	PermWrite                        // 2
	PermExec                         // 4
)

func (p Permission) Has(flag Permission) bool { return p&flag != 0 }

func (p Permission) String() string {
	var b strings.Builder
	for _, x := range []struct {
		f Permission
		c byte
	}{{PermRead, 'r'}, {PermWrite, 'w'}, {PermExec, 'x'}} {
		if p.Has(x.f) {
			b.WriteByte(x.c)
		} else {
			b.WriteByte('-')
		}
	}
	return b.String()
}

/* ---------- iota với biểu thức ---------- */

type ByteSize float64

const (
	_           = iota // bỏ qua 0 bằng blank identifier
	KB ByteSize = 1 << (10 * iota)
	MB
	GB
)

func main() {
	/* ======================= 1. Enum cơ bản ======================= */
	fmt.Println("==== 1. Enum cơ bản ====")
	ns := transition(StateIdle)
	fmt.Println(ns) // Output: connected

	ns2 := transition(ns)
	fmt.Println(ns2) // Output: idle

	fmt.Printf("%d %v %s\n", StateError, StateError, StateError) // Output: 2 error error

	// Type safety ở mức nào?
	// var i int = 2; transition(i)   // compile error: cannot use i (int) as ServerState
	// Nhưng HẰNG SỐ không kiểu thì được chấp nhận:
	fmt.Println(transition(3)) // Output: idle  (3 là untyped constant => ngầm thành ServerState)
	// GOTCHA: Go enum KHÔNG "đóng": ServerState(99) hợp lệ về kiểu. Cần validate thủ công.
	fmt.Println(ServerState(99)) // Output: ServerState(99)

	/* ======================= 2. Zero value "unknown" + validate + parse ======================= */
	fmt.Println("==== 2. Zero value \"unknown\" + validate + parse ====")
	var c Color                 // quên gán
	fmt.Println(c, c.IsValid()) // Output: unknown false
	c, err := ParseColor("GREEN")
	fmt.Println(c, err) // Output: green <nil>
	_, err = ParseColor("purple")
	fmt.Println(err)       // Output: invalid color "purple"
	fmt.Println(Color(42)) // Output: invalid

	/* ======================= 3. Bit flags ======================= */
	fmt.Println("==== 3. Bit flags ====")
	perm := PermRead | PermWrite
	fmt.Println(perm, perm.Has(PermExec)) // Output: rw- false
	perm |= PermExec                      // bật bit
	fmt.Println(perm)                     // Output: rwx
	perm &^= PermWrite                    // tắt bit (toán tử AND NOT)
	fmt.Println(perm, uint8(perm))        // Output: r-x 5

	/* ======================= 4. iota với biểu thức ======================= */
	fmt.Println("==== 4. iota với biểu thức ====")
	fmt.Println(KB, MB, GB) // Output: 1024 1.048576e+06 1.073741824e+09

	// GOTCHA: thêm hằng vào GIỮA khối iota sẽ đổi giá trị các hằng phía sau. Nếu giá trị
	// được lưu DB hoặc gửi qua mạng, hãy gán số tường minh hoặc chỉ thêm vào CUỐI.
	// TIP: switch trên enum nên có `default` (hoặc dùng linter `exhaustive`) để bắt giá trị mới.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Thêm StateStopped vào ServerState và cập nhật String/transition.
//   2. Implement MarshalText/UnmarshalText cho Color để JSON dùng tên thay vì số.
//   3. Thêm PermAdmin = PermRead|PermWrite|PermExec ngoài khối iota và in ra.
