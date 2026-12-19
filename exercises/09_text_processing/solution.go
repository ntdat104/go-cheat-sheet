//go:build solution

// Package text — LỜI GIẢI MẪU chặng 09. Chỉ xem sau khi đã tự làm exercises.go!
//
//	go test -tags solution ./exercises/09_text_processing/
package text

import (
	"bytes"
	"cmp"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"text/template"
	"unicode"
	"unicode/utf8"
)

type WordCount struct {
	Word  string
	Count int
}

type ReportItem struct {
	Name string
	Qty  int
}

type Report struct {
	Title string
	Items []ReportItem
}

type Config struct {
	Name  string   `json:"name"`
	Port  int      `json:"port"`
	Debug bool     `json:"debug"`
	Tags  []string `json:"tags"`
}

// Bài 1: []rune cho phép đảo theo ký tự; đảo bằng hai con trỏ i, j.
func Reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

// Bài 2: FieldsFunc tách theo "không phải chữ/số"; cmp.Or gộp 2 khoá sắp xếp.
func TopWords(text string, n int) []WordCount {
	if n <= 0 {
		return nil
	}
	counts := map[string]int{}
	isSep := func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }
	for _, w := range strings.FieldsFunc(text, isSep) {
		counts[strings.ToLower(w)]++
	}
	out := make([]WordCount, 0, len(counts))
	for w, c := range counts {
		out = append(out, WordCount{w, c})
	}
	slices.SortFunc(out, func(a, b WordCount) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Word, b.Word))
	})
	if len(out) > n {
		out = out[:n]
	}
	return out
}

// Bài 3: lượt 1 tính độ rộng cột (theo rune), lượt 2 in với %-*s.
func FormatTable(rows [][]string) string {
	var widths []int
	for _, row := range rows {
		for i, cell := range row {
			if i >= len(widths) {
				widths = append(widths, 0)
			}
			widths[i] = max(widths[i], utf8.RuneCountInString(cell))
		}
	}
	var sb strings.Builder
	for _, row := range rows {
		for i, w := range widths {
			if i > 0 {
				sb.WriteString(" | ")
			}
			cell := ""
			if i < len(row) {
				cell = row[i]
			}
			fmt.Fprintf(&sb, "%-*s", w, cell) // width của %s tính theo rune
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

// Biên dịch regexp MỘT lần ở package level.
var emailRe = regexp.MustCompile(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`)

// Bài 4: FindAllString → lower → sort → Compact (loại trùng liên tiếp).
func ExtractEmails(text string) []string {
	found := emailRe.FindAllString(text, -1)
	for i, e := range found {
		found[i] = strings.ToLower(e)
	}
	slices.Sort(found)
	return slices.Compact(found)
}

// Template khai báo ở package level với template.Must.
var reportTmpl = template.Must(template.New("report").Funcs(template.FuncMap{
	"upper": strings.ToUpper,
	"inc":   func(i int) int { return i + 1 },
	"total": func(items []ReportItem) int {
		sum := 0
		for _, it := range items {
			sum += it.Qty
		}
		return sum
	},
}).Parse(`== {{upper .Title}} ==
{{range $i, $it := .Items}}{{inc $i}}. {{$it.Name}}: {{$it.Qty}}
{{else}}(trống)
{{end}}Tổng: {{total .Items}}
`))

// Bài 5: render vào strings.Builder rồi trả về.
func RenderReport(r Report) (string, error) {
	var sb strings.Builder
	if err := reportTmpl.Execute(&sb, r); err != nil {
		return "", err
	}
	return sb.String(), nil
}

// Bài 6: Decoder + DisallowUnknownFields; kiểm tra dữ liệu thừa bằng một lần Decode nữa.
func ParseConfig(data []byte) (Config, error) {
	var cfg Config
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}
	// Phải hết dữ liệu: lần Decode tiếp theo phải trả io.EOF.
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return Config{}, errors.New("parse config: dữ liệu thừa sau object JSON")
	}
	if cfg.Port == 0 {
		cfg.Port = 8080
	}
	if cfg.Name == "" {
		return Config{}, errors.New("parse config: thiếu name")
	}
	if cfg.Port < 1 || cfg.Port > 65535 {
		return Config{}, fmt.Errorf("parse config: port %d ngoài khoảng 1..65535", cfg.Port)
	}
	return cfg, nil
}

// xmlUser dùng CHUNG một struct cho cả XML lẫn JSON nhờ hai bộ tag.
type xmlUser struct {
	ID    int    `xml:"id,attr" json:"id"`
	Name  string `xml:"name" json:"name"`
	Email string `xml:"email" json:"email,omitempty"`
}

// Bài 7: XML → struct → sort → JSON. Khởi tạo slice rỗng (không nil) để ra "[]".
func UsersXMLToJSON(xmlData []byte) ([]byte, error) {
	var doc struct {
		XMLName xml.Name  `xml:"users"`
		Users   []xmlUser `xml:"user"`
	}
	if err := xml.Unmarshal(xmlData, &doc); err != nil {
		return nil, fmt.Errorf("xml: %w", err)
	}
	users := doc.Users
	if users == nil {
		users = []xmlUser{}
	}
	slices.SortFunc(users, func(a, b xmlUser) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
	})
	return json.Marshal(users)
}
