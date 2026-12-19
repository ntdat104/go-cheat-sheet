// Bài 11.04 — Line Filters (bộ lọc dòng)
// Nguồn: https://gobyexample.com/line-filters (mở rộng thêm)
// Chạy:  go run ./lessons/11_files_io/04_line_filters
// Pipe:  printf 'hello\nfilter\n' | go run ./lessons/11_files_io/04_line_filters
//
// Mục tiêu:
//   - Hiểu "line filter": đọc stdin, xử lý từng dòng, ghi stdout (như grep, sed, tr).
//   - Bọc os.Stdin bằng bufio.Scanner, kiểm tra scanner.Err().
//   - Phát hiện stdin là pipe/file hay terminal bằng os.Stdin.Stat().
//   - Tách logic lọc thành hàm nhận io.Reader/io.Writer để test được.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// Bản gốc gobyexample đọc os.Stdin và được chạy như sau:
//
//	$ echo 'hello'   > /tmp/lines
//	$ echo 'filter' >> /tmp/lines
//	$ cat /tmp/lines | go run line-filters.go
//	HELLO
//	FILTER
//
// Repo này yêu cầu mọi bài chạy được mà KHÔNG chờ stdin. Vì vậy:
//   - Nếu stdin là pipe hoặc file chuyển hướng (`cmd | go run ...`, `go run ... < file`)
//     => đọc stdin thật như bản gốc.
//   - Nếu stdin là terminal (gõ tay) hoặc /dev/null => dùng dữ liệu mẫu từ strings.Reader.
const sampleInput = `hello
filter
xin chào gopher
`

// upperFilter là "trái tim" của line filter: viết hoa từng dòng.
// Nó nhận io.Reader/io.Writer nên chạy được với os.Stdin, file, strings.Reader, bytes.Buffer...
func upperFilter(r io.Reader, w io.Writer) error {
	// Bọc Reader không buffer (os.Stdin) bằng Scanner: mỗi Scan() lấy 1 dòng
	// (token mặc định là dòng, đã bỏ '\n' và cả '\r' của Windows).
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		// Text() trả dòng hiện tại. GOTCHA: Bytes() trả slice trỏ vào buffer nội bộ,
		// bị ghi đè ở lần Scan sau — muốn giữ lại thì phải copy.
		ucl := strings.ToUpper(scanner.Text())
		if _, err := fmt.Fprintln(w, ucl); err != nil {
			return err
		}
	}
	// EOF không bị coi là lỗi; Err() chỉ khác nil với lỗi thật (hoặc dòng quá dài).
	return scanner.Err()
}

// stdinHasData báo stdin có phải là pipe/file chuyển hướng hay không.
func stdinHasData() bool {
	fi, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	// ModeCharDevice bật khi stdin là terminal (tty) hoặc /dev/null.
	// Pipe => ModeNamedPipe; `< file` => file thường. Cả hai đều không có ModeCharDevice.
	return fi.Mode()&os.ModeCharDevice == 0
}

// grepFilter: in các dòng chứa pattern, kèm số dòng — giống `grep -n`.
func grepFilter(r io.Reader, w io.Writer, pattern string) error {
	sc := bufio.NewScanner(r)
	for n := 1; sc.Scan(); n++ {
		if strings.Contains(sc.Text(), pattern) {
			fmt.Fprintf(w, "%d:%s\n", n, sc.Text())
		}
	}
	return sc.Err()
}

// uniqFilter: bỏ các dòng trùng LIÊN TIẾP — giống `uniq`.
func uniqFilter(r io.Reader, w io.Writer) error {
	sc := bufio.NewScanner(r)
	prev, first := "", true
	for sc.Scan() {
		line := sc.Text()
		if first || line != prev {
			fmt.Fprintln(w, line)
		}
		prev, first = line, false
	}
	return sc.Err()
}

func main() {
	/* ======================= 1. Line filter viết hoa (bản gốc) ======================= */
	fmt.Println("==== 1. Viết hoa từng dòng ====")
	var in io.Reader
	if stdinHasData() {
		fmt.Println("(đọc từ stdin thật)")
		in = os.Stdin
	} else {
		fmt.Println("(stdin là terminal => dùng dữ liệu mẫu)")
		in = strings.NewReader(sampleInput)
	}
	// Ghi qua bufio.Writer: với output lớn, giảm hàng nghìn syscall write.
	out := bufio.NewWriter(os.Stdout)
	if err := upperFilter(in, out); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1) // filter thật thường thoát với mã khác 0 khi lỗi
	}
	out.Flush()
	// Output (với dữ liệu mẫu):
	// HELLO
	// FILTER
	// XIN CHÀO GOPHER

	/* ======================= 2. Các filter khác cùng khuôn mẫu ======================= */
	fmt.Println("==== 2. grep -n ====")
	logs := "INFO start\nERROR disk full\nINFO retry\nERROR timeout\n"
	_ = grepFilter(strings.NewReader(logs), os.Stdout, "ERROR")
	// Output:
	// 2:ERROR disk full
	// 4:ERROR timeout

	fmt.Println("==== 3. uniq ====")
	_ = uniqFilter(strings.NewReader("a\na\nb\nb\nb\na\n"), os.Stdout)
	// Output:
	// a
	// b
	// a

	/* ======================= 4. Ghi chú thực tế ======================= */
	fmt.Println("==== 4. Ghi chú ====")
	// TIP: Thông báo lỗi/tiến độ ghi ra os.Stderr để không lẫn vào dữ liệu stdout,
	//      nhờ đó `myfilter < in.txt > out.txt` vẫn cho file out sạch.
	// TIP: Dùng `go build -o upper ./lessons/11_files_io/04_line_filters` rồi
	//      `cat file | ./upper | sort` — filter Go ghép được với mọi công cụ Unix.
	// GOTCHA: Scanner giới hạn dòng 64KB. Log JSON 1 dòng dài => sc.Buffer(...) để nới.
	// GOTCHA: Đọc stdin trong khi stdin là terminal sẽ CHẶN chờ người gõ (Ctrl+D để EOF).
	fmt.Println("stdin là pipe/file?", stdinHasData()) // Output (ví dụ): stdin là pipe/file? false
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Chạy: printf 'b\na\nb\n' | go run ./lessons/11_files_io/04_line_filters
//   2. Viết filter đánh số dòng (giống `nl`) và filter đảo ngược từng dòng (`rev`).
//   3. Thêm cờ -i cho grepFilter để so khớp không phân biệt hoa thường.
