package main

import (
	"bufio"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"
	"strings"
	"sync"
	"unicode"
)

// WordCount là một cặp (từ, số lần xuất hiện).
type WordCount struct {
	Word  string
	Count int
}

// normalize đưa từ về chữ thường và bỏ dấu câu ở hai đầu.
// "Go," → "go"; "don't" giữ nguyên dấu ' ở giữa; "---" → "".
func normalize(w string) string {
	w = strings.TrimFunc(w, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
	return strings.ToLower(w)
}

// CountReader đếm tần suất từ trong r. bufio.Scanner + ScanWords tách theo khoảng
// trắng (Unicode) mà không cần đọc cả file vào bộ nhớ.
func CountReader(r io.Reader) (map[string]int, error) {
	counts := make(map[string]int)
	sc := bufio.NewScanner(r)
	// Mặc định token tối đa 64KB; tăng lên 1MB phòng trường hợp "từ" rất dài.
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	sc.Split(bufio.ScanWords)
	for sc.Scan() {
		if w := normalize(sc.Text()); w != "" {
			counts[w]++
		}
	}
	return counts, sc.Err() // GOTCHA: luôn kiểm tra sc.Err() sau vòng lặp
}

// countFile mở một file trong fsys và đếm.
func countFile(fsys fs.FS, name string) (map[string]int, error) {
	f, err := fsys.Open(name)
	if err != nil {
		return nil, err // lỗi của fs đã chứa tên file (*fs.PathError)
	}
	defer f.Close()
	m, err := CountReader(f)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", name, err)
	}
	return m, nil
}

// result là kết quả một worker gửi về.
type result struct {
	name   string
	counts map[string]int
	err    error
}

// CountFiles đếm từ trong nhiều file song song bằng worker pool:
//
//	names ──► jobs chan ──► [worker 1..N] ──► results chan ──► merge (goroutine gọi hàm)
//
// Lỗi của từng file được gom lại bằng errors.Join; các file khác vẫn được đếm.
// Hủy ctx → các worker dừng nhận việc mới và hàm trả về ctx.Err().
func CountFiles(ctx context.Context, fsys fs.FS, names []string, workers int) (map[string]int, error) {
	if workers < 1 {
		workers = 1
	}
	workers = min(workers, max(1, len(names)))

	jobs := make(chan string)
	results := make(chan result)

	// Producer: đẩy tên file vào jobs, dừng sớm nếu ctx bị hủy.
	go func() {
		defer close(jobs)
		for _, n := range names {
			select {
			case jobs <- n:
			case <-ctx.Done():
				return
			}
		}
	}()

	// Workers.
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for name := range jobs {
				m, err := countFile(fsys, name)
				select {
				case results <- result{name, m, err}:
				case <-ctx.Done():
					return
				}
			}
		})
	}
	// Đóng results khi mọi worker xong → vòng range bên dưới kết thúc.
	go func() {
		wg.Wait()
		close(results)
	}()

	// Merge: chỉ goroutine này ghi vào total → không cần mutex.
	total := make(map[string]int)
	var errs []error
	for r := range results {
		if r.err != nil {
			errs = append(errs, r.err)
			continue
		}
		for w, c := range r.counts {
			total[w] += c
		}
	}
	if err := ctx.Err(); err != nil {
		return total, err
	}
	return total, errors.Join(errs...)
}

// TopN trả về n từ xuất hiện nhiều nhất, sắp theo Count giảm dần, cùng Count thì
// theo Word tăng dần (để kết quả xác định). n <= 0 → trả về tất cả.
func TopN(counts map[string]int, n int) []WordCount {
	list := make([]WordCount, 0, len(counts))
	for w, c := range counts {
		list = append(list, WordCount{w, c})
	}
	slices.SortFunc(list, func(a, b WordCount) int {
		return cmp.Or(
			cmp.Compare(b.Count, a.Count), // giảm dần theo Count
			strings.Compare(a.Word, b.Word),
		)
	})
	if n > 0 && n < len(list) {
		list = list[:n]
	}
	return list
}

// osFS là fs.FS tối giản mở file theo đường dẫn hệ điều hành (tương đối hoặc tuyệt đối).
// os.DirFS(".") không mở được đường dẫn tuyệt đối hay "../x" vì fs.ValidPath cấm,
// nên CLI dùng kiểu này; test thì dùng fstest.MapFS.
type osFS struct{}

func (osFS) Open(name string) (fs.File, error) { return os.Open(name) }
