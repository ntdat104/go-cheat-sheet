//go:build !solution

// Package text chứa bài tập chặng 09 — Xử lý văn bản (fmt, strings, sort, template, regexp, JSON, XML).
//
// Cách làm: sửa các hàm trong file này rồi chạy
//
//	go test ./exercises/09_text_processing/
//
// Lời giải mẫu ở solution.go (go test -tags solution ./exercises/09_text_processing/).
package text

// WordCount là một cặp (từ, số lần xuất hiện) — dùng cho bài 2.
type WordCount struct {
	Word  string
	Count int
}

// ReportItem và Report dùng cho bài 5.
type ReportItem struct {
	Name string
	Qty  int
}

type Report struct {
	Title string
	Items []ReportItem
}

// Config dùng cho bài 6.
type Config struct {
	Name  string   `json:"name"`
	Port  int      `json:"port"`
	Debug bool     `json:"debug"`
	Tags  []string `json:"tags"`
}

// Bài 1 (dễ) — Reverse đảo ngược chuỗi theo KÝ TỰ (rune), không phải theo byte,
// để chuỗi tiếng Việt vẫn hợp lệ UTF-8.
//
// Ví dụ: Reverse("Xin chào") == "oàhc niX", Reverse("") == ""
// Gợi ý: chuyển sang []rune, đảo, rồi chuyển lại string.
func Reverse(s string) string {
	// TODO: viết code ở đây
	return ""
}

// Bài 2 (dễ) — TopWords đếm tần suất từ trong text và trả về tối đa n từ nhiều nhất.
//   - Một "từ" là dãy liên tiếp các chữ cái/chữ số Unicode (unicode.IsLetter || unicode.IsDigit);
//     mọi ký tự khác là dấu phân cách. Không phân biệt hoa thường (đưa về chữ thường).
//   - Sắp xếp theo Count GIẢM dần; bằng nhau thì theo Word TĂNG dần.
//   - n <= 0 hoặc không có từ nào → trả về slice rỗng (len 0, có thể nil).
//
// Ví dụ: TopWords("Go go GO! rust, Zig zig", 2) == []WordCount{{"go", 3}, {"zig", 2}}
// Gợi ý: strings.FieldsFunc, map[string]int, slices.SortFunc + cmp.Or.
func TopWords(text string, n int) []WordCount {
	// TODO: viết code ở đây
	return nil
}

// Bài 3 (trung bình) — FormatTable căn thẳng cột cho bảng rows.
//   - Mỗi ô được căn TRÁI và đệm khoảng trắng tới độ rộng lớn nhất của cột đó
//     (độ rộng tính theo số rune, để tiếng Việt có dấu vẫn thẳng cột).
//   - Các ô nối với nhau bằng " | "; mỗi dòng kết thúc bằng "\n".
//   - Các dòng có thể có số ô khác nhau: ô thiếu coi như chuỗi rỗng (vẫn được đệm).
//   - rows rỗng → "".
//
// Ví dụ: FormatTable([][]string{{"Món", "Giá"}, {"Phở bò", "45k"}}) ==
//
//	"Món    | Giá\n" +
//	"Phở bò | 45k\n"
//
// Gợi ý: fmt.Sprintf("%-*s", width, cell) đếm width theo rune.
func FormatTable(rows [][]string) string {
	// TODO: viết code ở đây
	return ""
}

// Bài 4 (trung bình) — ExtractEmails trả về các địa chỉ email DUY NHẤT xuất hiện trong text,
// đã đưa về chữ thường và sắp xếp tăng dần.
//   - Email hợp lệ cho bài này: phần tên gồm [a-zA-Z0-9._%+-]+, rồi '@', rồi tên miền
//     gồm [a-zA-Z0-9.-]+ và kết thúc bằng '.' + ít nhất 2 chữ cái.
//   - Không có email nào → slice rỗng (len 0).
//
// Ví dụ: ExtractEmails("Liên hệ: An@Go.dev, bob@x.io; an@go.dev") == []string{"an@go.dev", "bob@x.io"}
// Gợi ý: regexp.MustCompile ở package level, FindAllString, slices.Sort + slices.Compact.
func ExtractEmails(text string) []string {
	// TODO: viết code ở đây
	return nil
}

// Bài 5 (trung bình) — RenderReport sinh báo cáo bằng text/template với định dạng CHÍNH XÁC:
//
//	== <TITLE VIẾT HOA> ==
//	1. <Name>: <Qty>
//	2. <Name>: <Qty>
//	Tổng: <tổng Qty>
//
// Mỗi dòng kết thúc bằng "\n". Nếu Items rỗng thì thay các dòng đánh số bằng dòng "(trống)".
//
// Ví dụ: RenderReport(Report{"kho", []ReportItem{{"táo", 3}, {"lê", 2}}}) ==
//
//	"== KHO ==\n1. táo: 3\n2. lê: 2\nTổng: 5\n"
//
// Gợi ý: template.FuncMap{"upper": strings.ToUpper, "inc": ..., "total": ...},
// {{range $i, $it := .Items}}...{{else}}...{{end}}, dùng {{- và -}} để kiểm soát xuống dòng.
func RenderReport(r Report) (string, error) {
	// TODO: viết code ở đây
	return "", nil
}

// Bài 6 (khó) — ParseConfig giải mã JSON cấu hình một cách CHẶT CHẼ.
//   - Key không có trong Config → trả lỗi (gợi ý: json.Decoder.DisallowUnknownFields).
//   - JSON sai cú pháp / sai kiểu → trả lỗi.
//   - Thiếu "port" (hoặc port == 0) → dùng mặc định 8080.
//   - "name" rỗng → trả lỗi. Port ngoài khoảng 1..65535 → trả lỗi.
//   - Sau object JSON đầu tiên còn dữ liệu khác (ví dụ `{...} {...}`) → trả lỗi.
//
// Ví dụ: ParseConfig([]byte(`{"name":"api"}`)) == Config{Name: "api", Port: 8080}, nil
func ParseConfig(data []byte) (Config, error) {
	// TODO: viết code ở đây
	return Config{}, nil
}

// Bài 7 (khó, tổng hợp) — UsersXMLToJSON chuyển danh sách user từ XML sang JSON.
//
// Đầu vào có dạng:
//
//	<users>
//	  <user id="2"><name>Bình</name><email>b@x.io</email></user>
//	  <user id="1"><name>An</name></user>
//	</users>
//
// Đầu ra là mảng JSON (dạng gọn, không thụt lề, không có "\n" cuối) các object
// {"id":<số>,"name":"...","email":"..."} — key "email" bị BỎ nếu rỗng —
// sắp xếp theo name tăng dần, bằng nhau thì theo id tăng dần.
// Không có user nào → "[]" (không phải "null"). XML hỏng → trả lỗi.
//
// Ví dụ với đầu vào trên:
//
//	[{"id":1,"name":"An"},{"id":2,"name":"Bình","email":"b@x.io"}]
//
// Gợi ý: struct với tag cả `xml:"..."` lẫn `json:"..."`, xml.Unmarshal, slices.SortFunc, json.Marshal.
func UsersXMLToJSON(xmlData []byte) ([]byte, error) {
	// TODO: viết code ở đây
	return nil, nil
}
