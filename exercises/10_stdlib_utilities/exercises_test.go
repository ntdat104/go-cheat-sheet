package utilities

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestParseIntList(t *testing.T) {
	tests := []struct {
		in      string
		want    []int
		wantErr bool
	}{
		{"1,2,3", []int{1, 2, 3}, false},
		{" 1, 2 ,3 ", []int{1, 2, 3}, false},
		{"-5,010,+7", []int{-5, 10, 7}, false},
		{"42", []int{42}, false},
		{"", []int{}, false},
		{"   ", []int{}, false},
		{"1,,2", nil, true},
		{"1,x", nil, true},
		{"1.5", nil, true},
		{"0x10", nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := ParseIntList(tt.in)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseIntList(%q) error = %v, wantErr %v", tt.in, err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if got == nil || !slices.Equal(got, tt.want) {
				t.Errorf("ParseIntList(%q) = %#v, want %#v", tt.in, got, tt.want)
			}
		})
	}
}

func TestFormatVN(t *testing.T) {
	ict := time.FixedZone("ICT", 7*3600)
	tests := []struct {
		in   time.Time
		want string
	}{
		{time.Date(2026, 12, 19, 9, 5, 0, 0, time.UTC), "Thứ Bảy, 19/12/2026 09:05"},
		{time.Date(2026, 12, 20, 23, 59, 59, 0, time.UTC), "Chủ Nhật, 20/12/2026 23:59"},
		{time.Date(2027, 1, 4, 0, 0, 0, 0, time.UTC), "Thứ Hai, 04/01/2027 00:00"},
		// Giữ nguyên Location: 2026-12-31 20:00 UTC = 2027-01-01 03:00 ICT (Thứ Sáu).
		{time.Date(2026, 12, 31, 20, 0, 0, 0, time.UTC).In(ict), "Thứ Sáu, 01/01/2027 03:00"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := FormatVN(tt.in); got != tt.want {
				t.Errorf("FormatVN(%v) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestBusinessDaysBetween(t *testing.T) {
	d := func(y int, m time.Month, day, h int) time.Time { return time.Date(y, m, day, h, 0, 0, 0, time.UTC) }
	tests := []struct {
		name       string
		start, end time.Time
		want       int
	}{
		{"fri to tue", d(2026, 12, 18, 0), d(2026, 12, 22, 0), 2},
		{"same day", d(2026, 12, 21, 8), d(2026, 12, 21, 17), 0},
		{"one weekday", d(2026, 12, 21, 23), d(2026, 12, 22, 1), 1},
		{"weekend only", d(2026, 12, 19, 0), d(2026, 12, 21, 0), 0},
		{"full week", d(2026, 12, 14, 0), d(2026, 12, 21, 0), 5},
		{"december 2026", d(2026, 12, 1, 0), d(2027, 1, 1, 0), 23},
		{"reversed", d(2026, 12, 22, 0), d(2026, 12, 18, 0), 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := BusinessDaysBetween(tt.start, tt.end); got != tt.want {
				t.Errorf("BusinessDaysBetween(%v, %v) = %d, want %d", tt.start, tt.end, got, tt.want)
			}
		})
	}
}

func TestSetQueryParam(t *testing.T) {
	tests := []struct {
		name, in, key, value string
		want                 string
		wantErr              bool
	}{
		{"overwrite", "https://x.io/s?q=go&page=1#top", "page", "2", "https://x.io/s?page=2&q=go#top", false},
		{"add new", "https://x.io/s", "q", "xin chào", "https://x.io/s?q=xin+ch%C3%A0o", false},
		{"multi values collapse", "http://x.io/?tag=a&tag=b", "tag", "c", "http://x.io/?tag=c", false},
		{"escape value", "https://x.io/p?a=1", "next", "/home?x=1&y=2", "https://x.io/p?a=1&next=%2Fhome%3Fx%3D1%26y%3D2", false},
		{"relative url", "/only/path?a=1", "b", "2", "", true},
		{"bad url", "http://[::1", "a", "b", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SetQueryParam(tt.in, tt.key, tt.value)
			if (err != nil) != tt.wantErr {
				t.Fatalf("SetQueryParam(%q) error = %v, wantErr %v", tt.in, err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("SetQueryParam(%q, %q, %q) = %q, want %q", tt.in, tt.key, tt.value, got, tt.want)
			}
		})
	}
}

func TestShuffledCopy(t *testing.T) {
	items := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j"}
	orig := slices.Clone(items)

	t.Run("is permutation and original untouched", func(t *testing.T) {
		got := ShuffledCopy(items, 42)
		if !slices.Equal(items, orig) {
			t.Fatalf("items gốc bị sửa: %v", items)
		}
		sorted := slices.Sorted(slices.Values(got))
		if !slices.Equal(sorted, orig) {
			t.Fatalf("ShuffledCopy không phải hoán vị của items: %v", got)
		}
	})
	t.Run("deterministic for same seed", func(t *testing.T) {
		a, b := ShuffledCopy(items, 7), ShuffledCopy(items, 7)
		if len(a) == 0 || !slices.Equal(a, b) {
			t.Fatalf("cùng seed nhưng khác kết quả: %v vs %v", a, b)
		}
	})
	t.Run("different seeds differ", func(t *testing.T) {
		distinct := map[string]bool{}
		for seed := range uint64(10) {
			distinct[strings.Join(ShuffledCopy(items, seed), "")] = true
		}
		if len(distinct) < 5 {
			t.Fatalf("10 seed khác nhau chỉ cho %d kết quả khác nhau", len(distinct))
		}
	})
	t.Run("returns a copy", func(t *testing.T) {
		got := ShuffledCopy(items, 1)
		if len(got) > 0 && &got[0] == &items[0] {
			t.Fatal("ShuffledCopy phải trả về slice mới, không dùng chung mảng nền")
		}
	})
	t.Run("empty", func(t *testing.T) {
		if got := ShuffledCopy(nil, 1); len(got) != 0 {
			t.Fatalf("ShuffledCopy(nil) = %v, want rỗng", got)
		}
	})
}

func TestHMAC(t *testing.T) {
	const fox = "The quick brown fox jumps over the lazy dog"
	const foxSig = "f7bc83f430538424b13298e6aa6fb143ef4d59a14946175997479dbc2d1a3cd8" // vector chuẩn (Wikipedia)

	t.Run("known vector", func(t *testing.T) {
		if got := SignHMAC("key", fox); got != foxSig {
			t.Errorf("SignHMAC = %q, want %q", got, foxSig)
		}
	})
	t.Run("empty", func(t *testing.T) {
		want := "b613679a0814d9ec772f95d778c35fc5ff1697c493715653c6c712144292c5ad"
		if got := SignHMAC("", ""); got != want {
			t.Errorf("SignHMAC(\"\", \"\") = %q, want %q", got, want)
		}
	})

	verifyTests := []struct {
		name, secret, msg, sig string
		want                   bool
	}{
		{"valid", "key", fox, foxSig, true},
		{"valid uppercase", "key", fox, strings.ToUpper(foxSig), true},
		{"wrong secret", "kez", fox, foxSig, false},
		{"tampered message", "key", fox + ".", foxSig, false},
		{"truncated sig", "key", fox, foxSig[:62], false},
		{"not hex", "key", fox, strings.Repeat("z", 64), false},
		{"empty sig", "key", fox, "", false},
	}
	for _, tt := range verifyTests {
		t.Run("verify "+tt.name, func(t *testing.T) {
			if got := VerifyHMAC(tt.secret, tt.msg, tt.sig); got != tt.want {
				t.Errorf("VerifyHMAC(%q, ..., %q) = %v, want %v", tt.secret, tt.sig, got, tt.want)
			}
		})
	}
}

func TestParseFlexibleDate(t *testing.T) {
	ict := time.FixedZone("ICT", 7*3600)
	want0905 := time.Date(2026, 12, 19, 9, 5, 0, 0, ict)
	tests := []struct {
		in      string
		want    time.Time
		wantErr bool
	}{
		{"2026-12-19T09:05:00+07:00", want0905, false},
		{"2026-12-19T02:05:00Z", want0905, false},
		{"2026-12-19 09:05:00", want0905, false},
		{"2026-12-19 09:05", want0905, false},
		{"  2026-12-19  ", time.Date(2026, 12, 19, 0, 0, 0, 0, ict), false},
		{"19/12/2026", time.Date(2026, 12, 19, 0, 0, 0, 0, ict), false},
		{"1797650100", time.Unix(1797650100, 0), false},
		{"12/19/2026", time.Time{}, true}, // tháng 19 không tồn tại
		{"2026-13-01", time.Time{}, true},
		{"hôm qua", time.Time{}, true},
		{"12345", time.Time{}, true},
		{"", time.Time{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := ParseFlexibleDate(tt.in, ict)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseFlexibleDate(%q) error = %v, wantErr %v", tt.in, err, tt.wantErr)
			}
			if !tt.wantErr && !got.Equal(tt.want) {
				t.Errorf("ParseFlexibleDate(%q) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
	t.Run("unix result in loc", func(t *testing.T) {
		got, err := ParseFlexibleDate("1797650100", ict)
		if err != nil || got.Location() != ict {
			t.Errorf("unix timestamp phải được chuyển sang loc, got %v (err %v)", got, err)
		}
	})
}

func TestToken(t *testing.T) {
	secret := []byte("s3cr3t")
	now := time.Date(2026, 12, 19, 9, 0, 0, 0, time.UTC)
	exp := now.Add(time.Hour)

	t.Run("exact format", func(t *testing.T) {
		got := MakeToken("user-42", exp, secret)
		payload, _, ok := strings.Cut(got, ".")
		if !ok {
			t.Fatalf("MakeToken = %q, thiếu dấu '.'", got)
		}
		body, err := base64.RawURLEncoding.DecodeString(payload)
		if err != nil {
			t.Fatalf("payload không phải RawURLEncoding: %v", err)
		}
		if want := `{"sub":"user-42","exp":1797674400}`; string(body) != want {
			t.Errorf("payload JSON = %s, want %s", body, want)
		}
	})

	valid := MakeToken("user-42", exp, secret)
	payload, sig, _ := strings.Cut(valid, ".")
	otherPayload := MakeToken("admin", exp, secret)
	forged, _, _ := strings.Cut(otherPayload, ".")

	tests := []struct {
		name    string
		token   string
		now     time.Time
		secret  []byte
		wantSub string
		wantErr bool
	}{
		{"valid", valid, now, secret, "user-42", false},
		{"one second before exp", valid, exp.Add(-time.Second), secret, "user-42", false},
		{"expired at exp", valid, exp, secret, "", true},
		{"expired after", valid, exp.Add(time.Minute), secret, "", true},
		{"wrong secret", valid, now, []byte("other"), "", true},
		{"swapped payload", forged + "." + sig, now, secret, "", true},
		{"no dot", payload, now, secret, "", true},
		{"three parts", valid + ".x", now, secret, "", true},
		{"bad base64 sig", payload + ".!!!", now, secret, "", true},
		{"empty", "", now, secret, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.token == "" && tt.name != "empty" {
				t.Fatal("MakeToken trả về chuỗi rỗng")
			}
			sub, err := ParseToken(tt.token, tt.now, tt.secret)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseToken(%q) error = %v, wantErr %v", tt.token, err, tt.wantErr)
			}
			if sub != tt.wantSub {
				t.Errorf("ParseToken() sub = %q, want %q", sub, tt.wantSub)
			}
		})
	}

	t.Run("signed garbage payload", func(t *testing.T) {
		// Payload không phải JSON nhưng chữ ký hợp lệ → vẫn phải báo lỗi.
		p := base64.RawURLEncoding.EncodeToString([]byte("not json"))
		if _, err := ParseToken(p+"."+signForTest(p, secret), now, secret); err == nil {
			t.Error("ParseToken phải lỗi khi payload không phải JSON")
		}
	})
}

// signForTest ký payload theo đúng quy tắc của bài 8 (độc lập với lời giải).
func signForTest(payload string, secret []byte) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
