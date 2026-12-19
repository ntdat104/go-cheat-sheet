// Bài 11.01 — io.Reader & io.Writer
// Nguồn: bổ sung (nền tảng cho mọi bài I/O phía sau)
// Chạy:  go run ./lessons/11_files_io/01_io_reader_writer
//
// Mục tiêu:
//   - Hiểu io.Reader / io.Writer là "trái tim" của I/O trong Go: file, mạng, nén,
//     mã hoá, HTTP body... đều nói chung một ngôn ngữ 2 method này.
//   - Đọc đúng hợp đồng (contract) của Read: xử lý n byte TRƯỚC khi xét err.
//   - Thành thạo bộ "lắp ghép": io.Copy, io.MultiWriter, io.TeeReader,
//     io.LimitReader, io.MultiReader, io.SectionReader, io.Pipe.
//   - Dùng bufio.Reader/Writer/Scanner và bytes.Buffer.
//   - Tự viết Reader/Writer tuỳ biến (decorator pattern).
package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"
)

// Hai interface quan trọng nhất của thư viện chuẩn (định nghĩa trong package io):
//
//	type Reader interface { Read(p []byte) (n int, err error) }
//	type Writer interface { Write(p []byte) (n int, err error) }
//
// Hợp đồng của Read:
//   - Đọc TỐI ĐA len(p) byte vào p, trả về số byte n đã đọc (0 <= n <= len(p)).
//   - Có thể trả n > 0 VÀ err != nil cùng lúc (ví dụ n=3, err=io.EOF).
//     => Luôn xử lý p[:n] trước rồi mới xét err.
//   - Hết dữ liệu => err == io.EOF (không phải lỗi thật, là tín hiệu kết thúc).
//
// Hợp đồng của Write:
//   - Ghi toàn bộ p; nếu n < len(p) thì BẮT BUỘC trả err != nil.

/* ---------- Reader tuỳ biến: rot13Reader bọc một Reader khác ---------- */

// rot13Reader là một "decorator": nhận Reader bên trong, biến đổi dữ liệu khi đọc.
// Đây là cách gzip.NewReader, cipher.StreamReader... hoạt động.
type rot13Reader struct {
	r io.Reader
}

func (rr rot13Reader) Read(p []byte) (int, error) {
	n, err := rr.r.Read(p)
	for i := range p[:n] { // chỉ biến đổi phần đã đọc được
		p[i] = rot13(p[i])
	}
	return n, err
}

func rot13(b byte) byte {
	switch {
	case b >= 'a' && b <= 'z':
		return 'a' + (b-'a'+13)%26
	case b >= 'A' && b <= 'Z':
		return 'A' + (b-'A'+13)%26
	}
	return b
}

/* ---------- Writer tuỳ biến: countingWriter đếm byte ---------- */

type countingWriter struct {
	w     io.Writer
	count int64
}

func (cw *countingWriter) Write(p []byte) (int, error) {
	n, err := cw.w.Write(p)
	cw.count += int64(n)
	return n, err
}

/* ---------- Reader tự sinh dữ liệu: không cần nguồn bên dưới ---------- */

// alphabetReader trả lần lượt 'a'..'z' rồi io.EOF.
type alphabetReader struct{ next byte }

func (a *alphabetReader) Read(p []byte) (int, error) {
	if a.next == 0 {
		a.next = 'a'
	}
	n := 0
	for n < len(p) && a.next <= 'z' {
		p[n] = a.next
		a.next++
		n++
	}
	if a.next > 'z' {
		return n, io.EOF // trả cả n > 0 lẫn EOF: hợp lệ theo contract
	}
	return n, nil
}

func main() {
	/* ======================= 1. Vòng lặp Read thủ công ======================= */
	fmt.Println("==== 1. Vòng lặp Read thủ công ====")
	r := strings.NewReader("Hello, Reader!")
	buf := make([]byte, 4) // buffer nhỏ để thấy Read được gọi nhiều lần
	for {
		n, err := r.Read(buf)
		if n > 0 {
			fmt.Printf("n=%d %q\n", n, buf[:n])
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Println("lỗi:", err)
			break
		}
	}
	// Output:
	// n=4 "Hell"
	// n=4 "o, R"
	// n=4 "eade"
	// n=2 "r!"

	// GOTCHA: in buf thay vì buf[:n] sẽ lẫn rác của lần đọc trước.
	// GOTCHA: so sánh err == io.EOF chỉ đúng với EOF "trần"; nếu lỗi có thể bị
	// wrap thì dùng errors.Is(err, io.EOF).

	// Hầu như không ai viết vòng lặp trên bằng tay — dùng io.ReadAll:
	all, err := io.ReadAll(rot13Reader{strings.NewReader("Uryyb, Tbcure!")})
	fmt.Println(string(all), err) // Output: Hello, Gopher! <nil>
	// TIP: io.ReadAll coi EOF là "kết thúc bình thường", nên err == nil.

	/* ======================= 2. io.Copy — bơm từ Reader sang Writer ======================= */
	fmt.Println("==== 2. io.Copy ====")
	n, err := io.Copy(os.Stdout, strings.NewReader("copy thẳng ra stdout\n"))
	fmt.Println(n, err) // Output: 23 <nil>   (đếm byte, "ẳ" chiếm 3 byte)
	// io.Copy dùng buffer 32KB nội bộ: copy file 10GB cũng không tốn RAM.
	// TIP: nếu src có WriterTo hoặc dst có ReaderFrom (vd *os.File, *bytes.Buffer),
	// io.Copy tự dùng đường tắt nhanh hơn (có khi là sendfile/splice ở mức OS).

	// io.CopyN: copy đúng N byte.
	var dst bytes.Buffer
	_, _ = io.CopyN(&dst, &alphabetReader{}, 5)
	fmt.Println(dst.String()) // Output: abcde

	/* ======================= 3. bytes.Buffer — vừa Reader vừa Writer ======================= */
	fmt.Println("==== 3. bytes.Buffer ====")
	var b bytes.Buffer // zero value dùng được ngay
	b.WriteString("go ")
	b.Write([]byte("is "))
	fmt.Fprintf(&b, "%s", "fun")     // mọi hàm nhận io.Writer đều ghi được vào Buffer
	fmt.Println(b.String(), b.Len()) // Output: go is fun 9
	first := make([]byte, 3)
	_, _ = b.Read(first) // đọc thì dữ liệu bị "tiêu thụ" khỏi buffer
	fmt.Printf("%q còn lại %q\n", first, b.String())
	// Output: "go " còn lại "is fun"
	// GOTCHA: *bytes.Buffer mới implement io.Writer (method pointer receiver),
	// nên phải truyền &b chứ không phải b.
	// TIP: chỉ cần đọc từ []byte/string có sẵn? Dùng bytes.NewReader / strings.NewReader
	// (hỗ trợ Seek, ReadAt, không tiêu thụ dữ liệu gốc).

	/* ======================= 4. io.MultiWriter — ghi 1 lần, ra nhiều nơi ======================= */
	fmt.Println("==== 4. io.MultiWriter ====")
	var logBuf bytes.Buffer
	h := sha256.New() // hash.Hash cũng là io.Writer!
	cw := &countingWriter{w: io.Discard}
	mw := io.MultiWriter(&logBuf, h, cw)
	fmt.Fprint(mw, "payload")
	fmt.Println(logBuf.String(), cw.count)       // Output: payload 7
	fmt.Printf("sha256=%x...\n", h.Sum(nil)[:4]) // Output: sha256=239f59ed...
	// Ứng dụng: vừa ghi file vừa tính checksum vừa đếm tiến độ, chỉ trong 1 lần io.Copy.

	/* ======================= 5. io.TeeReader — đọc đến đâu, chép ra đến đó ======================= */
	fmt.Println("==== 5. io.TeeReader ====")
	var seen bytes.Buffer
	tee := io.TeeReader(strings.NewReader("body của request"), &seen)
	body, _ := io.ReadAll(tee)
	fmt.Println(len(body), seen.String()) // Output: 18 body của request
	// Ứng dụng: log lại HTTP body trong khi vẫn decode JSON từ nó.

	/* ======================= 6. LimitReader, MultiReader, SectionReader ======================= */
	fmt.Println("==== 6. Limit / Multi / Section ====")
	limited, _ := io.ReadAll(io.LimitReader(&alphabetReader{}, 3))
	fmt.Println(string(limited)) // Output: abc
	// TIP: luôn bọc input không tin cậy (upload, HTTP body) bằng LimitReader
	// trước khi io.ReadAll để tránh bị "nổ RAM" (DoS).

	multi := io.MultiReader(strings.NewReader("đầu-"), strings.NewReader("giữa-"), strings.NewReader("cuối"))
	joined, _ := io.ReadAll(multi)
	fmt.Println(string(joined)) // Output: đầu-giữa-cuối

	sec := io.NewSectionReader(strings.NewReader("0123456789"), 3, 4) // offset 3, dài 4
	part, _ := io.ReadAll(sec)
	fmt.Println(string(part)) // Output: 3456

	/* ======================= 7. bufio.Reader / bufio.Writer ======================= */
	fmt.Println("==== 7. bufio ====")
	br := bufio.NewReader(strings.NewReader("dòng 1\ndòng 2\nkhông có newline"))
	for {
		line, err := br.ReadString('\n') // trả về cả ký tự '\n'
		fmt.Printf("%q\n", line)
		if err != nil { // dòng cuối không có '\n' => line != "" VÀ err == io.EOF
			break
		}
	}
	// Output:
	// "dòng 1\n"
	// "dòng 2\n"
	// "không có newline"

	bw := bufio.NewWriter(os.Stdout)
	fmt.Fprintln(bw, "ghi vào buffer trước...")
	fmt.Fprintln(bw, "...rồi Flush một lần") // giảm số lần gọi syscall write
	if err := bw.Flush(); err != nil {       // GOTCHA: quên Flush => mất dữ liệu cuối
		fmt.Println("flush lỗi:", err)
	}
	// Output:
	// ghi vào buffer trước...
	// ...rồi Flush một lần

	/* ======================= 8. bufio.Scanner ======================= */
	fmt.Println("==== 8. bufio.Scanner ====")
	sc := bufio.NewScanner(strings.NewReader("một hai  ba\nbốn"))
	sc.Split(bufio.ScanWords) // mặc định là ScanLines; còn có ScanRunes, ScanBytes
	var words []string
	for sc.Scan() {
		words = append(words, sc.Text())
	}
	if err := sc.Err(); err != nil { // Scan() trả false cả khi EOF lẫn khi lỗi
		fmt.Println("lỗi:", err)
	}
	fmt.Println(len(words), words) // Output: 4 [một hai ba bốn]

	// GOTCHA: Scanner mặc định giới hạn 1 token <= 64KB (bufio.MaxScanTokenSize).
	// Dòng dài hơn => sc.Err() == bufio.ErrTooLong. Nới bằng sc.Buffer(...):
	long := strings.Repeat("x", 100_000)
	sc = bufio.NewScanner(strings.NewReader(long))
	sc.Scan()
	fmt.Println(errors.Is(sc.Err(), bufio.ErrTooLong)) // Output: true
	sc = bufio.NewScanner(strings.NewReader(long))
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20) // cho phép token tới 1MB
	sc.Scan()
	fmt.Println(len(sc.Text()), sc.Err()) // Output: 100000 <nil>

	// Split function tuỳ biến: tách theo dấu phẩy.
	sc = bufio.NewScanner(strings.NewReader("a,b,,c"))
	sc.Split(func(data []byte, atEOF bool) (advance int, token []byte, err error) {
		if i := bytes.IndexByte(data, ','); i >= 0 {
			return i + 1, data[:i], nil
		}
		if atEOF && len(data) > 0 {
			return len(data), data, nil
		}
		return 0, nil, nil // cần thêm dữ liệu
	})
	var fields []string
	for sc.Scan() {
		fields = append(fields, sc.Text())
	}
	fmt.Printf("%q\n", fields) // Output: ["a" "b" "" "c"]

	/* ======================= 9. io.Pipe — nối Writer với Reader đồng bộ ======================= */
	fmt.Println("==== 9. io.Pipe ====")
	pr, pw := io.Pipe()
	go func() {
		// Producer ghi vào pw; mỗi Write chặn cho tới khi phía đọc lấy hết.
		fmt.Fprint(pw, "dữ liệu stream từ goroutine")
		pw.Close() // báo EOF cho phía đọc; CloseWithError(err) để truyền lỗi
	}()
	piped, _ := io.ReadAll(strings2upper(pr))
	fmt.Println(string(piped)) // Output: DỮ LIỆU STREAM TỪ GOROUTINE
	// Ứng dụng: stream JSON encode thẳng vào HTTP request body mà không cần buffer toàn bộ.

	/* ======================= 10. Thiết kế API quanh interface ======================= */
	fmt.Println("==== 10. Nhận interface, trả struct ====")
	// TIP: hàm nên NHẬN io.Reader/io.Writer thay vì tên file hay *os.File:
	// dễ test (truyền strings.Reader, bytes.Buffer), dễ tái sử dụng (file, mạng, gzip...).
	words2, _ := countWords(strings.NewReader("to be or not to be"))
	fmt.Println(words2) // Output: 6
	// Interface nhỏ khác hay gặp: io.Closer, io.ReadCloser, io.ReadWriter, io.Seeker,
	// io.ReaderAt, io.WriterTo, io.ReaderFrom, io.StringWriter, io.ByteReader...
}

// strings2upper bọc Reader, viết hoa từng rune. Vì đọc theo rune (bufio.Reader.ReadRune)
// nên không bị cắt giữa ký tự UTF-8 nhiều byte như cách biến đổi từng byte.
func strings2upper(r io.Reader) io.Reader {
	pr, pw := io.Pipe()
	go func() {
		br := bufio.NewReader(r)
		bw := bufio.NewWriter(pw)
		for {
			ru, _, err := br.ReadRune()
			if err != nil {
				_ = bw.Flush()
				if err == io.EOF {
					err = nil
				}
				pw.CloseWithError(err) // CloseWithError(nil) tương đương Close()
				return
			}
			bw.WriteRune(unicode.ToUpper(ru))
		}
	}()
	return pr
}

// countWords đếm số từ từ BẤT KỲ nguồn nào.
func countWords(r io.Reader) (int, error) {
	sc := bufio.NewScanner(r)
	sc.Split(bufio.ScanWords)
	n := 0
	for sc.Scan() {
		n++
	}
	return n, sc.Err()
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Viết upperWriter bọc io.Writer, viết hoa mọi chữ ASCII trước khi ghi.
//   2. Dùng io.MultiWriter + io.Copy để vừa in ra stdout vừa tính độ dài và sha256.
//   3. Đổi buffer ở mục 1 thành 1 byte — số lần Read thay đổi thế nào?
