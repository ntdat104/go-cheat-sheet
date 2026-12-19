//go:build solution

// Package collections — lời giải mẫu chặng 02. Chỉ xem sau khi đã tự làm!
//
//	go test -tags solution ./exercises/02_collections/
package collections

import (
	"cmp"
	"maps"
	"slices"
	"strings"
)

// Reverse: cấp phát slice mới đúng kích thước, điền theo chỉ số đối xứng.
// (Cách ngắn hơn: r := slices.Clone(s); slices.Reverse(r); return r.)
func Reverse(s []int) []int {
	out := make([]int, len(s))
	for i, v := range s {
		out[len(s)-1-i] = v
	}
	return out
}

// Unique: map làm set; struct{} không tốn bộ nhớ cho value.
func Unique(s []int) []int {
	seen := make(map[int]struct{}, len(s))
	out := make([]int, 0, len(s))
	for _, v := range s {
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}

// ReverseString: đảo trên []rune để không cắt đôi ký tự UTF-8 nhiều byte.
func ReverseString(s string) string {
	rs := []rune(s)
	for i, j := 0, len(rs)-1; i < j; i, j = i+1, j-1 {
		rs[i], rs[j] = rs[j], rs[i]
	}
	return string(rs)
}

// WordFreq: zero value của int giúp m[w]++ không cần kiểm tra tồn tại.
func WordFreq(text string) map[string]int {
	m := make(map[string]int)
	for _, w := range strings.Fields(text) {
		m[strings.ToLower(w)]++
	}
	return m
}

// Chunk: s[lo:hi:hi] giới hạn cap của mỗi chunk => append vào chunk sẽ cấp phát mảng mới,
// không ghi đè phần tử của chunk sau (vốn dùng chung backing array với s).
func Chunk(s []int, size int) [][]int {
	if size <= 0 {
		return nil
	}
	out := make([][]int, 0, (len(s)+size-1)/size)
	for lo := 0; lo < len(s); lo += size {
		hi := min(lo+size, len(s))
		out = append(out, s[lo:hi:hi])
	}
	return out
}

// Transpose: kết quả có C hàng, mỗi hàng R phần tử.
func Transpose(m [][]int) [][]int {
	if len(m) == 0 || len(m[0]) == 0 {
		return [][]int{}
	}
	rows, cols := len(m), len(m[0])
	out := make([][]int, cols)
	for c := range cols {
		out[c] = make([]int, rows)
		for r := range rows {
			out[c][r] = m[r][c]
		}
	}
	return out
}

// TopKWords: tái sử dụng WordFreq, sắp xếp theo 2 tiêu chí bằng cmp.Or (Go 1.22):
// cmp.Or trả về giá trị khác 0 đầu tiên => tiêu chí phụ chỉ dùng khi tiêu chí chính hòa.
func TopKWords(text string, k int) []string {
	if k <= 0 {
		return nil
	}
	freq := WordFreq(text)
	words := slices.Collect(maps.Keys(freq))
	slices.SortFunc(words, func(a, b string) int {
		return cmp.Or(
			cmp.Compare(freq[b], freq[a]), // tần suất giảm dần
			cmp.Compare(a, b),             // từ điển tăng dần
		)
	})
	if len(words) > k {
		words = words[:k]
	}
	return words
}
