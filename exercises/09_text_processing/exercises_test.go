package text

import (
	"reflect"
	"testing"
)

func TestReverse(t *testing.T) {
	tests := []struct{ in, want string }{
		{"", ""},
		{"a", "a"},
		{"abc", "cba"},
		{"Xin chào", "oàhc niX"},
		{"Việt Nam", "maN tệiV"},
		{"racecar", "racecar"},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := Reverse(tt.in); got != tt.want {
				t.Errorf("Reverse(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestTopWords(t *testing.T) {
	tests := []struct {
		name string
		text string
		n    int
		want []WordCount
	}{
		{"basic", "Go go GO! rust, Zig zig", 2, []WordCount{{"go", 3}, {"zig", 2}}},
		{"tie sorted by word", "b a c b a c", 3, []WordCount{{"a", 2}, {"b", 2}, {"c", 2}}},
		{"n larger than words", "one two", 10, []WordCount{{"one", 1}, {"two", 1}}},
		{"unicode", "Việt-Nam, việt NAM; phở", 2, []WordCount{{"nam", 2}, {"việt", 2}}},
		{"digits are words", "go1 go1 v2", 1, []WordCount{{"go1", 2}}},
		{"empty", "  ,,, ", 3, nil},
		{"n zero", "a b", 0, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TopWords(tt.text, tt.n)
			if len(got) == 0 && len(tt.want) == 0 {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("TopWords(%q, %d) = %v, want %v", tt.text, tt.n, got, tt.want)
			}
		})
	}
}

func TestFormatTable(t *testing.T) {
	tests := []struct {
		name string
		rows [][]string
		want string
	}{
		{"empty", nil, ""},
		{"single", [][]string{{"a"}}, "a\n"},
		{"vietnamese", [][]string{{"Món", "Giá"}, {"Phở bò", "45k"}},
			"Món    | Giá\nPhở bò | 45k\n"},
		{"ragged rows", [][]string{{"id", "name", "note"}, {"1", "An"}, {"22"}},
			"id | name | note\n1  | An   |     \n22 |      |     \n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FormatTable(tt.rows); got != tt.want {
				t.Errorf("FormatTable() =\n%q\nwant\n%q", got, tt.want)
			}
		})
	}
}

func TestExtractEmails(t *testing.T) {
	tests := []struct {
		name string
		text string
		want []string
	}{
		{"dedupe and lower", "Liên hệ: An@Go.dev, bob@x.io; an@go.dev", []string{"an@go.dev", "bob@x.io"}},
		{"plus and dots", "<a.b+tag@mail.example.com>", []string{"a.b+tag@mail.example.com"}},
		{"invalid ones", "x@y, @go.dev, a@b.c", nil},
		{"none", "không có email", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ExtractEmails(tt.text)
			if len(got) == 0 && len(tt.want) == 0 {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ExtractEmails(%q) = %q, want %q", tt.text, got, tt.want)
			}
		})
	}
}

func TestRenderReport(t *testing.T) {
	tests := []struct {
		name string
		in   Report
		want string
	}{
		{"two items", Report{"kho", []ReportItem{{"táo", 3}, {"lê", 2}}},
			"== KHO ==\n1. táo: 3\n2. lê: 2\nTổng: 5\n"},
		{"empty", Report{"trống trơn", nil}, "== TRỐNG TRƠN ==\n(trống)\nTổng: 0\n"},
		{"one item", Report{"x", []ReportItem{{"a<b>", 10}}}, "== X ==\n1. a<b>: 10\nTổng: 10\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := RenderReport(tt.in)
			if err != nil {
				t.Fatalf("RenderReport() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("RenderReport() =\n%q\nwant\n%q", got, tt.want)
			}
		})
	}
}

func TestParseConfig(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    Config
		wantErr bool
	}{
		{"defaults", `{"name":"api"}`, Config{Name: "api", Port: 8080}, false},
		{"full", `{"name":"web","port":9000,"debug":true,"tags":["a","b"]}`,
			Config{Name: "web", Port: 9000, Debug: true, Tags: []string{"a", "b"}}, false},
		{"unknown field", `{"name":"api","prot":80}`, Config{}, true},
		{"missing name", `{"port":80}`, Config{}, true},
		{"port too big", `{"name":"api","port":70000}`, Config{}, true},
		{"negative port", `{"name":"api","port":-1}`, Config{}, true},
		{"wrong type", `{"name":"api","port":"80"}`, Config{}, true},
		{"syntax error", `{"name":}`, Config{}, true},
		{"trailing data", `{"name":"a"} {"name":"b"}`, Config{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseConfig([]byte(tt.in))
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseConfig(%s) error = %v, wantErr %v", tt.in, err, tt.wantErr)
			}
			if !tt.wantErr && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParseConfig(%s) = %+v, want %+v", tt.in, got, tt.want)
			}
		})
	}
}

func TestUsersXMLToJSON(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{"sorted with omitempty", `<users>
  <user id="2"><name>Bình</name><email>b@x.io</email></user>
  <user id="1"><name>An</name></user>
</users>`, `[{"id":1,"name":"An"},{"id":2,"name":"Bình","email":"b@x.io"}]`, false},
		{"tie by id", `<users><user id="9"><name>A</name></user><user id="3"><name>A</name></user></users>`,
			`[{"id":3,"name":"A"},{"id":9,"name":"A"}]`, false},
		{"empty list", `<users></users>`, `[]`, false},
		{"broken xml", `<users><user id="1"><name>A</user></users>`, "", true},
		{"wrong root", `<people></people>`, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := UsersXMLToJSON([]byte(tt.in))
			if (err != nil) != tt.wantErr {
				t.Fatalf("UsersXMLToJSON() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && string(got) != tt.want {
				t.Errorf("UsersXMLToJSON() = %s, want %s", got, tt.want)
			}
		})
	}
}
