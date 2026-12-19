//go:build solution

// Package fileio — lời giải mẫu chặng 11. Chỉ xem sau khi đã tự làm!
package fileio

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// CountLines: bufio.Scanner tách theo dòng, tự xử lý dòng cuối không có '\n'.
func CountLines(r io.Reader) (int, error) {
	sc := bufio.NewScanner(r)
	n := 0
	for sc.Scan() {
		n++
	}
	return n, sc.Err()
}

// WordFrequency: ScanWords tách theo mọi khoảng trắng Unicode.
func WordFrequency(r io.Reader) (map[string]int, error) {
	sc := bufio.NewScanner(r)
	sc.Split(bufio.ScanWords)
	freq := make(map[string]int)
	for sc.Scan() {
		freq[strings.ToLower(sc.Text())]++
	}
	return freq, sc.Err()
}

// GrepLines: ghi qua bufio.Writer và nhớ Flush; lỗi ghi được trả về ngay.
func GrepLines(r io.Reader, w io.Writer, pattern string) (int, error) {
	sc := bufio.NewScanner(r)
	bw := bufio.NewWriter(w)
	matched := 0
	for line := 1; sc.Scan(); line++ {
		if !strings.Contains(sc.Text(), pattern) {
			continue
		}
		matched++
		if _, err := fmt.Fprintf(bw, "%d:%s\n", line, sc.Text()); err != nil {
			return matched, err
		}
	}
	if err := sc.Err(); err != nil {
		return matched, err
	}
	return matched, bw.Flush()
}

type countingWriter struct {
	w io.Writer
	n int64
}

// Write chỉ cộng số byte mà writer bên dưới báo đã ghi (n), kể cả khi có lỗi.
func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}

func NewCountingWriter(w io.Writer) (io.Writer, func() int64) {
	cw := &countingWriter{w: w}
	return cw, func() int64 { return cw.n }
}

// WriteFileAtomic: temp cùng thư mục => Rename nguyên tử (cùng filesystem).
func WriteFileAtomic(path string, data []byte) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() {
		if err != nil {
			tmp.Close() // có thể đã đóng — lỗi "already closed" bỏ qua được
			os.Remove(tmpName)
		}
	}()
	if _, err = tmp.Write(data); err != nil {
		return err
	}
	if err = tmp.Sync(); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil { // lỗi Close của file ghi PHẢI được kiểm tra
		return err
	}
	return os.Rename(tmpName, path)
}

// FindFiles: fs.WalkDir duyệt theo thứ tự từ điển nên kết quả đã sắp xếp sẵn;
// vẫn gọi slices.Sort cho chắc chắn (FS tự viết có thể không đảm bảo).
func FindFiles(fsys fs.FS, ext string) ([]string, error) {
	var out []string
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != "." && strings.HasPrefix(d.Name(), ".") {
				return fs.SkipDir
			}
			return nil
		}
		if path.Ext(p) == ext {
			out = append(out, p)
		}
		return nil
	})
	slices.Sort(out)
	return out, err
}

// Tail: giữ cửa sổ trượt n dòng — bộ nhớ O(n) bất kể input lớn cỡ nào.
func Tail(r io.Reader, n int) ([]string, error) {
	if n <= 0 {
		return nil, nil
	}
	ring := make([]string, n)
	count := 0
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		ring[count%n] = sc.Text()
		count++
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	size := min(count, n)
	out := make([]string, 0, size)
	start := count - size
	for i := start; i < count; i++ {
		out = append(out, ring[i%n])
	}
	return out, nil
}

// BuildIndex: dùng lại FindFiles + WordFrequency; set map[string]struct{} chống trùng.
func BuildIndex(fsys fs.FS) (map[string][]string, error) {
	files, err := FindFiles(fsys, ".txt")
	if err != nil {
		return nil, err
	}
	index := make(map[string][]string)
	for _, name := range files { // files đã sắp xếp => danh sách trong index cũng sắp xếp
		f, err := fsys.Open(name)
		if err != nil {
			return nil, err
		}
		freq, err := WordFrequency(f)
		cerr := f.Close()
		if err = errors.Join(err, cerr); err != nil {
			return nil, err
		}
		for word := range freq { // mỗi từ chỉ xuất hiện 1 lần/ file => không trùng
			index[word] = append(index[word], name)
		}
	}
	return index, nil
}
