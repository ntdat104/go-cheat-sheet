//go:build solution

// Package utilities — LỜI GIẢI MẪU chặng 10. Chỉ xem sau khi đã tự làm exercises.go!
//
//	go test -tags solution ./exercises/10_stdlib_utilities/
package utilities

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Bài 1: Split → TrimSpace → Atoi; Atoi dùng base 10 nên "010" = 10.
func ParseIntList(s string) ([]int, error) {
	if strings.TrimSpace(s) == "" {
		return []int{}, nil
	}
	parts := strings.Split(s, ",")
	out := make([]int, 0, len(parts))
	for i, p := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil {
			return nil, fmt.Errorf("phần tử %d (%q): %w", i, p, err)
		}
		out = append(out, n)
	}
	return out, nil
}

// Mảng đánh chỉ số theo time.Weekday (Sunday = 0).
var vnWeekdays = [...]string{"Chủ Nhật", "Thứ Hai", "Thứ Ba", "Thứ Tư", "Thứ Năm", "Thứ Sáu", "Thứ Bảy"}

// Bài 2: Format không hỗ trợ tên thứ tiếng Việt → tự ghép phần tên thứ.
func FormatVN(t time.Time) string {
	return vnWeekdays[t.Weekday()] + ", " + t.Format("02/01/2006 15:04")
}

// dateOnly đưa về 00:00 UTC của ngày (theo Location gốc) để so sánh/lặp an toàn, không bị DST làm lệch.
func dateOnly(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// Bài 3: lặp từng ngày bằng AddDate (không cộng 24h vì DST có ngày 23/25h).
func BusinessDaysBetween(start, end time.Time) int {
	s, e := dateOnly(start), dateOnly(end)
	count := 0
	for d := s; d.Before(e); d = d.AddDate(0, 0, 1) {
		if wd := d.Weekday(); wd != time.Saturday && wd != time.Sunday {
			count++
		}
	}
	return count
}

// Bài 4: Query() trả về BẢN SAO → sửa xong phải gán lại RawQuery.
func SetQueryParam(rawURL, key, value string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	if u.Scheme == "" || u.Host == "" {
		return "", fmt.Errorf("không phải URL tuyệt đối: %q", rawURL)
	}
	q := u.Query()
	q.Set(key, value)
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// Bài 5: Clone để không sửa slice gốc; *rand.Rand riêng với seed cố định.
func ShuffledCopy(items []string, seed uint64) []string {
	out := slices.Clone(items)
	if out == nil {
		out = []string{}
	}
	r := rand.New(rand.NewPCG(seed, seed))
	r.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}

func hmacSHA256(secret, message []byte) []byte {
	mac := hmac.New(sha256.New, secret)
	mac.Write(message)
	return mac.Sum(nil)
}

// Bài 6
func SignHMAC(secret, message string) string {
	return hex.EncodeToString(hmacSHA256([]byte(secret), []byte(message)))
}

// hex.DecodeString chấp nhận cả chữ hoa; hmac.Equal so sánh constant-time.
func VerifyHMAC(secret, message, sigHex string) bool {
	got, err := hex.DecodeString(sigHex)
	if err != nil {
		return false
	}
	return hmac.Equal(got, hmacSHA256([]byte(secret), []byte(message)))
}

var flexibleLayouts = []string{
	time.RFC3339,
	time.DateTime,
	"2006-01-02 15:04",
	time.DateOnly,
	"02/01/2006",
}

// Bài 7: thử lần lượt layout; ParseInLocation dùng loc khi chuỗi không có offset,
// còn RFC3339 có offset thì offset trong chuỗi được ưu tiên.
func ParseFlexibleDate(s string, loc *time.Location) (time.Time, error) {
	s = strings.TrimSpace(s)
	for _, layout := range flexibleLayouts {
		if t, err := time.ParseInLocation(layout, s, loc); err == nil {
			return t, nil
		}
	}
	if len(s) >= 9 && strings.Trim(s, "0123456789") == "" {
		if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			return time.Unix(n, 0).In(loc), nil
		}
	}
	return time.Time{}, fmt.Errorf("không nhận diện được định dạng ngày: %q", s)
}

type tokenPayload struct {
	Sub string `json:"sub"`
	Exp int64  `json:"exp"`
}

var b64 = base64.RawURLEncoding

// Bài 8: payload = b64(JSON); signature = b64(HMAC(payload đã encode)).
func MakeToken(sub string, exp time.Time, secret []byte) string {
	body, _ := json.Marshal(tokenPayload{Sub: sub, Exp: exp.Unix()}) // struct đơn giản: không thể lỗi
	payload := b64.EncodeToString(body)
	sig := b64.EncodeToString(hmacSHA256(secret, []byte(payload)))
	return payload + "." + sig
}

// Kiểm tra CHỮ KÝ TRƯỚC rồi mới decode payload — không tin dữ liệu chưa xác thực.
func ParseToken(token string, now time.Time, secret []byte) (string, error) {
	payload, sigPart, ok := strings.Cut(token, ".")
	if !ok || strings.Contains(sigPart, ".") {
		return "", errors.New("token sai định dạng")
	}
	sig, err := b64.DecodeString(sigPart)
	if err != nil {
		return "", fmt.Errorf("chữ ký không hợp lệ: %w", err)
	}
	if !hmac.Equal(sig, hmacSHA256(secret, []byte(payload))) {
		return "", errors.New("sai chữ ký")
	}
	body, err := b64.DecodeString(payload)
	if err != nil {
		return "", fmt.Errorf("payload không hợp lệ: %w", err)
	}
	var p tokenPayload
	if err := json.Unmarshal(body, &p); err != nil {
		return "", fmt.Errorf("payload không phải JSON: %w", err)
	}
	if now.Unix() >= p.Exp {
		return "", errors.New("token đã hết hạn")
	}
	return p.Sub, nil
}
