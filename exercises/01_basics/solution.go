//go:build solution

// Package basics — lời giải mẫu chặng 01. Chỉ xem sau khi đã tự làm!
//
//	go test -tags solution ./exercises/01_basics/
package basics

import (
	"fmt"
	"math"
	"strconv"
)

// Abs: early return cho trường hợp âm.
func Abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// FizzBuzz: case "hẹp" nhất (chia hết cho 15) phải đứng đầu.
func FizzBuzz(n int) string {
	switch {
	case n%15 == 0:
		return "FizzBuzz"
	case n%3 == 0:
		return "Fizz"
	case n%5 == 0:
		return "Buzz"
	default:
		return strconv.Itoa(n) // string(n) sẽ cho ra ký tự Unicode, không phải chữ số!
	}
}

// Grade: guard clause trước, sau đó switch không điều kiện từ cao xuống thấp.
func Grade(score int) string {
	if score < 0 || score > 100 {
		return "invalid"
	}
	switch {
	case score >= 90:
		return "A"
	case score >= 80:
		return "B"
	case score >= 70:
		return "C"
	case score >= 50:
		return "D"
	default:
		return "F"
	}
}

// SumDigits: % của số âm trong Go cũng âm (-56 % 10 == -6) nên lấy Abs trước.
func SumDigits(n int) int {
	n = Abs(n)
	sum := 0
	for n > 0 {
		sum += n % 10
		n /= 10
	}
	return sum
}

// IsPrime: thử chia các số lẻ tới căn bậc hai.
func IsPrime(n int) bool {
	if n < 2 {
		return false
	}
	if n%2 == 0 {
		return n == 2
	}
	for i := 3; i*i <= n; i += 2 {
		if n%i == 0 {
			return false
		}
	}
	return true
}

// ToInt8: kiểm tra phạm vi trước, vì chuyển kiểu số nguyên không bao giờ báo lỗi.
func ToInt8(n int) (int8, bool) {
	if n < math.MinInt8 || n > math.MaxInt8 {
		return 0, false
	}
	return int8(n), true
}

// CollatzSteps: vòng for kiểu while với guard đầu vào.
func CollatzSteps(n int) int {
	if n <= 0 {
		return -1
	}
	steps := 0
	for n != 1 {
		if n%2 == 0 {
			n /= 2
		} else {
			n = 3*n + 1
		}
		steps++
	}
	return steps
}

// Đơn vị kích thước tạo bằng iota: bỏ qua 0, mỗi bậc nhân 1024.
const (
	_  = iota
	KB = 1 << (10 * iota)
	MB
	GB
	TB
)

// HumanSize: duyệt các đơn vị từ lớn tới nhỏ, chọn đơn vị đầu tiên mà n >= đơn vị.
func HumanSize(n int64) string {
	if n < 0 {
		return "invalid"
	}
	units := []struct {
		size int64
		name string
	}{{TB, "TB"}, {GB, "GB"}, {MB, "MB"}, {KB, "KB"}}
	for _, u := range units {
		if n >= u.size {
			return fmt.Sprintf("%.1f %s", float64(n)/float64(u.size), u.name)
		}
	}
	return fmt.Sprintf("%d B", n)
}
