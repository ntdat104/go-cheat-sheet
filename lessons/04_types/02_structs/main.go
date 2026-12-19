// Bài 04.02 — Structs
// Nguồn: https://gobyexample.com/structs (mở rộng thêm)
// Chạy:  go run ./lessons/04_types/02_structs
//
// Mục tiêu:
//   - Khai báo struct, khởi tạo bằng struct literal (theo vị trí / theo tên field).
//   - Dùng constructor NewX, truy cập field qua giá trị và pointer.
//   - Biết anonymous struct, so sánh struct, struct tags.
//   - Thiết kế struct có zero value hữu dụng (useful zero value).
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"sync"
)

// person có 2 field name và age. Chữ thường => unexported (chỉ dùng trong package).
type person struct {
	name string
	age  int
}

// newPerson là constructor theo idiom Go: hàm newX / NewX trả về *X.
// Trả về pointer tới biến cục bộ là an toàn — GC sẽ dọn khi không còn tham chiếu.
func newPerson(name string) *person {
	p := person{name: name}
	p.age = 42
	return &p
}

// User minh hoạ struct tags: chuỗi metadata sau kiểu field, đọc được qua reflect.
// Thư viện như encoding/json, database/sql driver, validator... dùng tag để cấu hình.
type User struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email,omitempty"` // omitempty: bỏ qua nếu là zero value
	Password string `json:"-"`               // "-": không bao giờ xuất ra JSON
}

// Counter có zero value hữu dụng: var c Counter là dùng được ngay, không cần constructor.
// Đây là phong cách mà stdlib theo đuổi: sync.Mutex, bytes.Buffer, strings.Builder...
type Counter struct {
	mu sync.Mutex
	n  map[string]int
}

func (c *Counter) Inc(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.n == nil { // khởi tạo lười (lazy init) để zero value vẫn hoạt động
		c.n = make(map[string]int)
	}
	c.n[key]++
}

func (c *Counter) Get(key string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n[key] // đọc map nil trả về zero value, không panic
}

func main() {
	/* ======================= 1. Struct literal ======================= */
	fmt.Println("==== 1. Struct literal ====")
	// Theo vị trí: phải đủ mọi field, đúng thứ tự. Dễ vỡ khi thêm field => chỉ dùng cho struct nhỏ.
	fmt.Println(person{"Bob", 20}) // Output: {Bob 20}

	// Theo tên field: rõ ràng, thứ tự tuỳ ý, thêm field mới không vỡ code. NÊN dùng.
	fmt.Println(person{name: "Alice", age: 30}) // Output: {Alice 30}

	// Field bỏ qua sẽ có zero value.
	fmt.Println(person{name: "Fred"}) // Output: {Fred 0}

	// Tiền tố & cho pointer tới struct.
	fmt.Println(&person{name: "Ann", age: 40}) // Output: &{Ann 40}

	// Idiom: đóng gói việc tạo struct trong constructor.
	fmt.Println(newPerson("Jon")) // Output: &{Jon 42}

	// %+v in kèm tên field — rất tiện khi debug/log.
	fmt.Printf("%+v\n", person{"Bob", 20}) // Output: {name:Bob age:20}

	/* ======================= 2. Truy cập field ======================= */
	fmt.Println("==== 2. Truy cập field ====")
	s := person{name: "Sean", age: 50}
	fmt.Println(s.name) // Output: Sean

	// Dấu chấm cũng dùng được với pointer — Go tự dereference: sp.age == (*sp).age.
	sp := &s
	fmt.Println(sp.age) // Output: 50

	// Struct có thể thay đổi (mutable).
	sp.age = 51
	fmt.Println(sp.age, s.age) // Output: 51 51

	// GOTCHA: gán struct là SAO CHÉP toàn bộ. Sửa bản sao không ảnh hưởng bản gốc.
	s2 := s
	s2.name = "Copy"
	fmt.Println(s.name, s2.name) // Output: Sean Copy

	// GOTCHA: range trên slice struct cho bản sao => sửa v không đổi phần tử.
	people := []person{{"A", 1}, {"B", 2}}
	for _, v := range people {
		v.age++ // vô tác dụng
	}
	fmt.Println(people) // Output: [{A 1} {B 2}]
	for i := range people {
		people[i].age++ // đúng cách: sửa qua chỉ số
	}
	fmt.Println(people) // Output: [{A 2} {B 3}]

	/* ======================= 3. Anonymous struct ======================= */
	fmt.Println("==== 3. Anonymous struct ====")
	// Khi kiểu chỉ dùng cho 1 giá trị, không cần đặt tên.
	dog := struct {
		name   string
		isGood bool
	}{
		"Rex",
		true,
	}
	fmt.Println(dog) // Output: {Rex true}

	// TIP: anonymous struct cực phổ biến trong table-driven test:
	tests := []struct {
		in   int
		want int
	}{
		{1, 2},
		{5, 10},
	}
	for _, tc := range tests {
		fmt.Println(tc.in*2 == tc.want) // Output: true  (in 2 lần)
	}

	// Cũng hay dùng để decode JSON tạm mà không cần khai báo kiểu riêng.
	var resp struct {
		OK   bool `json:"ok"`
		Data int  `json:"data"`
	}
	_ = json.Unmarshal([]byte(`{"ok":true,"data":7}`), &resp)
	fmt.Printf("%+v\n", resp) // Output: {OK:true Data:7}

	/* ======================= 4. So sánh struct ======================= */
	fmt.Println("==== 4. So sánh struct ====")
	// Struct so sánh được bằng == nếu MỌI field đều comparable.
	fmt.Println(person{"A", 1} == person{"A", 1}) // Output: true

	// Struct comparable dùng làm key của map được.
	type key struct{ x, y int }
	grid := map[key]string{{0, 0}: "origin"}
	fmt.Println(grid[key{0, 0}]) // Output: origin

	// GOTCHA: struct chứa slice/map/func KHÔNG comparable => dùng == là compile error.
	//   type bag struct{ items []int }
	//   bag{} == bag{} // invalid operation: struct containing []int cannot be compared
	// Khi cần, dùng reflect.DeepEqual (chậm) hoặc tự viết hàm Equal.
	type bag struct{ items []int }
	fmt.Println(reflect.DeepEqual(bag{[]int{1}}, bag{[]int{1}})) // Output: true

	/* ======================= 5. Struct tags ======================= */
	fmt.Println("==== 5. Struct tags ====")
	u := User{ID: 1, Name: "Lan", Password: "secret"}
	b, _ := json.Marshal(u)
	fmt.Println(string(b)) // Output: {"id":1,"name":"Lan"}

	// Đọc tag bằng reflect (thư viện làm điều này ở bên trong).
	f, _ := reflect.TypeOf(u).FieldByName("Email")
	fmt.Println(f.Tag.Get("json")) // Output: email,omitempty

	// GOTCHA: field unexported (chữ thường) bị encoding/json BỎ QUA hoàn toàn.
	b, _ = json.Marshal(person{"Bob", 20})
	fmt.Println(string(b)) // Output: {}

	// GOTCHA: tag sai cú pháp (vd `json: "id"` có dấu cách) bị bỏ qua lặng lẽ; `go vet` sẽ cảnh báo.

	/* ======================= 6. Zero value hữu dụng ======================= */
	fmt.Println("==== 6. Zero value hữu dụng ====")
	var c Counter // không cần NewCounter()
	c.Inc("go")
	c.Inc("go")
	fmt.Println(c.Get("go"), c.Get("rust")) // Output: 2 0

	// stdlib cũng vậy:
	var buf bytes.Buffer
	buf.WriteString("hello")
	var sb strings.Builder
	sb.WriteString("world")
	fmt.Println(buf.String(), sb.String()) // Output: hello world

	// Struct rỗng struct{} chiếm 0 byte — dùng làm "set" hoặc tín hiệu trong channel.
	set := map[string]struct{}{"a": {}, "b": {}}
	_, ok := set["a"]
	fmt.Println(ok, len(set)) // Output: true 2

	// GOTCHA: struct chứa sync.Mutex không được sao chép (go vet báo "copylocks").
	// Vì vậy methods của Counter dùng pointer receiver và ta truyền *Counter.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Thêm field CreatedAt string với tag json:"created_at" vào User rồi in JSON.
//   2. Thử so sánh hai bag bằng == và đọc lỗi compiler.
//   3. Viết struct Stack (slice bên trong) có zero value dùng được với Push/Pop.
