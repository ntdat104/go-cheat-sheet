package collections

import (
	"fmt"
	"maps"
	"slices"
	"testing"
)

func TestReverse(t *testing.T) {
	tests := []struct {
		name    string
		in, out []int
	}{
		{"ba phần tử", []int{1, 2, 3}, []int{3, 2, 1}},
		{"chẵn", []int{1, 2, 3, 4}, []int{4, 3, 2, 1}},
		{"một", []int{7}, []int{7}},
		{"rỗng", []int{}, []int{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orig := slices.Clone(tt.in)
			got := Reverse(tt.in)
			if !slices.Equal(got, tt.out) || (got == nil && len(tt.in) > 0) {
				t.Errorf("Reverse(%v) = %v, muốn %v", orig, got, tt.out)
			}
			if !slices.Equal(tt.in, orig) {
				t.Errorf("Reverse đã sửa slice đầu vào: %v -> %v", orig, tt.in)
			}
		})
	}
}

func TestUnique(t *testing.T) {
	tests := []struct {
		name    string
		in, out []int
	}{
		{"có trùng", []int{3, 1, 3, 2, 1}, []int{3, 1, 2}},
		{"không trùng", []int{1, 2, 3}, []int{1, 2, 3}},
		{"toàn trùng", []int{5, 5, 5}, []int{5}},
		{"rỗng", nil, []int{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orig := slices.Clone(tt.in)
			got := Unique(tt.in)
			if !slices.Equal(got, tt.out) || (got == nil && len(tt.out) > 0) {
				t.Errorf("Unique(%v) = %v, muốn %v", orig, got, tt.out)
			}
			if !slices.Equal(tt.in, orig) {
				t.Errorf("Unique đã sửa slice đầu vào: %v -> %v", orig, tt.in)
			}
		})
	}
}

func TestReverseString(t *testing.T) {
	tests := []struct{ in, want string }{
		{"abc", "cba"},
		{"Việt Nam", "maN tệiV"},
		{"Hà Nội", "iộN àH"},
		{"Go😀", "😀oG"},
		{"x", "x"},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := ReverseString(tt.in); got != tt.want {
				t.Errorf("ReverseString(%q) = %q, muốn %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestWordFreq(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want map[string]int
	}{
		{"hoa thường", "Go go GO là", map[string]int{"go": 3, "là": 1}},
		{"nhiều khoảng trắng", "  a\tb  a\n", map[string]int{"a": 2, "b": 1}},
		{"một từ", "xin", map[string]int{"xin": 1}},
		{"rỗng", "", map[string]int{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := WordFreq(tt.in)
			if got == nil {
				t.Fatalf("WordFreq(%q) trả về nil map (chưa cài đặt?)", tt.in)
			}
			if !maps.Equal(got, tt.want) {
				t.Errorf("WordFreq(%q) = %v, muốn %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestChunk(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		size int
		want [][]int
	}{
		{"chia lẻ", []int{1, 2, 3, 4, 5}, 2, [][]int{{1, 2}, {3, 4}, {5}}},
		{"chia đều", []int{1, 2, 3, 4}, 2, [][]int{{1, 2}, {3, 4}}},
		{"size lớn", []int{1, 2}, 10, [][]int{{1, 2}}},
		{"size 1", []int{1, 2}, 1, [][]int{{1}, {2}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Chunk(tt.in, tt.size)
			if !slices.EqualFunc(got, tt.want, slices.Equal) || len(got) != len(tt.want) {
				t.Errorf("Chunk(%v, %d) = %v, muốn %v", tt.in, tt.size, got, tt.want)
			}
		})
	}

	t.Run("size không hợp lệ", func(t *testing.T) {
		for _, size := range []int{0, -1} {
			if got := Chunk([]int{1, 2}, size); got != nil {
				t.Errorf("Chunk(_, %d) = %v, muốn nil", size, got)
			}
		}
	})

	t.Run("chunk độc lập (không aliasing)", func(t *testing.T) {
		in := []int{1, 2, 3, 4}
		got := Chunk(in, 2)
		if len(got) != 2 {
			t.Fatalf("Chunk(%v, 2) có %d chunk, muốn 2", in, len(got))
		}
		_ = append(got[0], 99) // nếu chunk 0 còn cap, 99 sẽ ghi đè in[2] và chunk 1
		if !slices.Equal(in, []int{1, 2, 3, 4}) || got[1][0] != 3 {
			t.Errorf("append vào chunk đầu đã ghi đè dữ liệu: in=%v, chunk2=%v", in, got[1])
		}
	})
}

func TestTranspose(t *testing.T) {
	tests := []struct {
		name string
		in   [][]int
		want [][]int
	}{
		{"2x3", [][]int{{1, 2, 3}, {4, 5, 6}}, [][]int{{1, 4}, {2, 5}, {3, 6}}},
		{"vuông", [][]int{{1, 2}, {3, 4}}, [][]int{{1, 3}, {2, 4}}},
		{"1 hàng", [][]int{{1, 2, 3}}, [][]int{{1}, {2}, {3}}},
		{"1x1", [][]int{{9}}, [][]int{{9}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Transpose(tt.in)
			if len(got) != len(tt.want) || !slices.EqualFunc(got, tt.want, slices.Equal) {
				t.Errorf("Transpose(%v) = %v, muốn %v", tt.in, got, tt.want)
			}
		})
	}
	t.Run("rỗng", func(t *testing.T) {
		for _, in := range [][][]int{nil, {}, {{}}} {
			if got := Transpose(in); got == nil || len(got) != 0 {
				t.Errorf("Transpose(%v) = %#v, muốn slice rỗng không nil", in, got)
			}
		}
	})
}

func TestTopKWords(t *testing.T) {
	tests := []struct {
		text string
		k    int
		want []string
	}{
		{"b a c b a b", 2, []string{"b", "a"}},
		{"b a c b a b", 3, []string{"b", "a", "c"}},
		{"b a c b a b", 10, []string{"b", "a", "c"}},
		{"z y x", 2, []string{"x", "y"}},
		{"Go go rust Rust c", 2, []string{"go", "rust"}},
		{"a a b", 0, nil},
		{"", 3, []string{}},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%q/k=%d", tt.text, tt.k), func(t *testing.T) {
			got := TopKWords(tt.text, tt.k)
			if !slices.Equal(got, tt.want) {
				t.Errorf("TopKWords(%q, %d) = %q, muốn %q", tt.text, tt.k, got, tt.want)
			}
		})
	}
}
