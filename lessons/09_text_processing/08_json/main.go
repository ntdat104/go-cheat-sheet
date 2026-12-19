// Bài 09.08 — JSON (encoding/json)
// Nguồn: https://gobyexample.com/json (mở rộng thêm)
// Chạy:  go run ./lessons/09_text_processing/08_json
//
// Mục tiêu:
//   - Marshal/Unmarshal kiểu cơ bản, slice, map, struct; chỉ field exported mới được mã hoá.
//   - Struct tag: đổi tên, omitempty, omitzero (Go 1.24), "-", ",string".
//   - Giải mã động (map[string]any) vs có kiểu; json.RawMessage để trì hoãn giải mã.
//   - Tuỳ biến bằng MarshalJSON/UnmarshalJSON; kiểm tra chặt bằng DisallowUnknownFields.
//   - Streaming với Encoder/Decoder (NDJSON, mảng lớn bằng Token/More).
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

type response1 struct {
	Page   int
	Fruits []string
}

// Chỉ field exported (viết hoa) mới được encode/decode.
// Tag `json:"..."` đổi tên key trong JSON.
type response2 struct {
	Page   int      `json:"page"`
	Fruits []string `json:"fruits"`
}

// User minh hoạ các tuỳ chọn tag.
type User struct {
	ID        int64     `json:"id,string"`           // ,string: mã hoá số dưới dạng chuỗi "123" (tránh mất chính xác ở JS)
	Name      string    `json:"name"`                //
	Email     string    `json:"email,omitempty"`     // bỏ qua nếu "rỗng": "", 0, false, nil, slice/map len 0
	Password  string    `json:"-"`                   // KHÔNG BAO GIỜ xuất hiện trong JSON
	Tags      []string  `json:"tags,omitempty"`      //
	CreatedAt time.Time `json:"created_at,omitzero"` // Go 1.24: bỏ qua nếu zero (dùng IsZero()) — omitempty KHÔNG có tác dụng với struct
	internal  string    // unexported → bị bỏ qua hoàn toàn
}

// Status là enum lưu dạng int trong Go nhưng dạng chuỗi trong JSON — nhờ MarshalJSON/UnmarshalJSON.
type Status int

const (
	Active Status = iota + 1
	Banned
)

var statusNames = map[Status]string{Active: "active", Banned: "banned"}

func (s Status) MarshalJSON() ([]byte, error) {
	name, ok := statusNames[s]
	if !ok {
		return nil, fmt.Errorf("status không hợp lệ: %d", int(s))
	}
	return json.Marshal(name)
}

// UnmarshalJSON phải dùng pointer receiver để sửa được giá trị.
func (s *Status) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return err
	}
	for k, v := range statusNames {
		if v == name {
			*s = k
			return nil
		}
	}
	return fmt.Errorf("status lạ: %q", name)
}

// Event dùng json.RawMessage: giữ nguyên byte của "data" để giải mã sau, tuỳ theo "type".
type Event struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

type Click struct{ X, Y int }
type KeyPress struct{ Key string }

func main() {
	/* ======================= 1. Ví dụ gốc gobyexample: Marshal ======================= */
	fmt.Println("==== 1. Marshal ====")
	bolB, _ := json.Marshal(true)
	fmt.Println(string(bolB)) // Output: true
	intB, _ := json.Marshal(1)
	fmt.Println(string(intB)) // Output: 1
	fltB, _ := json.Marshal(2.34)
	fmt.Println(string(fltB)) // Output: 2.34
	strB, _ := json.Marshal("gopher")
	fmt.Println(string(strB)) // Output: "gopher"

	slcB, _ := json.Marshal([]string{"apple", "peach", "pear"})
	fmt.Println(string(slcB)) // Output: ["apple","peach","pear"]
	mapB, _ := json.Marshal(map[string]int{"apple": 5, "lettuce": 7})
	fmt.Println(string(mapB)) // Output: {"apple":5,"lettuce":7}  (key của map được sắp xếp)

	res1B, _ := json.Marshal(&response1{Page: 1, Fruits: []string{"apple", "peach", "pear"}})
	fmt.Println(string(res1B)) // Output: {"Page":1,"Fruits":["apple","peach","pear"]}
	res2B, _ := json.Marshal(&response2{Page: 1, Fruits: []string{"apple", "peach", "pear"}})
	fmt.Println(string(res2B)) // Output: {"page":1,"fruits":["apple","peach","pear"]}

	/* ======================= 2. Ví dụ gốc: Unmarshal ======================= */
	fmt.Println("\n==== 2. Unmarshal ====")
	byt := []byte(`{"num":6.13,"strs":["a","b"]}`)
	// Giải mã động vào map[string]any (any = interface{}).
	var dat map[string]any
	if err := json.Unmarshal(byt, &dat); err != nil {
		panic(err)
	}
	fmt.Println(dat) // Output: map[num:6.13 strs:[a b]]
	// Phải type assertion để dùng giá trị.
	num := dat["num"].(float64)
	fmt.Println(num) // Output: 6.13
	strs := dat["strs"].([]any)
	str1 := strs[0].(string)
	fmt.Println(str1) // Output: a
	// GOTCHA: MỌI số JSON giải mã vào any đều thành float64 — số nguyên lớn (> 2^53) sẽ mất chính xác.
	// Cách sửa: Decoder.UseNumber() → json.Number, hoặc giải mã vào struct có kiểu int64.

	// Giải mã vào struct: an toàn kiểu, không cần assertion.
	str := `{"page": 1, "fruits": ["apple", "peach"]}`
	res := response2{}
	json.Unmarshal([]byte(str), &res)
	fmt.Println(res)           // Output: {1 [apple peach]}
	fmt.Println(res.Fruits[0]) // Output: apple
	// GOTCHA: khớp key KHÔNG phân biệt hoa thường: "PAGE" vẫn vào field Page.
	// GOTCHA: key thừa bị lặng lẽ bỏ qua; key thiếu thì field giữ nguyên giá trị cũ.

	// Ví dụ gốc: streaming tới io.Writer và từ io.Reader.
	enc := json.NewEncoder(os.Stdout)
	enc.Encode(map[string]int{"apple": 5, "lettuce": 7}) // Output: {"apple":5,"lettuce":7}
	dec := json.NewDecoder(strings.NewReader(str))
	res1 := response2{}
	dec.Decode(&res1)
	fmt.Println(res1) // Output: {1 [apple peach]}

	/* ======================= 3. Struct tags ======================= */
	fmt.Println("\n==== 3. Struct tags ====")
	u := User{ID: 9007199254740993, Name: "Tí", Password: "secret", internal: "x"}
	b, _ := json.Marshal(u)
	fmt.Println(string(b)) // Output: {"id":"9007199254740993","name":"Tí"}
	u.Email, u.Tags = "ti@go.dev", []string{"admin"}
	u.CreatedAt = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	b, _ = json.MarshalIndent(u, "", "  ") // in đẹp, thụt lề 2 space
	fmt.Println(string(b))
	// Output:
	// {
	//   "id": "9007199254740993",
	//   "name": "Tí",
	//   "email": "ti@go.dev",
	//   "tags": [
	//     "admin"
	//   ],
	//   "created_at": "2026-01-02T03:04:05Z"
	// }
	// TIP: time.Time tự mã hoá sang RFC 3339.

	// nil slice → null, slice rỗng → [] (frontend hay cần [] hơn null).
	nilB, _ := json.Marshal(struct{ A, B []int }{nil, []int{}})
	fmt.Println(string(nilB)) // Output: {"A":null,"B":[]}

	// GOTCHA: Marshal escape <, >, & thành <... (an toàn khi nhúng vào HTML).
	h, _ := json.Marshal("<a&b>")
	fmt.Println(string(h)) // Output: "<a&b>"
	e := json.NewEncoder(os.Stdout)
	e.SetEscapeHTML(false)
	e.Encode("<a&b>") // Output: "<a&b>"

	/* ======================= 4. Custom MarshalJSON / UnmarshalJSON ======================= */
	fmt.Println("\n==== 4. Custom Marshaler ====")
	type Account struct {
		Name   string `json:"name"`
		Status Status `json:"status"`
	}
	ab, _ := json.Marshal(Account{"An", Banned})
	fmt.Println(string(ab)) // Output: {"name":"An","status":"banned"}

	var acc Account
	err := json.Unmarshal([]byte(`{"name":"Bình","status":"active"}`), &acc)
	fmt.Println(acc, err) // Output: {Bình 1} <nil>
	err = json.Unmarshal([]byte(`{"name":"X","status":"zombie"}`), &acc)
	fmt.Println(err) // Output: status lạ: "zombie"

	/* ======================= 5. RawMessage: giải mã đa hình ======================= */
	fmt.Println("\n==== 5. json.RawMessage ====")
	input := `[{"type":"click","data":{"X":10,"Y":20}},{"type":"key","data":{"Key":"Enter"}}]`
	var events []Event
	if err := json.Unmarshal([]byte(input), &events); err != nil {
		panic(err)
	}
	for _, ev := range events {
		switch ev.Type { // đọc "type" trước, rồi mới quyết định giải mã "data" vào kiểu nào
		case "click":
			var c Click
			json.Unmarshal(ev.Data, &c)
			fmt.Printf("click at (%d,%d)\n", c.X, c.Y)
		case "key":
			var k KeyPress
			json.Unmarshal(ev.Data, &k)
			fmt.Println("key:", k.Key)
		}
	}
	// Output:
	// click at (10,20)
	// key: Enter

	/* ======================= 6. Kiểm tra chặt & xử lý lỗi ======================= */
	fmt.Println("\n==== 6. Strict decoding & errors ====")
	strict := json.NewDecoder(strings.NewReader(`{"page":1,"fruit":["typo"]}`))
	strict.DisallowUnknownFields() // key lạ → lỗi (hữu ích cho config, API nội bộ)
	var r2 response2
	fmt.Println(strict.Decode(&r2)) // Output: json: unknown field "fruit"

	// Phân loại lỗi bằng errors.As.
	err = json.Unmarshal([]byte(`{"page":"one"}`), &r2)
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		fmt.Println("sai kiểu ở field:", typeErr.Field, "| JSON:", typeErr.Value) // Output: sai kiểu ở field: page | JSON: string
	}
	err = json.Unmarshal([]byte(`{"page":1,}`), &r2)
	var synErr *json.SyntaxError
	if errors.As(err, &synErr) {
		fmt.Println("lỗi cú pháp tại byte", synErr.Offset) // Output: lỗi cú pháp tại byte 11
	}
	// GOTCHA: Unmarshal vào giá trị không phải pointer → lỗi InvalidUnmarshalError.
	// (gán qua biến any để `go vet` không chặn ví dụ cố tình sai này)
	var notPtr any = r2
	fmt.Println(json.Unmarshal([]byte(`{}`), notPtr)) // Output: json: Unmarshal(non-pointer main.response2)

	// UseNumber giữ số dưới dạng json.Number (chuỗi) → không mất chính xác.
	d := json.NewDecoder(strings.NewReader(`{"big": 9007199254740993}`))
	d.UseNumber()
	var anyMap map[string]any
	d.Decode(&anyMap)
	n, _ := anyMap["big"].(json.Number).Int64()
	fmt.Println(n) // Output: 9007199254740993

	/* ======================= 7. Streaming ======================= */
	fmt.Println("\n==== 7. Streaming (NDJSON & big arrays) ====")
	// NDJSON: mỗi dòng một object. Decoder đọc lần lượt, không cần nạp hết vào RAM.
	ndjson := "{\"page\":1}\n{\"page\":2}\n{\"page\":3}\n"
	sd := json.NewDecoder(strings.NewReader(ndjson))
	for {
		var r response2
		if err := sd.Decode(&r); err == io.EOF {
			break
		} else if err != nil {
			panic(err)
		}
		fmt.Print(r.Page, " ")
	}
	fmt.Println() // Output: 1 2 3

	// Mảng JSON khổng lồ: đọc token '[' rồi Decode từng phần tử với More().
	arr := json.NewDecoder(strings.NewReader(`[{"page":10},{"page":20}]`))
	arr.Token() // bỏ qua '['
	for arr.More() {
		var r response2
		arr.Decode(&r)
		fmt.Print(r.Page, " ")
	}
	arr.Token()   // ']'
	fmt.Println() // Output: 10 20

	// Encoder ghi từng object + "\n" → sinh NDJSON; SetIndent để in đẹp.
	out := json.NewEncoder(os.Stdout)
	for i := range 2 {
		out.Encode(map[string]int{"seq": i})
	}
	// Output:
	// {"seq":0}
	// {"seq":1}
	// TIP: HTTP handler: json.NewDecoder(r.Body).Decode(&req) và json.NewEncoder(w).Encode(resp).
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Thêm field `Age int \`json:"age,omitempty"\`` vào User — Age = 0 thì sao? Khi nào nên dùng *int?
//   2. Viết kiểu Duration bọc time.Duration để JSON là chuỗi "1h30m" thay vì số nano giây.
//   3. Thêm event "scroll" vào mục 5 và xử lý type lạ bằng một thông báo lỗi.
