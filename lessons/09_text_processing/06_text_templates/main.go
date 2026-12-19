// Bài 09.06 — Text templates (text/template và html/template)
// Nguồn: https://gobyexample.com/text-templates (mở rộng thêm)
// Chạy:  go run ./lessons/09_text_processing/06_text_templates
//
// Mục tiêu:
//   - Parse & Execute template; dùng template.Must cho template khởi tạo sẵn.
//   - Thành thạo action: {{.}}, {{.Field}}, if/else, range (có else), with, biến $x, pipeline |.
//   - Thêm hàm tuỳ biến bằng Funcs, định nghĩa template con với define/template/block.
//   - Hiểu vì sao sinh HTML phải dùng html/template (tự động escape theo ngữ cảnh → chống XSS).
package main

import (
	"fmt"
	htmltemplate "html/template"
	"os"
	"strconv"
	"strings"
	"text/template"
)

// Template khởi tạo ở package level: dùng template.Must để panic ngay lúc khởi động
// nếu template sai cú pháp — lỗi lộ ra sớm thay vì lúc đang phục vụ request.
var invoiceTmpl = template.Must(template.New("invoice").
	Funcs(template.FuncMap{
		"upper": strings.ToUpper,
		"vnd": func(n int) string { // định dạng 1234567 → 1.234.567
			s := strconv.Itoa(n)
			var out []byte
			for i := range len(s) {
				if i > 0 && (len(s)-i)%3 == 0 {
					out = append(out, '.') // chèn dấu chấm phân cách hàng nghìn
				}
				out = append(out, s[i])
			}
			return string(out) + "đ"
		},
	}).
	Parse(`{{define "line"}}- {{.Name | printf "%-8s"}} x{{.Qty}} {{vnd .Price}}{{end -}}
HOÁ ĐƠN: {{upper .Customer}}
{{range .Items}}{{template "line" .}}
{{else}}(không có món nào)
{{end -}}
{{with .Note}}Ghi chú: {{.}}
{{end -}}
`))

type Item struct {
	Name  string
	Qty   int
	Price int
}

type Invoice struct {
	Customer string
	Items    []Item
	Note     string
}

func main() {
	/* ======================= 1. Ví dụ gốc gobyexample ======================= */
	fmt.Println("==== 1. Parse & Execute ====")
	// Template = văn bản tĩnh + "action" trong {{...}}.
	t1 := template.New("t1")
	t1, err := t1.Parse("Value is {{.}}\n")
	if err != nil {
		panic(err)
	}
	// template.Must panic nếu Parse lỗi — tiện cho template khai báo ở global scope.
	t1 = template.Must(t1.Parse("Value: {{.}}\n"))

	// Execute thay {{.}} bằng dữ liệu truyền vào.
	t1.Execute(os.Stdout, "some text")                         // Output: Value: some text
	t1.Execute(os.Stdout, 5)                                   // Output: Value: 5
	t1.Execute(os.Stdout, []string{"Go", "Rust", "C++", "C#"}) // Output: Value: [Go Rust C++ C#]

	Create := func(name, t string) *template.Template {
		return template.Must(template.New(name).Parse(t))
	}

	// Struct: truy cập field bằng {{.FieldName}} — field PHẢI exported (viết hoa).
	t2 := Create("t2", "Name: {{.Name}}\n")
	t2.Execute(os.Stdout, struct{ Name string }{"Jane Doe"}) // Output: Name: Jane Doe
	// Map: key không bị giới hạn chữ hoa/thường.
	t2.Execute(os.Stdout, map[string]string{"Name": "Mickey Mouse"}) // Output: Name: Mickey Mouse

	// if/else: giá trị "false" là zero value (0, "", nil, slice/map rỗng...).
	// Dấu `-` trong {{- hoặc -}} cắt khoảng trắng (kể cả xuống dòng) liền kề.
	t3 := Create("t3", "{{if . -}} yes {{else -}} no {{end}}\n")
	t3.Execute(os.Stdout, "not empty") // Output: yes
	t3.Execute(os.Stdout, "")          // Output: no

	// range duyệt slice, array, map, channel (và từ Go 1.24: int, iterator func). Trong range, {{.}} là phần tử hiện tại.
	t4 := Create("t4", "Range: {{range .}}{{.}} {{end}}\n")
	t4.Execute(os.Stdout, []string{"Go", "Rust", "C++", "C#"}) // Output: Range: Go Rust C++ C#

	/* ======================= 2. Biến, index, so sánh ======================= */
	fmt.Println("\n==== 2. Variables, index, comparisons ====")
	t5 := Create("t5", `{{range $i, $lang := .Langs}}{{if $i}}, {{end}}{{$i}}={{$lang}}{{end}}
first={{index .Langs 0}} len={{len .Langs}} score[go]={{index .Score "go"}}
{{if and (gt .Age 17) (lt .Age 65)}}adult{{else}}other{{end}} {{if eq .Role "admin" "root"}}privileged{{end}}
{{printf "%.2f" .Pi}} {{.Pi | printf "%06.1f"}}
`)
	t5.Execute(os.Stdout, map[string]any{
		"Langs": []string{"Go", "Rust", "Zig"},
		"Score": map[string]int{"go": 10},
		"Age":   30,
		"Role":  "root",
		"Pi":    3.14159,
	})
	// Output:
	// 0=Go, 1=Rust, 2=Zig
	// first=Go len=3 score[go]=10
	// adult privileged
	// 3.14 0003.1
	// TIP: `eq .Role "admin" "root"` nghĩa là Role == "admin" || Role == "root".
	// TIP: pipeline `x | f` truyền x làm đối số CUỐI của f.

	/* ======================= 3. with, range-else, method ======================= */
	fmt.Println("\n==== 3. with, range-else, define/template, Funcs ====")
	inv := Invoice{
		Customer: "Cô Ba",
		Items:    []Item{{"Phở", 2, 90000}, {"Trà đá", 3, 15000}},
		Note:     "ít hành",
	}
	if err := invoiceTmpl.Execute(os.Stdout, inv); err != nil {
		panic(err)
	}
	// Output:
	// HOÁ ĐƠN: CÔ BA
	// - Phở      x2 90.000đ
	// - Trà đá   x3 15.000đ
	// Ghi chú: ít hành
	invoiceTmpl.Execute(os.Stdout, Invoice{Customer: "khách lẻ"})
	// Output:
	// HOÁ ĐƠN: KHÁCH LẺ
	// (không có món nào)

	/* ======================= 4. Lỗi khi Execute ======================= */
	fmt.Println("\n==== 4. Execution errors ====")
	// GOTCHA: truy cập field không tồn tại trên STRUCT → lỗi lúc Execute (không phải lúc Parse).
	tBad := Create("bad", "{{.Missing}}\n")
	err = tBad.Execute(os.Stdout, struct{ Name string }{"x"})
	fmt.Println("err: " + err.Error())
	// Output: err: template: bad:1:2: executing "bad" at <.Missing>: can't evaluate field Missing in type struct { Name string }

	// Với map, key thiếu mặc định in "<no value>". Option missingkey=error biến nó thành lỗi.
	tMap := template.Must(template.New("m").Option("missingkey=error").Parse("{{.nope}}\n"))
	err = tMap.Execute(os.Stdout, map[string]string{})
	fmt.Println("err: " + err.Error())
	// Output: err: template: m:1:2: executing "m" at <.nope>: map has no entry for key "nope"
	// GOTCHA: Execute có thể đã ghi một phần output trước khi gặp lỗi → khi render HTTP,
	// hãy render vào bytes.Buffer trước rồi mới copy ra ResponseWriter.

	/* ======================= 5. html/template: tự động escape ======================= */
	fmt.Println("\n==== 5. text/template vs html/template ====")
	// html/template có API GIỐNG HỆT text/template nhưng hiểu ngữ cảnh HTML/JS/URL/CSS
	// và tự escape dữ liệu → chống XSS (cross-site scripting).
	const page = `<a href="/search?q={{.}}" title="{{.}}">{{.}}</a>` + "\n"
	evil := `<script>alert("hi")</script>`

	textT := template.Must(template.New("t").Parse(page))
	textT.Execute(os.Stdout, evil)
	// Output: <a href="/search?q=<script>alert("hi")</script>" title="<script>alert("hi")</script>"><script>alert("hi")</script></a>
	// ↑ NGUY HIỂM: script được chèn nguyên văn vào trang.

	htmlT := htmltemplate.Must(htmltemplate.New("h").Parse(page))
	htmlT.Execute(os.Stdout, evil)
	// Output: <a href="/search?q=%3cscript%3ealert%28%22hi%22%29%3c%2fscript%3e" title="&lt;script&gt;alert(&#34;hi&#34;)&lt;/script&gt;">&lt;script&gt;alert(&#34;hi&#34;)&lt;/script&gt;</a>
	// ↑ An toàn: mỗi vị trí được escape theo đúng ngữ cảnh (URL query vs thuộc tính vs nội dung).

	// htmltemplate.HTML đánh dấu chuỗi là "HTML tin cậy" → KHÔNG escape. Chỉ dùng với dữ liệu bạn kiểm soát!
	trusted := htmltemplate.Must(htmltemplate.New("tr").Parse("{{.}}\n"))
	trusted.Execute(os.Stdout, htmltemplate.HTML("<b>bold</b>")) // Output: <b>bold</b>
	// GOTCHA: html/template và text/template trùng tên package `template` → import một cái với alias.
	// GOTCHA: dùng text/template để sinh HTML từ dữ liệu người dùng = lỗ hổng XSS.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Thêm hàm "total" vào FuncMap để in tổng tiền cuối hoá đơn.
//   2. Thêm {{block "footer" .}}Cảm ơn!{{end}} vào invoiceTmpl rồi override nó bằng một template khác.
//   3. Đổi `{{if . -}}` thành `{{if .}}` ở t3 và quan sát khoảng trắng thay đổi thế nào.
