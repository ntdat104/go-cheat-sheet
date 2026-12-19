// Bài 12.03 — Command-Line Subcommands (lệnh con)
// Nguồn: https://gobyexample.com/command-line-subcommands (mở rộng thêm)
// Chạy:  go run ./lessons/12_cli_os/03_command_line_subcommands
// Hoặc:  go run ./lessons/12_cli_os/03_command_line_subcommands foo -enable -name=joe a1 a2
// Build: go build -o sub ./lessons/12_cli_os/03_command_line_subcommands && ./sub bar -level 8 a1
//
// Mục tiêu:
//   - Tạo subcommand kiểu `git commit`, `go build` bằng flag.NewFlagSet riêng cho mỗi lệnh.
//   - Điều hướng theo os.Args[1], parse phần còn lại os.Args[2:].
//   - Thiết kế CLI test được: hàm run(args, stdout, stderr) int trả exit code.
//   - Mở rộng: bảng lệnh (command table), lệnh help, ContinueOnError vs ExitOnError.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

// command mô tả một subcommand trong "bảng lệnh".
type command struct {
	summary string
	// run nhận args SAU tên lệnh; trả exit code.
	run func(args []string, stdout, stderr io.Writer) int
}

// commands là bảng lệnh: thêm lệnh mới chỉ cần thêm một entry, không phải sửa switch.
// (Khởi tạo trong init để tránh vòng tham chiếu: lệnh help cần đọc chính bảng này.)
var commands map[string]command

func init() {
	commands = map[string]command{
		"foo":  {"demo cờ -enable, -name (bản gốc)", runFoo},
		"bar":  {"demo cờ -level (bản gốc)", runBar},
		"help": {"in danh sách lệnh", runHelp},
	}
}

func runFoo(args []string, stdout, stderr io.Writer) int {
	// Mỗi subcommand có FlagSet riêng với bộ cờ riêng.
	// Bản gốc dùng flag.ExitOnError; ở đây dùng ContinueOnError để hàm trả exit code
	// (test được, và không os.Exit giữa chừng làm bỏ qua defer).
	fooCmd := flag.NewFlagSet("foo", flag.ContinueOnError)
	fooCmd.SetOutput(stderr)
	fooEnable := fooCmd.Bool("enable", false, "enable")
	fooName := fooCmd.String("name", "", "name")
	if err := fooCmd.Parse(args); err != nil {
		return 2
	}
	fmt.Fprintln(stdout, "subcommand 'foo'")
	fmt.Fprintln(stdout, "  enable:", *fooEnable)
	fmt.Fprintln(stdout, "  name:", *fooName)
	fmt.Fprintln(stdout, "  tail:", fooCmd.Args())
	return 0
}

func runBar(args []string, stdout, stderr io.Writer) int {
	barCmd := flag.NewFlagSet("bar", flag.ContinueOnError)
	barCmd.SetOutput(stderr)
	barLevel := barCmd.Int("level", 0, "level")
	if err := barCmd.Parse(args); err != nil {
		return 2
	}
	fmt.Fprintln(stdout, "subcommand 'bar'")
	fmt.Fprintln(stdout, "  level:", *barLevel)
	fmt.Fprintln(stdout, "  tail:", barCmd.Args())
	return 0
}

func runHelp(_ []string, stdout, _ io.Writer) int {
	names := make([]string, 0, len(commands))
	for n := range commands {
		names = append(names, n)
	}
	sort.Strings(names) // map không có thứ tự => sắp xếp để output ổn định
	fmt.Fprintln(stdout, "Các lệnh:")
	for _, n := range names {
		fmt.Fprintf(stdout, "  %-5s %s\n", n, commands[n].summary)
	}
	return 0
}

// run là "main thật": nhận args (không gồm tên chương trình), trả exit code.
func run(args []string, stdout, stderr io.Writer) int {
	// Subcommand phải là tham số đầu tiên.
	if len(args) < 1 {
		fmt.Fprintln(stderr, "expected 'foo' or 'bar' subcommands")
		return 1
	}
	cmd, ok := commands[args[0]]
	if !ok {
		fmt.Fprintf(stderr, "unknown subcommand %q; expected 'foo' or 'bar' subcommands\n", args[0])
		return 1
	}
	return cmd.run(args[1:], stdout, stderr)
}

func main() {
	if len(os.Args) > 1 {
		// Chạy với tham số thật: exit code của chương trình = exit code của run.
		os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
	}

	fmt.Println("(không có tham số => chạy các kịch bản mẫu như trong gobyexample)")
	scenarios := [][]string{
		{"foo", "-enable", "-name=joe", "a1", "a2"},
		{"bar", "-level", "8", "a1"},
		{"bar", "-enable", "a1"}, // cờ của foo truyền cho bar => lỗi
		{"baz"},
		{},
		{"help"},
	}
	for i, sc := range scenarios {
		fmt.Printf("==== %d. $ sub %s ====\n", i+1, strings.Join(sc, " "))
		// Gom stderr vào stdout để output hiển thị theo đúng thứ tự.
		code := run(sc, os.Stdout, os.Stdout)
		fmt.Println("exit code:", code)
	}
	// Output:
	// ==== 1. $ sub foo -enable -name=joe a1 a2 ====
	// subcommand 'foo'
	//   enable: true
	//   name: joe
	//   tail: [a1 a2]
	// exit code: 0
	// ==== 2. $ sub bar -level 8 a1 ====
	// subcommand 'bar'
	//   level: 8
	//   tail: [a1]
	// exit code: 0
	// ==== 3. $ sub bar -enable a1 ====
	// flag provided but not defined: -enable
	// Usage of bar:
	//   -level int
	//     	level
	// exit code: 2
	// ==== 4. $ sub baz ====
	// unknown subcommand "baz"; expected 'foo' or 'bar' subcommands
	// exit code: 1
	// ==== 5. $ sub  ====
	// expected 'foo' or 'bar' subcommands
	// exit code: 1
	// ==== 6. $ sub help ====
	// Các lệnh:
	//   bar   demo cờ -level (bản gốc)
	//   foo   demo cờ -enable, -name (bản gốc)
	//   help  in danh sách lệnh
	// exit code: 0

	// TIP: Cờ toàn cục (vd -v) đặt TRƯỚC subcommand: parse bằng FlagSet gốc, rồi lấy
	//      fs.Arg(0) làm tên lệnh, fs.Args()[1:] làm args của lệnh — y như `go -C dir build`.
	// TIP: Lỗi ghi ra stderr, kết quả ghi stdout; exit code 0 = OK, 1 = lỗi, 2 = sai cú pháp.
	// GOTCHA: flag.ExitOnError gọi os.Exit(2) bên trong Parse — defer của bạn không chạy.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Thêm lệnh "version" in phiên bản và thêm vào bảng lệnh.
//   2. Thêm cờ toàn cục -v (verbose) đặt trước subcommand như gợi ý ở TIP.
//   3. Viết test cho run(): kiểm tra exit code và nội dung stdout của từng kịch bản.
