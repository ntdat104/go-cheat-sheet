//go:build solution

// Package testingex — lời giải chặng 14. Chỉ xem sau khi đã tự làm!
package testingex

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
)

// Bài 1 — dùng min/max builtin (Go 1.21).
func Clamp(x, lo, hi int) int {
	return max(lo, min(x, hi))
}

// Bài 2 — lọc rune hợp lệ (chữ thường) rồi so hai đầu.
func IsPalindrome(s string) bool {
	var rs []rune
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			rs = append(rs, unicode.ToLower(r))
		}
	}
	for i, j := 0, len(rs)-1; i < j; i, j = i+1, j-1 {
		if rs[i] != rs[j] {
			return false
		}
	}
	return true
}

var ErrMalformed = errors.New("malformed input")

// Bài 3
func ParseKV(s string) (map[string]string, error) {
	out := make(map[string]string)
	for i, part := range strings.Split(s, ";") {
		if strings.TrimSpace(part) == "" {
			continue
		}
		k, v, ok := strings.Cut(part, "=")
		if !ok {
			return nil, fmt.Errorf("segment %d %q: missing '=': %w", i, part, ErrMalformed)
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if k == "" {
			return nil, fmt.Errorf("segment %d: empty key: %w", i, ErrMalformed)
		}
		if _, dup := out[k]; dup {
			return nil, fmt.Errorf("duplicate key %q: %w", k, ErrMalformed)
		}
		out[k] = v
	}
	return out, nil
}

// Bài 4 — đếm bằng map, sort theo (tần suất giảm, từ tăng).
func TopWords(text string, n int) []string {
	if n <= 0 {
		return []string{}
	}
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	freq := make(map[string]int)
	for _, w := range words {
		freq[w]++
	}
	uniq := make([]string, 0, len(freq))
	for w := range freq {
		uniq = append(uniq, w)
	}
	slices.SortFunc(uniq, func(a, b string) int {
		if c := cmp.Compare(freq[b], freq[a]); c != 0 {
			return c
		}
		return cmp.Compare(a, b)
	})
	return uniq[:min(n, len(uniq))]
}

type Clock interface {
	Now() time.Time
}

// Bài 5
func Greeting(c Clock) string {
	switch h := c.Now().Hour(); {
	case h >= 5 && h < 12:
		return "Good morning"
	case h >= 12 && h < 18:
		return "Good afternoon"
	default:
		return "Good evening"
	}
}

// Bài 6
func Retry(attempts int, base time.Duration, sleep func(time.Duration), fn func() error) error {
	attempts = max(attempts, 1)
	var err error
	delay := base
	for i := range attempts {
		if err = fn(); err == nil {
			return nil
		}
		if i < attempts-1 {
			sleep(delay)
			delay *= 2
		}
	}
	return err
}

type User struct {
	ID   int
	Name string
	Nick string
}

var ErrNotFound = errors.New("not found")

type UserStore interface {
	GetUser(id int) (User, error)
}

// Bài 7
func DisplayName(store UserStore, id int) (string, error) {
	u, err := store.GetUser(id)
	switch {
	case errors.Is(err, ErrNotFound):
		return "Khách", nil
	case err != nil:
		return "", fmt.Errorf("display name %d: %w", id, err)
	case u.Nick != "":
		return u.Nick, nil
	default:
		return u.Name, nil
	}
}

// Bài 8
type TTLCache struct {
	mu    sync.Mutex
	clock Clock
	ttl   time.Duration
	items map[string]cacheEntry
}

type cacheEntry struct {
	value   string
	expires time.Time
}

func NewTTLCache(clock Clock, ttl time.Duration) *TTLCache {
	return &TTLCache{clock: clock, ttl: ttl, items: make(map[string]cacheEntry)}
}

func (c *TTLCache) Set(key, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = cacheEntry{value: value, expires: c.clock.Now().Add(c.ttl)}
}

func (c *TTLCache) Get(key string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.items[key]
	if !ok {
		return "", false
	}
	if !c.clock.Now().Before(e.expires) {
		delete(c.items, key)
		return "", false
	}
	return e.value, true
}

func (c *TTLCache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.clock.Now()
	n := 0
	for _, e := range c.items {
		if now.Before(e.expires) {
			n++
		}
	}
	return n
}
