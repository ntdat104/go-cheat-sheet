package basics

import (
	"fmt"
	"testing"
)

func TestAbs(t *testing.T) {
	tests := []struct{ in, want int }{
		{-5, 5}, {3, 3}, {0, 0}, {-1, 1}, {1 << 40, 1 << 40},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.in), func(t *testing.T) {
			if got := Abs(tt.in); got != tt.want {
				t.Errorf("Abs(%d) = %d, muốn %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestFizzBuzz(t *testing.T) {
	tests := []struct {
		in   int
		want string
	}{
		{1, "1"}, {3, "Fizz"}, {5, "Buzz"}, {15, "FizzBuzz"}, {30, "FizzBuzz"},
		{9, "Fizz"}, {10, "Buzz"}, {7, "7"}, {65, "Buzz"}, {-1, "-1"},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.in), func(t *testing.T) {
			if got := FizzBuzz(tt.in); got != tt.want {
				t.Errorf("FizzBuzz(%d) = %q, muốn %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestGrade(t *testing.T) {
	tests := []struct {
		in   int
		want string
	}{
		{100, "A"}, {90, "A"}, {89, "B"}, {80, "B"}, {75, "C"}, {50, "D"},
		{49, "F"}, {0, "F"}, {-1, "invalid"}, {101, "invalid"},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.in), func(t *testing.T) {
			if got := Grade(tt.in); got != tt.want {
				t.Errorf("Grade(%d) = %q, muốn %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestSumDigits(t *testing.T) {
	tests := []struct{ in, want int }{
		{1234, 10}, {-56, 11}, {0, 0}, {9, 9}, {1000000, 1}, {99999, 45},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.in), func(t *testing.T) {
			if got := SumDigits(tt.in); got != tt.want {
				t.Errorf("SumDigits(%d) = %d, muốn %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestIsPrime(t *testing.T) {
	tests := []struct {
		in   int
		want bool
	}{
		{-7, false}, {0, false}, {1, false}, {2, true}, {3, true}, {4, false},
		{9, false}, {25, false}, {97, true}, {7919, true}, {7917, false},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.in), func(t *testing.T) {
			if got := IsPrime(tt.in); got != tt.want {
				t.Errorf("IsPrime(%d) = %v, muốn %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestToInt8(t *testing.T) {
	tests := []struct {
		in     int
		want   int8
		wantOK bool
	}{
		{100, 100, true}, {127, 127, true}, {-128, -128, true}, {0, 0, true},
		{128, 0, false}, {200, 0, false}, {-129, 0, false}, {-42, -42, true},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.in), func(t *testing.T) {
			got, ok := ToInt8(tt.in)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("ToInt8(%d) = (%d, %v), muốn (%d, %v)", tt.in, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestCollatzSteps(t *testing.T) {
	tests := []struct{ in, want int }{
		{1, 0}, {2, 1}, {6, 8}, {7, 16}, {27, 111}, {0, -1}, {-5, -1},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.in), func(t *testing.T) {
			if got := CollatzSteps(tt.in); got != tt.want {
				t.Errorf("CollatzSteps(%d) = %d, muốn %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestHumanSize(t *testing.T) {
	const k = 1024
	tests := []struct {
		in   int64
		want string
	}{
		{0, "0 B"},
		{512, "512 B"},
		{1023, "1023 B"},
		{1024, "1.0 KB"},
		{1536, "1.5 KB"},
		{k * k, "1.0 MB"},
		{5 * k * k * k / 2, "2.5 GB"},
		{5 * k * k * k * k, "5.0 TB"},
		{k * k * k * k * k, "1024.0 TB"},
		{-1, "invalid"},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.in), func(t *testing.T) {
			if got := HumanSize(tt.in); got != tt.want {
				t.Errorf("HumanSize(%d) = %q, muốn %q", tt.in, got, tt.want)
			}
		})
	}
}
