package mastery

import (
	"slices"
	"strings"
	"testing"
	"time"
	"unsafe"
)

type sampleUser struct {
	ID       int    `json:"id"`
	Name     string `json:"name,omitempty"`
	Email    string `json:",omitempty"`
	Password string `json:"-"`
	Age      int
	secret   string
}

func TestJSONFieldNames(t *testing.T) {
	tests := []struct {
		name string
		in   any
		want []string
	}{
		{"struct", sampleUser{}, []string{"id", "name", "Email", "Age"}},
		{"pointer", &sampleUser{}, []string{"id", "name", "Email", "Age"}},
		{"empty struct", struct{}{}, []string{}},
		{"not struct", 42, nil},
		{"nil", nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := JSONFieldNames(tt.in)
			if !slices.Equal(got, tt.want) || (got == nil) != (tt.want == nil) {
				t.Errorf("JSONFieldNames(%T) = %#v, muốn %#v", tt.in, got, tt.want)
			}
		})
	}
}

func TestSetField(t *testing.T) {
	t.Run("set string", func(t *testing.T) {
		var u sampleUser
		if err := SetField(&u, "Name", "An"); err != nil || u.Name != "An" {
			t.Errorf("SetField Name: err=%v, Name=%q; muốn nil, \"An\"", err, u.Name)
		}
	})
	t.Run("set int", func(t *testing.T) {
		var u sampleUser
		if err := SetField(&u, "Age", 30); err != nil || u.Age != 30 {
			t.Errorf("SetField Age: err=%v, Age=%d; muốn nil, 30", err, u.Age)
		}
	})
	errCases := []struct {
		name  string
		ptr   any
		field string
		value any
	}{
		{"không phải pointer", sampleUser{}, "Name", "x"},
		{"pointer nil", (*sampleUser)(nil), "Name", "x"},
		{"pointer tới int", new(int), "Name", "x"},
		{"field không tồn tại", &sampleUser{}, "Nope", "x"},
		{"field unexported", &sampleUser{}, "secret", "x"},
		{"sai kiểu", &sampleUser{}, "Age", "ba mươi"},
		{"value nil", &sampleUser{}, "Name", nil},
	}
	for _, tt := range errCases {
		t.Run("lỗi/"+tt.name, func(t *testing.T) {
			if err := SetField(tt.ptr, tt.field, tt.value); err == nil {
				t.Errorf("SetField(%T, %q, %#v) = nil, muốn có lỗi", tt.ptr, tt.field, tt.value)
			}
		})
	}
}

func TestJoinWords(t *testing.T) {
	tests := []struct {
		words []string
		sep   string
	}{
		{nil, ","},
		{[]string{"go"}, ","},
		{[]string{"a", "b", "c"}, "-"},
		{[]string{"xin", "chào", "thế giới"}, ", "},
		{[]string{"", "", ""}, "|"},
		{[]string{"a", "b"}, ""},
	}
	for _, tt := range tests {
		want := strings.Join(tt.words, tt.sep)
		t.Run(want, func(t *testing.T) {
			if got := JoinWords(tt.words, tt.sep); got != want {
				t.Errorf("JoinWords(%q, %q) = %q, muốn %q", tt.words, tt.sep, got, want)
			}
		})
	}
	t.Run("tối đa 1 lần cấp phát", func(t *testing.T) {
		words := strings.Fields(strings.Repeat("gopher ", 100))
		allocs := testing.AllocsPerRun(50, func() { _ = JoinWords(words, " ") })
		if allocs > 1 {
			t.Errorf("JoinWords cấp phát %.0f lần, muốn <= 1 (dùng Builder.Grow)", allocs)
		}
	})
}

func TestStructSize(t *testing.T) {
	b := FieldSpec{"bool", 1, 1}
	i16 := FieldSpec{"int16", 2, 2}
	i32 := FieldSpec{"int32", 4, 4}
	i64 := FieldSpec{"int64", 8, 8}
	str := FieldSpec{"string", 16, 8}

	// So với compiler thật để chắc test đúng.
	type bad struct {
		A bool
		B int64
		C bool
	}
	type good struct {
		B int64
		A bool
		C bool
	}
	type mixed struct {
		A bool
		B int16
		C int32
		D bool
		E string
	}

	tests := []struct {
		name   string
		fields []FieldSpec
		want   uintptr
	}{
		{"rỗng", nil, 0},
		{"một bool", []FieldSpec{b}, 1},
		{"bad", []FieldSpec{b, i64, b}, unsafe.Sizeof(bad{})},
		{"good", []FieldSpec{i64, b, b}, unsafe.Sizeof(good{})},
		{"mixed", []FieldSpec{b, i16, i32, b, str}, unsafe.Sizeof(mixed{})},
		{"ba bool", []FieldSpec{b, b, b}, 3},
		{"int32 + int16", []FieldSpec{i32, i16}, 8},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StructSize(tt.fields); got != tt.want {
				t.Errorf("StructSize(%v) = %d, muốn %d", tt.fields, got, tt.want)
			}
		})
	}
}

func TestNewClient(t *testing.T) {
	tests := []struct {
		name string
		opts []ClientOption
		want Client
	}{
		{"mặc định", nil, Client{DefaultBaseURL, DefaultRetries, DefaultTimeout}},
		{"base url", []ClientOption{WithBaseURL("https://api.example.com")},
			Client{"https://api.example.com", DefaultRetries, DefaultTimeout}},
		{"đủ option", []ClientOption{WithBaseURL("http://x"), WithRetries(0), WithTimeout(time.Second)},
			Client{"http://x", 0, time.Second}},
		{"giá trị không hợp lệ bị bỏ qua", []ClientOption{WithBaseURL(""), WithRetries(-1), WithTimeout(-time.Second)},
			Client{DefaultBaseURL, DefaultRetries, DefaultTimeout}},
		{"option sau ghi đè", []ClientOption{WithRetries(1), WithRetries(5)},
			Client{DefaultBaseURL, 5, DefaultTimeout}},
		{"option nil", []ClientOption{nil, WithRetries(7)},
			Client{DefaultBaseURL, 7, DefaultTimeout}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewClient(tt.opts...)
			if got == nil {
				t.Fatal("NewClient trả về nil")
			}
			if *got != tt.want {
				t.Errorf("NewClient = %+v, muốn %+v", *got, tt.want)
			}
		})
	}
}

func TestParallelSum(t *testing.T) {
	big := make([]int, 10_001)
	wantBig := 0
	for i := range big {
		big[i] = i
		wantBig += i
	}
	tests := []struct {
		name    string
		nums    []int
		workers int
		want    int
	}{
		{"rỗng", nil, 4, 0},
		{"1 worker", []int{1, 2, 3, 4, 5}, 1, 15},
		{"2 worker", []int{1, 2, 3, 4, 5}, 2, 15},
		{"worker > len", []int{1, 2, 3}, 10, 6},
		{"workers <= 0", []int{1, 2, 3}, 0, 6},
		{"số âm", []int{-5, 5, -10}, 3, -10},
		{"lớn", big, 7, wantBig},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParallelSum(tt.nums, tt.workers); got != tt.want {
				t.Errorf("ParallelSum(len=%d, %d) = %d, muốn %d", len(tt.nums), tt.workers, got, tt.want)
			}
		})
	}
}

type signup struct {
	Name     string `validate:"required,min=2,max=10"`
	Age      int    `validate:"min=18,max=130"`
	Email    string `validate:"required"`
	Nickname string
	internal string `validate:"required"`
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name string
		in   any
		want []string
	}{
		{"hợp lệ", signup{Name: "An", Age: 20, Email: "a@b.c"}, nil},
		{"pointer hợp lệ", &signup{Name: "Bình", Age: 30, Email: "b@c.d"}, nil},
		{"thiếu hết", signup{}, []string{"Name is required", "Name must be >= 2", "Age must be >= 18", "Email is required"}},
		{"tên ngắn", signup{Name: "A", Age: 18, Email: "x"}, []string{"Name must be >= 2"}},
		{"tên dài + già", signup{Name: "Nguyễn Văn An", Age: 200, Email: "x"}, []string{"Name must be <= 10", "Age must be <= 130"}},
		{"không phải struct", "hello", []string{"not a struct"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Validate(tt.in)
			if !slices.Equal(got, tt.want) {
				t.Errorf("Validate(%+v) =\n  %q\nmuốn\n  %q", tt.in, got, tt.want)
			}
		})
	}
}
