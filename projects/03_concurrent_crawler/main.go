// Project 03 — concurrent_crawler: crawler BFS song song có giới hạn concurrency.
//
// Chạy (không truy cập Internet — đồ thị trang web là dữ liệu trong bộ nhớ):
//
//	go run ./projects/03_concurrent_crawler
//	go run ./projects/03_concurrent_crawler -concurrency 1        # so sánh thời gian
//	go run ./projects/03_concurrent_crawler -depth 1
//	go run ./projects/03_concurrent_crawler -timeout 50ms         # thấy context hủy giữa chừng
//	go run ./projects/03_concurrent_crawler -http                 # crawl qua httptest server local
//	go test -race ./projects/03_concurrent_crawler
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"text/tabwriter"
	"time"
)

// sampleSite là đồ thị trang web giả: mỗi trang trỏ tới vài trang khác (có vòng lặp,
// có link chết) — đủ để thấy dedupe và xử lý lỗi hoạt động.
var sampleSite = map[string][]string{
	"https://go.dev/":                 {"https://go.dev/learn/", "https://go.dev/doc/", "https://go.dev/blog/", "https://pkg.go.dev/"},
	"https://go.dev/learn/":           {"https://go.dev/", "https://go.dev/tour/", "https://go.dev/doc/tutorial/"},
	"https://go.dev/doc/":             {"https://go.dev/", "https://go.dev/doc/effective_go", "https://go.dev/ref/spec", "https://go.dev/ref/mem"},
	"https://go.dev/blog/":            {"https://go.dev/", "https://go.dev/blog/go1.22", "https://go.dev/blog/go1.23", "https://go.dev/blog/removed"},
	"https://pkg.go.dev/":             {"https://pkg.go.dev/std", "https://go.dev/"},
	"https://go.dev/tour/":            {"https://go.dev/learn/"},
	"https://go.dev/doc/tutorial/":    {"https://go.dev/doc/", "https://go.dev/learn/"},
	"https://go.dev/doc/effective_go": {"https://go.dev/doc/"},
	"https://go.dev/ref/spec":         {"https://go.dev/ref/mem", "https://go.dev/doc/"},
	"https://go.dev/ref/mem":          {"https://go.dev/ref/spec"},
	"https://go.dev/blog/go1.22":      {"https://go.dev/blog/", "https://go.dev/blog/go1.23"},
	"https://go.dev/blog/go1.23":      {"https://go.dev/blog/", "https://go.dev/blog/go1.22", "https://go.dev/doc/"},
	"https://pkg.go.dev/std":          {"https://pkg.go.dev/fmt", "https://pkg.go.dev/net/http", "https://pkg.go.dev/sync"},
	"https://pkg.go.dev/fmt":          {"https://pkg.go.dev/std"},
	"https://pkg.go.dev/net/http":     {"https://pkg.go.dev/std", "https://pkg.go.dev/context"},
	"https://pkg.go.dev/sync":         {"https://pkg.go.dev/std", "https://go.dev/ref/mem"},
	"https://pkg.go.dev/context":      {"https://pkg.go.dev/std"},
	// "https://go.dev/blog/removed" cố ý không có → link chết (ErrNotFound).
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("crawler", flag.ContinueOnError)
	fs.SetOutput(stderr)
	depth := fs.Int("depth", 3, "độ sâu tối đa (<0: không giới hạn)")
	conc := fs.Int("concurrency", 4, "số request đồng thời tối đa")
	maxPages := fs.Int("max-pages", 0, "số trang tối đa (0: không giới hạn)")
	delay := fs.Duration("delay", 30*time.Millisecond, "độ trễ giả lập mỗi trang")
	timeout := fs.Duration("timeout", 5*time.Second, "thời gian tối đa cho cả lần crawl")
	useHTTP := fs.Bool("http", false, "crawl qua httptest server local thay vì map trong bộ nhớ")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	var fetcher Fetcher = MapFetcher{Pages: sampleSite, Delay: *delay}
	start := "https://go.dev/"
	if *useHTTP {
		srv := httptest.NewServer(SiteHandler(sampleSite, *delay))
		defer srv.Close()
		fetcher = HTTPFetcher{Client: srv.Client()}
		start = srv.URL + "/"
		fmt.Fprintln(stdout, "crawl qua HTTP:", srv.URL)
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	t0 := time.Now()
	pages, err := Crawl(ctx, start, fetcher, Options{MaxDepth: *depth, Concurrency: *conc, MaxPages: *maxPages})
	elapsed := time.Since(t0)

	tw := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "DEPTH\tLINKS\tURL\tLỖI")
	for _, p := range pages {
		e := ""
		if p.Err != nil {
			e = p.Err.Error()
		}
		fmt.Fprintf(tw, "%d\t%d\t%s\t%s\n", p.Depth, p.Links, p.URL, e)
	}
	tw.Flush()
	fmt.Fprintf(stdout, "%d trang, concurrency=%d, %v\n", len(pages), *conc, elapsed.Round(time.Millisecond))
	if err != nil {
		fmt.Fprintln(stderr, "crawl dừng sớm:", err)
		return 1
	}
	return 0
}

// SiteHandler phục vụ đồ thị site dưới dạng HTML trên một host bất kỳ:
// "https://go.dev/learn/" ↔ path "/go.dev/learn/". Dùng cho httptest.
func SiteHandler(site map[string][]string, delay time.Duration) http.Handler {
	toPath := func(u string) string {
		return "/" + strings.TrimPrefix(strings.TrimPrefix(u, "https://"), "http://")
	}
	pages := make(map[string][]string, len(site))
	for u, links := range site {
		ps := make([]string, len(links))
		for i, l := range links {
			ps[i] = toPath(l)
		}
		pages[toPath(u)] = ps
	}
	pages["/"] = []string{toPath("https://go.dev/")}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(delay):
		case <-r.Context().Done():
			return
		}
		links, ok := pages[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, "<html><body><h1>%s</h1>\n", r.URL.Path)
		for _, l := range links {
			fmt.Fprintf(w, `<a href="%s">%s</a>`+"\n", l, l)
		}
		fmt.Fprintln(w, `<a href="https://external.example.com/">ngoài host — bị bỏ qua</a></body></html>`)
	})
}
