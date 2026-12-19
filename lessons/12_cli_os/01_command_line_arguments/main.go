// Bài 12.01 — Command-Line Arguments (tham số dòng lệnh)
// Nguồn: https://gobyexample.com/command-line-arguments (mở rộng thêm)
// Chạy:  go run ./lessons/12_cli_os/01_command_line_arguments
// Hoặc:  go run ./lessons/12_cli_os/01_command_line_arguments a b c d
// Build: go build -o cliargs ./lessons/12_cli_os/01_command_line_arguments && ./cliargs a b c d
//
// Mục tiêu:
//   - Truy cập tham số thô qua os.Args; phân biệt os.Args[0] (tên chương trình) và os.Args[1:].
//   - Tránh panic index out of range khi thiếu tham số.
//   - Hiểu shell xử lý quote/glob TRƯỚC khi Go nhận tham số; tách logic khỏi os.Args để test.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

// sampleArgs dùng khi chạy KHÔNG có tham số, để bài học vẫn minh hoạ được đầy đủ.
var sampleArgs = []string{"a", "b", "c", "d"}

// run nhận args như tham số (không đọc os.Args trực tiếp) => test được dễ dàng.
func run(prog string, args []string) {
	/* ======================= 1. os.Args (bản gốc) ======================= */
	fmt.Println("==== 1. os.Args ====")
	argsWithProg := append([]string{prog}, args...) // giống os.Args
	argsWithoutProg := args                         // giống os.Args[1:]

	// os.Args[0] là đường dẫn tới binary. Với `go run`, đó là file tạm trong
	// thư mục build cache, nên ta chỉ in Base cho gọn.
	fmt.Println(filepath.Base(argsWithProg[0]), argsWithProg[1:]) // Output (ví dụ): 01_command_line_arguments [a b c d]
	fmt.Println(argsWithoutProg)                                  // Output: [a b c d]

	// Lấy từng tham số theo chỉ số. Bản gốc dùng os.Args[3] (tức args[2]).
	// GOTCHA: truy cập trực tiếp sẽ PANIC nếu người dùng truyền ít tham số => luôn kiểm tra len.
	if len(argsWithProg) > 3 {
		arg := argsWithProg[3]
		fmt.Println(arg) // Output: c
	} else {
		fmt.Println("cần ít nhất 3 tham số để in os.Args[3]")
	}

	/* ======================= 2. Chuyển kiểu tham số ======================= */
	fmt.Println("==== 2. Chuyển kiểu ====")
	// Mọi tham số đều là string; tự parse bằng strconv và báo lỗi rõ ràng.
	for i, a := range args {
		if n, err := strconv.Atoi(a); err == nil {
			fmt.Printf("args[%d]=%q là số %d\n", i, a, n)
		} else {
			fmt.Printf("args[%d]=%q không phải số\n", i, a)
		}
	}
	// Output (với sampleArgs):
	// args[0]="a" không phải số
	// args[1]="b" không phải số
	// args[2]="c" không phải số
	// args[3]="d" không phải số

	/* ======================= 3. Shell xử lý trước Go ======================= */
	fmt.Println("==== 3. Shell & quoting ====")
	// Những gì Go nhận được đã qua shell xử lý:
	//   ./app "hello world"  => args = ["hello world"]        (1 tham số)
	//   ./app hello world    => args = ["hello", "world"]      (2 tham số)
	//   ./app *.go           => shell mở rộng glob thành danh sách file
	//   ./app $HOME          => shell thay biến môi trường
	//   ./app -- -x          => Go vẫn nhận "--" (chỉ package flag hiểu ý nghĩa của nó)
	// TIP: tham số thô phù hợp CLI rất đơn giản; có tuỳ chọn (-v, --port=8080) thì dùng
	// package flag (bài 02) hoặc subcommand (bài 03).
	fmt.Println("số tham số:", len(args)) // Output (với sampleArgs): số tham số: 4
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Println("(không có tham số => dùng tham số mẫu", sampleArgs, ")")
		fmt.Println("Thử: go run ./lessons/12_cli_os/01_command_line_arguments a b c d")
		args = sampleArgs
	}
	run(os.Args[0], args)
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Chạy với `"hello world" x` và quan sát số tham số.
//   2. Viết chương trình `sum` cộng mọi tham số là số, bỏ qua (và cảnh báo) tham số không hợp lệ.
//   3. Build ra binary rồi chạy bằng đường dẫn khác nhau — os.Args[0] thay đổi thế nào?
