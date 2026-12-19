package fileio

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

func TestCountLines(t *testing.T) {
	tests := []struct {
		name, in string
		want     int
	}{
		{"rỗng", "", 0},
		{"một dòng không newline", "abc", 1},
		{"có newline cuối", "a\nb\n", 2},
		{"không newline cuối", "a\nb\nc", 3},
		{"dòng trống ở giữa", "a\n\nb\n", 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CountLines(strings.NewReader(tt.in))
			if err != nil || got != tt.want {
				t.Errorf("CountLines(%q) = %d, %v; muốn %d, nil", tt.in, got, err, tt.want)
			}
		})
	}
}

func TestWordFrequency(t *testing.T) {
	tests := []struct {
		name, in string
		want     map[string]int
	}{
		{"rỗng", "", map[string]int{}},
		{"hoa thường", "Go go GOPHER", map[string]int{"go": 2, "gopher": 1}},
		{"nhiều khoảng trắng", "  a\tb\n\na  ", map[string]int{"a": 2, "b": 1}},
		{"tiếng Việt", "Xin chào xin", map[string]int{"xin": 2, "chào": 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := WordFrequency(strings.NewReader(tt.in))
			if err != nil {
				t.Fatalf("lỗi không mong muốn: %v", err)
			}
			if got == nil {
				t.Fatalf("WordFrequency(%q) trả nil map; muốn map (có thể rỗng)", tt.in)
			}
			if !maps.Equal(got, tt.want) {
				t.Errorf("WordFrequency(%q) = %v; muốn %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestGrepLines(t *testing.T) {
	tests := []struct {
		name, in, pattern, wantOut string
		wantN                      int
	}{
		{"hai dòng khớp", "a\nerror x\nb\nerror y", "error", "2:error x\n4:error y\n", 2},
		{"không khớp", "a\nb\n", "zzz", "", 0},
		{"khớp tất cả", "go\ngo\n", "go", "1:go\n2:go\n", 2},
		{"phân biệt hoa thường", "Error\nerror\n", "error", "2:error\n", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			n, err := GrepLines(strings.NewReader(tt.in), &buf, tt.pattern)
			if err != nil {
				t.Fatalf("lỗi không mong muốn: %v", err)
			}
			if n != tt.wantN || buf.String() != tt.wantOut {
				t.Errorf("GrepLines = %d, %q; muốn %d, %q", n, buf.String(), tt.wantN, tt.wantOut)
			}
		})
	}
}

// limitedWriter chỉ nhận tối đa cap byte, sau đó báo lỗi — mô phỏng đĩa đầy.
type limitedWriter struct {
	buf bytes.Buffer
	cap int
}

func (l *limitedWriter) Write(p []byte) (int, error) {
	room := l.cap - l.buf.Len()
	if len(p) <= room {
		return l.buf.Write(p)
	}
	l.buf.Write(p[:room])
	return room, errors.New("disk full")
}

func TestNewCountingWriter(t *testing.T) {
	t.Run("đếm và chuyển tiếp", func(t *testing.T) {
		var buf bytes.Buffer
		cw, count := NewCountingWriter(&buf)
		if cw == nil || count == nil {
			t.Fatal("NewCountingWriter trả nil")
		}
		fmt.Fprint(cw, "hello")
		fmt.Fprint(cw, ", thế giới") // "ế" và "ớ" mỗi ký tự 3 byte
		if buf.String() != "hello, thế giới" {
			t.Errorf("buf = %q; muốn %q", buf.String(), "hello, thế giới")
		}
		if got, want := count(), int64(len("hello, thế giới")); got != want {
			t.Errorf("count() = %d; muốn %d", got, want)
		}
	})
	t.Run("chỉ đếm byte ghi thành công", func(t *testing.T) {
		lw := &limitedWriter{cap: 3}
		cw, count := NewCountingWriter(lw)
		if cw == nil || count == nil {
			t.Fatal("NewCountingWriter trả nil")
		}
		n, err := cw.Write([]byte("abcdef"))
		if err == nil || n != 3 {
			t.Errorf("Write = %d, %v; muốn 3, lỗi khác nil", n, err)
		}
		if count() != 3 {
			t.Errorf("count() = %d; muốn 3", count())
		}
	})
}

func TestWriteFileAtomic(t *testing.T) {
	t.Run("tạo mới và ghi đè", func(t *testing.T) {
		dir := t.TempDir() // tự dọn sau test
		p := filepath.Join(dir, "config.json")
		for _, content := range []string{`{"v":1}`, `{"v":2}`} {
			if err := WriteFileAtomic(p, []byte(content)); err != nil {
				t.Fatalf("WriteFileAtomic lỗi: %v", err)
			}
			got, err := os.ReadFile(p)
			if err != nil {
				t.Fatalf("không đọc được file: %v", err)
			}
			if string(got) != content {
				t.Errorf("nội dung = %q; muốn %q", got, content)
			}
		}
		entries, _ := os.ReadDir(dir)
		if len(entries) != 1 {
			var names []string
			for _, e := range entries {
				names = append(names, e.Name())
			}
			t.Errorf("thư mục còn %v; muốn chỉ có config.json (không sót file tạm)", names)
		}
	})
	t.Run("thư mục không tồn tại => lỗi", func(t *testing.T) {
		p := filepath.Join(t.TempDir(), "khong", "co", "file.txt")
		if err := WriteFileAtomic(p, []byte("x")); err == nil {
			t.Error("muốn lỗi khi thư mục cha không tồn tại")
		}
	})
}

func sampleFS() fstest.MapFS {
	return fstest.MapFS{
		"a.go":            {Data: []byte("package a")},
		"b.txt":           {Data: []byte("hello")},
		"x/c.go":          {Data: []byte("package x")},
		"x/y/d.go":        {Data: []byte("package y")},
		".git/config.go":  {Data: []byte("ẩn")},
		"x/.cache/e.go":   {Data: []byte("ẩn")},
		"x/.hidden.go":    {Data: []byte("file ẩn nhưng không phải thư mục")},
		"docs/readme.txt": {Data: []byte("docs")},
	}
}

func TestFindFiles(t *testing.T) {
	tests := []struct {
		ext  string
		want []string
	}{
		{".go", []string{"a.go", "x/.hidden.go", "x/c.go", "x/y/d.go"}},
		{".txt", []string{"b.txt", "docs/readme.txt"}},
		{".rs", nil},
	}
	for _, tt := range tests {
		t.Run(tt.ext, func(t *testing.T) {
			got, err := FindFiles(sampleFS(), tt.ext)
			if err != nil {
				t.Fatalf("lỗi không mong muốn: %v", err)
			}
			if len(got) == 0 && len(tt.want) == 0 {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("FindFiles(%q) = %v; muốn %v", tt.ext, got, tt.want)
			}
		})
	}
}

func TestTail(t *testing.T) {
	tests := []struct {
		name, in string
		n        int
		want     []string
	}{
		{"2 dòng cuối", "1\n2\n3\n4\n", 2, []string{"3", "4"}},
		{"n lớn hơn số dòng", "a\nb", 5, []string{"a", "b"}},
		{"n bằng số dòng", "a\nb\nc", 3, []string{"a", "b", "c"}},
		{"n = 1", "a\nb\nc", 1, []string{"c"}},
		{"n = 0", "a\nb", 0, nil},
		{"input rỗng", "", 3, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Tail(strings.NewReader(tt.in), tt.n)
			if err != nil {
				t.Fatalf("lỗi không mong muốn: %v", err)
			}
			if len(got) == 0 && len(tt.want) == 0 {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Tail(%q, %d) = %q; muốn %q", tt.in, tt.n, got, tt.want)
			}
		})
	}
	t.Run("input lớn", func(t *testing.T) {
		var sb strings.Builder
		for i := 1; i <= 100_000; i++ {
			fmt.Fprintln(&sb, i)
		}
		got, err := Tail(strings.NewReader(sb.String()), 3)
		want := []string{"99998", "99999", "100000"}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("Tail(1..100000, 3) = %q, %v; muốn %q", got, err, want)
		}
	})
}

func TestBuildIndex(t *testing.T) {
	fsys := fstest.MapFS{
		"a.txt":       {Data: []byte("Go is fun")},
		"d/b.txt":     {Data: []byte("go GO\ngo")},
		"d/c.md":      {Data: []byte("go markdown bị bỏ qua")},
		".git/x.txt":  {Data: []byte("go ẩn")},
		"z/empty.txt": {Data: nil},
	}
	got, err := BuildIndex(fsys)
	if err != nil {
		t.Fatalf("lỗi không mong muốn: %v", err)
	}
	want := map[string][]string{
		"go":  {"a.txt", "d/b.txt"},
		"is":  {"a.txt"},
		"fun": {"a.txt"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("BuildIndex = %v; muốn %v", got, want)
	}
}
