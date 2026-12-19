package main

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func TestNormalize(t *testing.T) {
	tests := map[string]string{
		"Go":      "go",
		"Go,":     "go",
		"(hello)": "hello",
		"don't":   "don't",
		"---":     "",
		"Việt":    "việt",
		"2007.":   "2007",
	}
	for in, want := range tests {
		t.Run(in, func(t *testing.T) {
			if got := normalize(in); got != want {
				t.Errorf("normalize(%q) = %q, muốn %q", in, got, want)
			}
		})
	}
}

func TestCountReader(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want map[string]int
	}{
		{"rỗng", "", map[string]int{}},
		{"cơ bản", "go Go GO! rust", map[string]int{"go": 3, "rust": 1}},
		{"nhiều dòng & tab", "a\tb\n\nb  c\r\nc c", map[string]int{"a": 1, "b": 2, "c": 3}},
		{"chỉ dấu câu", "... --- !!!", map[string]int{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CountReader(strings.NewReader(tt.in))
			if err != nil {
				t.Fatalf("lỗi không mong đợi: %v", err)
			}
			if !maps.Equal(got, tt.want) {
				t.Errorf("CountReader(%q) = %v, muốn %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestTopN(t *testing.T) {
	counts := map[string]int{"b": 2, "a": 2, "c": 5, "d": 1}
	tests := []struct {
		n    int
		want []WordCount
	}{
		{2, []WordCount{{"c", 5}, {"a", 2}}},
		{0, []WordCount{{"c", 5}, {"a", 2}, {"b", 2}, {"d", 1}}},
		{10, []WordCount{{"c", 5}, {"a", 2}, {"b", 2}, {"d", 1}}},
	}
	for _, tt := range tests {
		if got := TopN(counts, tt.n); !slices.Equal(got, tt.want) {
			t.Errorf("TopN(n=%d) = %v, muốn %v", tt.n, got, tt.want)
		}
	}
}

func testFS() fstest.MapFS {
	return fstest.MapFS{
		"a.txt":     {Data: []byte("go go rust")},
		"b.txt":     {Data: []byte("Go, python. GO")},
		"dir/c.txt": {Data: []byte("rust zig")},
	}
}

func TestCountFiles(t *testing.T) {
	want := map[string]int{"go": 4, "rust": 2, "python": 1, "zig": 1}
	for _, workers := range []int{0, 1, 2, 8} { // kết quả phải giống nhau với mọi số worker
		got, err := CountFiles(context.Background(), testFS(), []string{"a.txt", "b.txt", "dir/c.txt"}, workers)
		if err != nil {
			t.Fatalf("workers=%d: lỗi %v", workers, err)
		}
		if !maps.Equal(got, want) {
			t.Errorf("workers=%d: %v, muốn %v", workers, got, want)
		}
	}
}

func TestCountFilesMissing(t *testing.T) {
	got, err := CountFiles(context.Background(), testFS(), []string{"a.txt", "nope.txt"}, 2)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("muốn lỗi fs.ErrNotExist, nhận %v", err)
	}
	if got["go"] != 2 { // file đọc được vẫn được đếm
		t.Errorf("go = %d, muốn 2", got["go"])
	}
}

func TestCountFilesCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	names := make([]string, 100)
	for i := range names {
		names[i] = "a.txt"
	}
	_, err := CountFiles(ctx, testFS(), names, 4)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("muốn context.Canceled, nhận %v", err)
	}
}

func TestRunWithFiles(t *testing.T) {
	dir := t.TempDir() // tự xoá sau test
	p1 := filepath.Join(dir, "1.txt")
	p2 := filepath.Join(dir, "2.txt")
	os.WriteFile(p1, []byte("xin chào xin chào go"), 0o644)
	os.WriteFile(p2, []byte("go go go"), 0o644)

	var out, errOut bytes.Buffer
	code := run(context.Background(), []string{"-top", "2", "-workers", "2", p1, p2}, &out, &errOut)
	if code != 0 {
		t.Fatalf("exit code %d, stderr: %s", code, errOut.String())
	}
	s := out.String()
	for _, want := range []string{"go", "4", "chào", "2 file, 8 từ, 3 từ khác nhau"} {
		if !strings.Contains(s, want) {
			t.Errorf("output thiếu %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, "xin") { // chào và xin cùng 2 lần, "chào" < "xin" nên xin bị cắt
		t.Errorf("-top 2 nhưng in ra hơn 2 từ:\n%s", s)
	}
}

func TestRunSample(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run(context.Background(), []string{"-top", "3"}, &out, &errOut); code != 0 {
		t.Fatalf("exit code %d, stderr: %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "file mẫu nhúng") {
		t.Errorf("không dùng dữ liệu mẫu:\n%s", out.String())
	}
}

func TestRunErrors(t *testing.T) {
	tests := []struct {
		name string
		args []string
		code int
	}{
		{"flag sai", []string{"-bogus"}, 2},
		{"workers 0", []string{"-workers", "0"}, 2},
		{"file không tồn tại", []string{filepath.Join(t.TempDir(), "missing.txt")}, 1},
		{"help", []string{"-h"}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			if code := run(context.Background(), tt.args, &out, &errOut); code != tt.code {
				t.Errorf("exit code = %d, muốn %d (stderr: %s)", code, tt.code, errOut.String())
			}
		})
	}
}

func BenchmarkCountReader(b *testing.B) {
	data := strings.Repeat("the quick brown fox jumps over the lazy dog\n", 1000)
	for b.Loop() { // Go 1.24+
		CountReader(strings.NewReader(data))
	}
}
