// Project 01 — wordfreq: đếm tần suất từ trong nhiều file song song.
//
// Chạy:
//
//	go run ./projects/01_wordfreq -top 10 file1.txt file2.txt
//	go run ./projects/01_wordfreq   # không có file → dùng dữ liệu mẫu nhúng
//	go test -race ./projects/01_wordfreq
//
// Xem đề bài và hướng dẫn trong README.md cùng thư mục.
package main

import (
	"context"
	"embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"runtime"
	"text/tabwriter"
	"time"
)

// sampleFS chứa các file .txt trong thư mục sample/, nhúng vào binary lúc build.
//
//go:embed sample/*.txt
var sampleFS embed.FS

func main() {
	// Ctrl+C hủy context → các worker dừng.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}

// run chứa toàn bộ logic CLI, nhận args/stdout/stderr để test được.
// Trả về exit code: 0 OK, 1 lỗi đọc file, 2 sai cách dùng.
func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fset := flag.NewFlagSet("wordfreq", flag.ContinueOnError)
	fset.SetOutput(stderr)
	top := fset.Int("top", 10, "số từ phổ biến nhất cần in (<=0: tất cả)")
	workers := fset.Int("workers", runtime.GOMAXPROCS(0), "số goroutine đọc file song song")
	timeout := fset.Duration("timeout", 30*time.Second, "thời gian tối đa")
	fset.Usage = func() {
		fmt.Fprintln(stderr, "Cách dùng: wordfreq [-top N] [-workers N] [-timeout D] [file ...]")
		fset.PrintDefaults()
	}
	if err := fset.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *workers < 1 {
		fmt.Fprintln(stderr, "wordfreq: -workers phải >= 1")
		return 2
	}

	var fsys fs.FS = osFS{}
	files := fset.Args()
	if len(files) == 0 {
		fsys = sampleFS
		files, _ = fs.Glob(sampleFS, "sample/*.txt") // pattern hợp lệ → không lỗi
		fmt.Fprintf(stdout, "(không có file đầu vào — dùng %d file mẫu nhúng)\n", len(files))
	}

	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()

	start := time.Now()
	counts, err := CountFiles(ctx, fsys, files, *workers)
	code := 0
	if err != nil {
		fmt.Fprintln(stderr, "wordfreq:", err)
		code = 1 // vẫn in kết quả của các file đọc được
	}

	total := 0
	for _, c := range counts {
		total += c
	}
	tw := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "#\tTừ\tSố lần")
	for i, wc := range TopN(counts, *top) {
		fmt.Fprintf(tw, "%d\t%s\t%d\n", i+1, wc.Word, wc.Count)
	}
	tw.Flush()
	fmt.Fprintf(stdout, "%d file, %d từ, %d từ khác nhau, %v\n",
		len(files), total, len(counts), time.Since(start).Round(time.Microsecond))
	return code
}
