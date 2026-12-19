package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"sync"
	"time"
)

// Fetcher lấy danh sách link từ một URL. Tách thành interface để crawler chạy được
// với đồ thị giả lập trong bộ nhớ (MapFetcher) lẫn HTTP thật (HTTPFetcher + httptest).
type Fetcher interface {
	Fetch(ctx context.Context, url string) (links []string, err error)
}

// ErrNotFound: trang không tồn tại.
var ErrNotFound = errors.New("not found")

/* ------------------------------ MapFetcher ------------------------------ */

// MapFetcher là "Internet giả": map URL → danh sách link, có độ trễ giả lập.
type MapFetcher struct {
	Pages map[string][]string
	Delay time.Duration // mô phỏng network latency
}

// Fetch tôn trọng ctx: nếu bị hủy trong lúc "chờ mạng" thì trả ctx.Err() ngay.
func (f MapFetcher) Fetch(ctx context.Context, u string) ([]string, error) {
	if f.Delay > 0 {
		t := time.NewTimer(f.Delay)
		defer t.Stop()
		select {
		case <-t.C:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	links, ok := f.Pages[u]
	if !ok {
		return nil, fmt.Errorf("fetch %s: %w", u, ErrNotFound)
	}
	return slices.Clone(links), nil // trả bản sao để caller không sửa được dữ liệu gốc
}

/* ------------------------------ HTTPFetcher ----------------------------- */

// HTTPFetcher tải trang HTML qua HTTP và trích các thẻ href.
// Trong repo chỉ dùng với httptest server local — không gọi Internet.
type HTTPFetcher struct {
	Client *http.Client
}

// hrefRe là regexp đơn giản bắt href="...". Parser HTML thật nên dùng
// golang.org/x/net/html; ở đây giữ stdlib.
var hrefRe = regexp.MustCompile(`href="([^"#]+)"`)

func (f HTTPFetcher) Fetch(ctx context.Context, rawURL string) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	client := f.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("fetch %s: %w", rawURL, ErrNotFound)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch %s: status %s", rawURL, resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20)) // tối đa 1MB/trang
	if err != nil {
		return nil, err
	}
	base, _ := url.Parse(rawURL)
	var links []string
	for _, m := range hrefRe.FindAllSubmatch(body, -1) {
		ref, err := url.Parse(string(m[1]))
		if err != nil {
			continue
		}
		abs := base.ResolveReference(ref) // "/about" → "http://host/about"
		if abs.Host != base.Host {        // chỉ crawl trong cùng host
			continue
		}
		links = append(links, abs.String())
	}
	return links, nil
}

/* -------------------------------- Crawler ------------------------------- */

// Options cấu hình Crawl.
type Options struct {
	MaxDepth    int // độ sâu tối đa (trang gốc = 0); < 0 nghĩa là không giới hạn
	Concurrency int // số Fetch chạy đồng thời tối đa (>= 1)
	MaxPages    int // dừng khi đã thăm đủ số trang (0 = không giới hạn)
}

// PageResult là kết quả thăm một trang.
type PageResult struct {
	URL   string
	Depth int // khoảng cách ngắn nhất từ trang gốc (nhờ BFS theo tầng)
	Links int // số link tìm thấy
	Err   error
}

// visitedSet chống thăm trùng. Dùng mutex + map (đơn giản, nhanh với tải vừa).
// Phương án khác: sync.Map.LoadOrStore — tối ưu cho "ghi một lần, đọc nhiều",
// đúng kiểu dedupe này; xem SyncMapSet bên dưới.
type visitedSet struct {
	mu   sync.Mutex
	seen map[string]bool
	max  int
}

// tryVisit đánh dấu u là đã thấy; trả true nếu đây là lần đầu VÀ chưa vượt max.
// Kiểm tra + ghi nằm trong cùng một lần Lock → nguyên tử (tránh check-then-act race).
func (v *visitedSet) tryVisit(u string) bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.seen[u] || (v.max > 0 && len(v.seen) >= v.max) {
		return false
	}
	v.seen[u] = true
	return true
}

// SyncMapSet là phiên bản dedupe bằng sync.Map (không giới hạn số trang).
type SyncMapSet struct{ m sync.Map }

// TryVisit trả true nếu u chưa từng được thêm.
func (s *SyncMapSet) TryVisit(u string) bool {
	_, loaded := s.m.LoadOrStore(u, struct{}{})
	return !loaded
}

// Crawl duyệt BFS từ start theo từng tầng (level-synchronous BFS):
//
//	tầng 0: [start]
//	tầng 1: các link của tầng 0 chưa thăm      ← các Fetch trong một tầng chạy song song,
//	tầng 2: ...                                   giới hạn bởi semaphore Concurrency
//
// Trả về kết quả sắp theo (Depth, URL). Nếu ctx bị hủy/hết hạn, trả về các trang đã
// thăm xong cùng ctx.Err().
func Crawl(ctx context.Context, start string, f Fetcher, opt Options) ([]PageResult, error) {
	if opt.Concurrency < 1 {
		opt.Concurrency = 1
	}
	visited := &visitedSet{seen: make(map[string]bool), max: opt.MaxPages}
	sem := make(chan struct{}, opt.Concurrency) // semaphore: buffered channel

	var (
		mu      sync.Mutex // bảo vệ results và next
		results []PageResult
	)
	frontier := []string{}
	if visited.tryVisit(start) {
		frontier = append(frontier, start)
	}

	for depth := 0; len(frontier) > 0; depth++ {
		if opt.MaxDepth >= 0 && depth > opt.MaxDepth {
			break
		}
		var next []string
		var wg sync.WaitGroup
		// Ở tầng cuối không cần ghi nhận link mới (sẽ không thăm) → không tốn chỗ MaxPages.
		goDeeper := opt.MaxDepth < 0 || depth < opt.MaxDepth
	launch:
		for _, u := range frontier {
			select {
			case sem <- struct{}{}: // chiếm 1 slot; chặn nếu đã đủ Concurrency
			case <-ctx.Done():
				break launch // không khởi chạy thêm
			}
			wg.Go(func() {
				defer func() { <-sem }() // trả slot
				links, err := f.Fetch(ctx, u)
				if ctx.Err() != nil && err != nil {
					return // bị hủy giữa chừng: không ghi kết quả dở dang
				}
				var fresh []string
				for _, l := range links {
					if goDeeper && visited.tryVisit(l) {
						fresh = append(fresh, l)
					}
				}
				mu.Lock()
				results = append(results, PageResult{URL: u, Depth: depth, Links: len(links), Err: err})
				next = append(next, fresh...)
				mu.Unlock()
			})
		}
		wg.Wait() // hàng rào giữa các tầng → Depth luôn là khoảng cách ngắn nhất
		if ctx.Err() != nil {
			break
		}
		frontier = next
	}

	slices.SortFunc(results, func(a, b PageResult) int {
		return cmp.Or(cmp.Compare(a.Depth, b.Depth), cmp.Compare(a.URL, b.URL))
	})
	return results, ctx.Err()
}
