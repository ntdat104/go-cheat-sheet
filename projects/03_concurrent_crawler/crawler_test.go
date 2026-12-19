package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// graph nhỏ có vòng lặp: a → b, c; b → a, d; c → d; d → a, e(chết)
var smallGraph = map[string][]string{
	"a": {"b", "c"},
	"b": {"a", "d"},
	"c": {"d"},
	"d": {"a", "e"},
}

// countingFetcher bọc Fetcher, đếm số lần Fetch mỗi URL và số Fetch đồng thời tối đa.
type countingFetcher struct {
	inner    Fetcher
	mu       sync.Mutex
	calls    map[string]int
	inFlight atomic.Int64
	maxSeen  atomic.Int64
}

func newCounting(inner Fetcher) *countingFetcher {
	return &countingFetcher{inner: inner, calls: map[string]int{}}
}

func (c *countingFetcher) Fetch(ctx context.Context, u string) ([]string, error) {
	n := c.inFlight.Add(1)
	defer c.inFlight.Add(-1)
	for { // cập nhật max bằng CAS loop
		m := c.maxSeen.Load()
		if n <= m || c.maxSeen.CompareAndSwap(m, n) {
			break
		}
	}
	c.mu.Lock()
	c.calls[u]++
	c.mu.Unlock()
	return c.inner.Fetch(ctx, u)
}

func summary(pages []PageResult) string {
	var parts []string
	for _, p := range pages {
		s := fmt.Sprintf("%s@%d", p.URL, p.Depth)
		if p.Err != nil {
			s += "!"
		}
		parts = append(parts, s)
	}
	return strings.Join(parts, " ")
}

func TestCrawlBFS(t *testing.T) {
	tests := []struct {
		name  string
		opt   Options
		start string
		want  string
	}{
		{"không giới hạn", Options{MaxDepth: -1, Concurrency: 3}, "a", "a@0 b@1 c@1 d@2 e@3!"},
		{"depth 0", Options{MaxDepth: 0, Concurrency: 3}, "a", "a@0"},
		{"depth 1", Options{MaxDepth: 1, Concurrency: 3}, "a", "a@0 b@1 c@1"},
		{"concurrency 1", Options{MaxDepth: -1, Concurrency: 1}, "a", "a@0 b@1 c@1 d@2 e@3!"},
		{"concurrency 0 → 1", Options{MaxDepth: -1}, "a", "a@0 b@1 c@1 d@2 e@3!"},
		{"max pages", Options{MaxDepth: -1, Concurrency: 2, MaxPages: 3}, "a", "a@0 b@1 c@1"},
		{"start chết", Options{MaxDepth: -1, Concurrency: 2}, "zzz", "zzz@0!"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			pages, err := Crawl(context.Background(), tt.start, MapFetcher{Pages: smallGraph}, tt.opt)
			if err != nil {
				t.Fatalf("lỗi: %v", err)
			}
			if got := summary(pages); got != tt.want {
				t.Errorf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}

func TestCrawlDeadLinkError(t *testing.T) {
	pages, _ := Crawl(context.Background(), "a", MapFetcher{Pages: smallGraph}, Options{MaxDepth: -1, Concurrency: 2})
	last := pages[len(pages)-1]
	if last.URL != "e" || !errors.Is(last.Err, ErrNotFound) {
		t.Errorf("muốn e lỗi ErrNotFound, nhận %+v", last)
	}
}

// Mỗi URL chỉ được Fetch đúng một lần dù có vòng lặp và nhiều trang cùng trỏ tới.
func TestCrawlDedupe(t *testing.T) {
	cf := newCounting(MapFetcher{Pages: sampleSite, Delay: time.Millisecond})
	pages, err := Crawl(context.Background(), "https://go.dev/", cf, Options{MaxDepth: -1, Concurrency: 8})
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 18 { // 17 trang có trong map + 1 link chết
		t.Errorf("thăm %d trang, muốn 18", len(pages))
	}
	for u, n := range cf.calls {
		if n != 1 {
			t.Errorf("%s bị fetch %d lần", u, n)
		}
	}
}

// Số Fetch đồng thời không bao giờ vượt Concurrency, và thực sự có chạy song song.
func TestCrawlConcurrencyLimit(t *testing.T) {
	for _, limit := range []int{1, 2, 5} {
		t.Run(fmt.Sprint(limit), func(t *testing.T) {
			cf := newCounting(MapFetcher{Pages: sampleSite, Delay: 5 * time.Millisecond})
			if _, err := Crawl(context.Background(), "https://go.dev/", cf, Options{MaxDepth: -1, Concurrency: limit}); err != nil {
				t.Fatal(err)
			}
			if got := cf.maxSeen.Load(); got > int64(limit) {
				t.Errorf("đồng thời tối đa %d, vượt giới hạn %d", got, limit)
			}
			if limit > 1 && cf.maxSeen.Load() < 2 {
				t.Errorf("không có Fetch nào chạy song song (max=%d)", cf.maxSeen.Load())
			}
		})
	}
}

// Hết timeout → Crawl trả nhanh với context.DeadlineExceeded và kết quả một phần.
func TestCrawlTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	start := time.Now()
	pages, err := Crawl(ctx, "https://go.dev/", MapFetcher{Pages: sampleSite, Delay: 20 * time.Millisecond}, Options{MaxDepth: -1, Concurrency: 2})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, muốn DeadlineExceeded", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("Crawl mất %v sau khi hết hạn — không tôn trọng ctx", elapsed)
	}
	if len(pages) >= 18 { // thường là 1–3 trang; có thể 0 nếu máy quá chậm
		t.Errorf("muốn kết quả một phần, nhận %d trang", len(pages))
	}
	for _, p := range pages {
		if errors.Is(p.Err, context.DeadlineExceeded) {
			t.Errorf("không được ghi kết quả dở dang: %+v", p)
		}
	}
}

func TestCrawlCanceledBeforeStart(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := Crawl(ctx, "a", MapFetcher{Pages: smallGraph}, Options{MaxDepth: -1, Concurrency: 2})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, muốn Canceled", err)
	}
}

func TestSyncMapSet(t *testing.T) {
	var s SyncMapSet
	var wins atomic.Int64
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			if s.TryVisit("x") {
				wins.Add(1)
			}
		})
	}
	wg.Wait()
	if wins.Load() != 1 {
		t.Errorf("TryVisit trả true %d lần, muốn đúng 1", wins.Load())
	}
}

// Crawl qua HTTP thật (httptest, loopback) — kiểm tra HTTPFetcher trích link,
// resolve đường dẫn tương đối và bỏ qua host ngoài.
func TestCrawlHTTP(t *testing.T) {
	srv := httptest.NewServer(SiteHandler(sampleSite, 0))
	defer srv.Close()
	pages, err := Crawl(context.Background(), srv.URL+"/", HTTPFetcher{Client: srv.Client()}, Options{MaxDepth: -1, Concurrency: 4})
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 19 { // "/" + 17 trang + 1 link chết
		t.Errorf("thăm %d trang, muốn 19:\n%s", len(pages), summary(pages))
	}
	for _, p := range pages {
		if !strings.HasPrefix(p.URL, srv.URL) {
			t.Errorf("crawl ra ngoài host: %s", p.URL)
		}
		if strings.HasSuffix(p.URL, "/removed") && !errors.Is(p.Err, ErrNotFound) {
			t.Errorf("link chết phải lỗi ErrNotFound: %+v", p)
		}
	}
}

func TestHTTPFetcherRelativeLinks(t *testing.T) {
	srv := httptest.NewServer(SiteHandler(map[string][]string{}, 0))
	defer srv.Close()
	links, err := HTTPFetcher{}.Fetch(context.Background(), srv.URL+"/")
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 1 || links[0] != srv.URL+"/go.dev/" {
		t.Errorf("links = %v", links)
	}
}

func TestRun(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		code     int
		contains string
	}{
		{"map", []string{"-delay", "1ms"}, 0, "https://pkg.go.dev/std"},
		{"http", []string{"-http", "-delay", "1ms", "-depth", "1"}, 0, "crawl qua HTTP"},
		{"timeout", []string{"-delay", "50ms", "-timeout", "10ms"}, 1, "trang"},
		{"flag sai", []string{"-nope"}, 2, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			if code := run(tt.args, &out, &errOut); code != tt.code {
				t.Errorf("code = %d, muốn %d; stderr=%s", code, tt.code, errOut.String())
			}
			if !strings.Contains(out.String(), tt.contains) {
				t.Errorf("output thiếu %q:\n%s", tt.contains, out.String())
			}
		})
	}
}
