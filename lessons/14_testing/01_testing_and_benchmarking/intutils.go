package main

import "strings"

// IntMin trả về số nhỏ hơn trong hai số — đây là hàm được test trong bài gốc.
// Thực tế code cần test nằm ở file như intutils.go, test nằm ở intutils_test.go
// (cùng package). Ở bài này test nằm trong main_test.go cho khớp gobyexample.
func IntMin(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// JoinPlus nối chuỗi bằng toán tử + trong vòng lặp — O(n²) vì mỗi lần
// nối lại cấp phát chuỗi mới. Dùng để so sánh benchmark.
func JoinPlus(parts []string) string {
	s := ""
	for i, p := range parts {
		if i > 0 {
			s += ","
		}
		s += p
	}
	return s
}

// JoinBuilder nối chuỗi bằng strings.Builder — cấp phát ít hơn nhiều.
func JoinBuilder(parts []string) string {
	var sb strings.Builder
	for i, p := range parts {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString(p)
	}
	return sb.String()
}
