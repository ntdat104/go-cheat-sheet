package main

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// FuzzReverse kiểm tra TÍNH CHẤT (property) thay vì cặp input/output cụ thể:
//   - đảo hai lần phải ra chuỗi ban đầu;
//   - đảo xong vẫn là UTF-8 hợp lệ và giữ nguyên số rune.
//
// `go test` thường: chỉ chạy các seed f.Add (+ file trong testdata/fuzz/FuzzReverse/).
// `go test -fuzz FuzzReverse`: engine sinh input mới liên tục tới khi tìm ra lỗi.
func FuzzReverse(f *testing.F) {
	for _, seed := range []string{"", "a", "Hello, world", "Xin chào", "🙂🙃", "\xff"} {
		f.Add(seed) // seed corpus: kiểu tham số phải khớp với hàm fuzz bên dưới
	}
	f.Fuzz(func(t *testing.T, s string) {
		if !utf8.ValidString(s) {
			// []rune(s) thay byte lỗi bằng U+FFFD → không thể đảo ngược hoàn hảo.
			// Quyết định thiết kế: hàm chỉ hứa đúng với UTF-8 hợp lệ.
			t.Skip("input không phải UTF-8 hợp lệ")
		}
		rev := Reverse(s)
		if !utf8.ValidString(rev) {
			t.Errorf("Reverse(%q) = %q không phải UTF-8 hợp lệ", s, rev)
		}
		if utf8.RuneCountInString(rev) != utf8.RuneCountInString(s) {
			t.Errorf("số rune thay đổi: %q → %q", s, rev)
		}
		if back := Reverse(rev); back != s {
			t.Errorf("Reverse(Reverse(%q)) = %q", s, back)
		}
	})
}

// FuzzParseConfig: hàm parse KHÔNG BAO GIỜ được panic với input bất kỳ,
// và nếu không lỗi thì Name phải khác rỗng.
func FuzzParseConfig(f *testing.F) {
	f.Add("name = a\nport = 1\ntimeout = 1s")
	f.Add("=")
	f.Add("port=99999999999999999999")
	f.Fuzz(func(t *testing.T, input string) {
		cfg, err := ParseConfig(strings.NewReader(input))
		if err == nil && cfg.Name == "" {
			t.Errorf("ParseConfig(%q) không lỗi nhưng Name rỗng", input)
		}
	})
}
