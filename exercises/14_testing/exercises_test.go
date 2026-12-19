package testingex

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

/* ======================= Bài 1 ======================= */

func TestClamp(t *testing.T) {
	tests := []struct{ x, lo, hi, want int }{
		{5, 0, 10, 5},
		{-3, 0, 10, 0},
		{42, 0, 10, 10},
		{0, 0, 10, 0},
		{10, 0, 10, 10},
		{7, 7, 7, 7},
		{-50, -20, -10, -20},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%d_in_[%d,%d]", tt.x, tt.lo, tt.hi), func(t *testing.T) {
			if got := Clamp(tt.x, tt.lo, tt.hi); got != tt.want {
				t.Errorf("Clamp(%d, %d, %d) = %d, want %d", tt.x, tt.lo, tt.hi, got, tt.want)
			}
		})
	}
}

// Fuzz: kết quả luôn nằm trong [lo, hi], và bằng x nếu x đã nằm trong đoạn.
// `go test` chỉ chạy các seed; thử `go test -fuzz FuzzClamp ./exercises/14_testing/`.
func FuzzClamp(f *testing.F) {
	f.Add(5, 0, 10)
	f.Add(-1, 0, 0)
	f.Add(100, -5, 5)
	f.Fuzz(func(t *testing.T, x, lo, hi int) {
		if lo > hi {
			lo, hi = hi, lo
		}
		got := Clamp(x, lo, hi)
		if got < lo || got > hi {
			t.Fatalf("Clamp(%d, %d, %d) = %d nằm ngoài đoạn", x, lo, hi, got)
		}
		if x >= lo && x <= hi && got != x {
			t.Fatalf("Clamp(%d, %d, %d) = %d, want %d", x, lo, hi, got, x)
		}
	})
}

/* ======================= Bài 2 ======================= */

func TestIsPalindrome(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"", true},
		{"a", true},
		{"aBa", true},
		{"abc", false},
		{"A man, a plan, a canal: Panama", true},
		{"No 'x' in Nixon", true},
		{"12321", true},
		{"Ô tô", true},
		{"ôÔ", true},
		{"Bà", false},
		{"!!!", true},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := IsPalindrome(tt.in); got != tt.want {
				t.Errorf("IsPalindrome(%q) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

// Property: s + reverse(s) luôn là palindrome.
func FuzzIsPalindrome(f *testing.F) {
	f.Add("abc")
	f.Add("Xin chào")
	f.Add("")
	f.Fuzz(func(t *testing.T, s string) {
		r := []rune(s)
		slices.Reverse(r)
		joined := s + string(r)
		if !IsPalindrome(joined) {
			t.Errorf("IsPalindrome(%q) = false, want true", joined)
		}
	})
}

/* ======================= Bài 3 ======================= */

func TestParseKV(t *testing.T) {
	tests := []struct {
		in      string
		want    map[string]string
		wantErr bool
	}{
		{"", map[string]string{}, false},
		{"a=1", map[string]string{"a": "1"}, false},
		{"a=1;b=2", map[string]string{"a": "1", "b": "2"}, false},
		{" a = 1 ;  b=  two words ", map[string]string{"a": "1", "b": "two words"}, false},
		{"a=1;;b=2;", map[string]string{"a": "1", "b": "2"}, false},
		{"a=", map[string]string{"a": ""}, false},
		{"url=x=y", map[string]string{"url": "x=y"}, false},
		{"a", nil, true},
		{"=1", nil, true},
		{"a=1;a=2", nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := ParseKV(tt.in)
			if tt.wantErr {
				if !errors.Is(err, ErrMalformed) {
					t.Errorf("ParseKV(%q) err = %v, want errors.Is(err, ErrMalformed)", tt.in, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseKV(%q) err = %v", tt.in, err)
			}
			if got == nil {
				t.Fatalf("ParseKV(%q) trả map nil, muốn map rỗng khác nil", tt.in)
			}
			if fmt.Sprint(got) != fmt.Sprint(tt.want) { // fmt in map theo key đã sort
				t.Errorf("ParseKV(%q) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

/* ======================= Bài 4 ======================= */

func TestTopWords(t *testing.T) {
	tests := []struct {
		name string
		text string
		n    int
		want []string
	}{
		{"basic", "b a b c a b", 2, []string{"b", "a"}},
		{"tie alpha", "z y x", 3, []string{"x", "y", "z"}},
		{"case+punct", "Go, go GO! rust. Rust? c", 2, []string{"go", "rust"}},
		{"n too big", "a b", 10, []string{"a", "b"}},
		{"n zero", "a b", 0, []string{}},
		{"empty", "", 3, []string{}},
		{"vietnamese", "chào Việt chào việt chào", 2, []string{"chào", "việt"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TopWords(tt.text, tt.n)
			if len(got) != len(tt.want) || !slices.Equal(got, tt.want) {
				t.Errorf("TopWords(%q, %d) = %q, want %q", tt.text, tt.n, got, tt.want)
			}
		})
	}
}

/* ======================= Bài 5 — fake Clock ======================= */

// fakeClock: đồng hồ giả, đọc/ghi an toàn đồng thời, có thể "tua" (Advance).
type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

var _ Clock = (*fakeClock)(nil)

func at(h, m int) *fakeClock {
	return &fakeClock{t: time.Date(2026, 1, 1, h, m, 0, 0, time.UTC)}
}

func TestGreeting(t *testing.T) {
	tests := []struct {
		h, m int
		want string
	}{
		{5, 0, "Good morning"},
		{11, 59, "Good morning"},
		{12, 0, "Good afternoon"},
		{17, 59, "Good afternoon"},
		{18, 0, "Good evening"},
		{23, 30, "Good evening"},
		{0, 0, "Good evening"},
		{4, 59, "Good evening"},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%02d:%02d", tt.h, tt.m), func(t *testing.T) {
			if got := Greeting(at(tt.h, tt.m)); got != tt.want {
				t.Errorf("Greeting at %02d:%02d = %q, want %q", tt.h, tt.m, got, tt.want)
			}
		})
	}
}

/* ======================= Bài 6 — spy sleep ======================= */

func TestRetry(t *testing.T) {
	errTemp := errors.New("temporary")
	tests := []struct {
		name       string
		attempts   int
		failFirst  int // fn lỗi ở `failFirst` lần đầu, sau đó thành công
		wantErr    bool
		wantCalls  int
		wantSleeps []time.Duration
	}{
		{"success first try", 3, 0, false, 1, nil},
		{"success third try", 5, 2, false, 3, []time.Duration{10 * time.Millisecond, 20 * time.Millisecond}},
		{"all fail", 3, 99, true, 3, []time.Duration{10 * time.Millisecond, 20 * time.Millisecond}},
		{"attempts zero", 0, 99, true, 1, nil},
		{"four fails", 4, 99, true, 4, []time.Duration{10 * time.Millisecond, 20 * time.Millisecond, 40 * time.Millisecond}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var sleeps []time.Duration
			spySleep := func(d time.Duration) { sleeps = append(sleeps, d) } // spy: ghi lại, không ngủ thật
			calls := 0
			fn := func() error {
				calls++
				if calls <= tt.failFirst {
					return fmt.Errorf("call %d: %w", calls, errTemp)
				}
				return nil
			}
			err := Retry(tt.attempts, 10*time.Millisecond, spySleep, fn)
			if tt.wantErr && !errors.Is(err, errTemp) {
				t.Errorf("err = %v, want errors.Is(err, errTemp)", err)
			}
			if !tt.wantErr && err != nil {
				t.Errorf("err = %v, want nil", err)
			}
			if calls != tt.wantCalls {
				t.Errorf("fn gọi %d lần, want %d", calls, tt.wantCalls)
			}
			if !slices.Equal(sleeps, tt.wantSleeps) {
				t.Errorf("sleeps = %v, want %v", sleeps, tt.wantSleeps)
			}
		})
	}
}

/* ======================= Bài 7 — fake store ======================= */

type fakeStore struct {
	users map[int]User
	err   error
}

func (f fakeStore) GetUser(id int) (User, error) {
	if f.err != nil {
		return User{}, f.err
	}
	u, ok := f.users[id]
	if !ok {
		return User{}, fmt.Errorf("user %d: %w", id, ErrNotFound) // bọc lỗi → phải dùng errors.Is
	}
	return u, nil
}

func TestDisplayName(t *testing.T) {
	dbDown := errors.New("db down")
	store := fakeStore{users: map[int]User{
		1: {ID: 1, Name: "Nguyễn Văn An", Nick: "an.dev"},
		2: {ID: 2, Name: "Trần Bình"},
	}}
	tests := []struct {
		name    string
		store   UserStore
		id      int
		want    string
		wantErr string
	}{
		{"nick", store, 1, "an.dev", ""},
		{"name", store, 2, "Trần Bình", ""},
		{"not found", store, 3, "Khách", ""},
		{"db error", fakeStore{err: dbDown}, 7, "", "display name 7: db down"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := DisplayName(tt.store, tt.id)
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr || !errors.Is(err, dbDown) {
					t.Errorf("err = %v, want %q (bọc dbDown)", err, tt.wantErr)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Errorf("got (%q, %v), want (%q, nil)", got, err, tt.want)
			}
		})
	}
}

/* ======================= Bài 8 — TTLCache với đồng hồ giả ======================= */

func TestTTLCache(t *testing.T) {
	clock := at(9, 0)
	c := NewTTLCache(clock, time.Minute)

	c.Set("a", "1")
	clock.Advance(30 * time.Second)
	c.Set("b", "2")

	steps := []struct {
		name    string
		advance time.Duration
		key     string
		wantV   string
		wantOK  bool
		wantLen int
	}{
		{"a fresh", 0, "a", "1", true, 2},
		{"missing", 0, "zzz", "", false, 2},
		{"a at 59s", 29 * time.Second, "a", "1", true, 2},
		{"a expired at 60s", time.Second, "a", "", false, 1},
		{"b still alive", 0, "b", "2", true, 1},
		{"b expired", 30 * time.Second, "b", "", false, 0},
	}
	for _, st := range steps {
		// Các bước phụ thuộc nhau (cùng clock, cùng cache) → KHÔNG dùng t.Parallel.
		t.Run(st.name, func(t *testing.T) {
			clock.Advance(st.advance)
			v, ok := c.Get(st.key)
			if v != st.wantV || ok != st.wantOK {
				t.Errorf("Get(%q) = (%q, %v), want (%q, %v)", st.key, v, ok, st.wantV, st.wantOK)
			}
			if n := c.Len(); n != st.wantLen {
				t.Errorf("Len() = %d, want %d", n, st.wantLen)
			}
		})
	}

	t.Run("overwrite refreshes ttl", func(t *testing.T) {
		c.Set("k", "old")
		clock.Advance(50 * time.Second)
		c.Set("k", "new")
		clock.Advance(50 * time.Second)
		if v, ok := c.Get("k"); v != "new" || !ok {
			t.Errorf("Get(k) = (%q, %v), want (\"new\", true)", v, ok)
		}
	})
}

func TestTTLCacheConcurrent(t *testing.T) {
	clock := at(12, 0)
	c := NewTTLCache(clock, time.Hour)
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			key := fmt.Sprintf("k%d", i%5)
			c.Set(key, strings.Repeat("x", i))
			c.Get(key)
			c.Len()
			clock.Advance(time.Millisecond)
		})
	}
	wg.Wait()
	if n := c.Len(); n != 5 {
		t.Errorf("Len() = %d, want 5", n)
	}
}

/* ======================= Example ======================= */

func ExampleClamp() {
	fmt.Println(Clamp(150, 0, 100), Clamp(-1, 0, 100), Clamp(42, 0, 100))
	// Output: 100 0 42
}
