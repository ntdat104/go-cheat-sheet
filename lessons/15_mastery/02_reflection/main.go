// Bài 15.02 — Reflection
// Nguồn: bổ sung
// Chạy:  go run ./lessons/15_mastery/02_reflection
//
// Mục tiêu:
//   - Dùng reflect.TypeOf / reflect.ValueOf, phân biệt Type và Kind.
//   - Duyệt field struct và đọc struct tags (như encoding/json làm).
//   - Set field qua pointer (Elem, CanSet) và gọi method động.
//   - Biết khi nào KHÔNG nên dùng reflection.
package main

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// User có struct tags — chuỗi metadata trong backtick, dạng `key:"value" key2:"v2"`.
// Compiler bỏ qua tags; chỉ code dùng reflect (json, xml, validator, ORM...) đọc chúng.
type User struct {
	Name     string `json:"name" validate:"required"`
	Age      int    `json:"age,omitempty" validate:"min=0,max=150"`
	Email    string `json:"email" validate:"required"`
	password string // unexported: reflect đọc được bằng Field(i) nhưng KHÔNG set/Interface được
}

// Greet là method export — gọi được qua reflect.
func (u User) Greet(greeting string) string { return greeting + ", " + u.Name }

type Celsius float64

func main() {
	/* ======================= 1. TypeOf, ValueOf, Kind ======================= */
	fmt.Println("==== 1. TypeOf, ValueOf, Kind ====")
	var c Celsius = 36.6
	t := reflect.TypeOf(c)
	v := reflect.ValueOf(c)
	// Type = kiểu cụ thể có tên (main.Celsius); Kind = "loại nền" (float64).
	fmt.Println(t, t.Name(), t.Kind())       // Output: main.Celsius Celsius float64
	fmt.Println(v.Float())                   // Output: 36.6
	fmt.Println(v.Kind() == reflect.Float64) // Output: true

	for _, x := range []any{42, "hi", []int{1}, map[string]int{}, &c, User{}, nil} {
		if x == nil {
			fmt.Println("nil → TypeOf trả về nil")
			continue
		}
		fmt.Printf("%-16v kind=%v\n", reflect.TypeOf(x), reflect.TypeOf(x).Kind())
	}
	// Output:
	// int              kind=int
	// string           kind=string
	// []int            kind=slice
	// map[string]int   kind=map
	// *main.Celsius    kind=ptr
	// main.User        kind=struct
	// nil → TypeOf trả về nil

	// Go 1.22+: reflect.TypeFor[T]() lấy Type mà không cần giá trị.
	fmt.Println(reflect.TypeFor[error]().Kind()) // Output: interface

	/* ======================= 2. Duyệt struct & đọc tags ======================= */
	fmt.Println("==== 2. Duyệt struct & đọc tags ====")
	u := User{Name: "An", Age: 30, Email: "an@example.com", password: "secret"}
	ut := reflect.TypeOf(u)
	uv := reflect.ValueOf(u)
	for i := 0; i < ut.NumField(); i++ {
		f := ut.Field(i)
		jsonTag := f.Tag.Get("json")         // "" nếu không có
		rule, ok := f.Tag.Lookup("validate") // phân biệt "không có" và "rỗng"
		fmt.Printf("%-8s %-6v exported=%-5v json=%-15q validate=%q(%v)\n",
			f.Name, f.Type, f.IsExported(), jsonTag, rule, ok)
		_ = uv.Field(i) // vẫn lấy được Value của field unexported...
	}
	// Output:
	// Name     string exported=true  json="name"          validate="required"(true)
	// Age      int    exported=true  json="age,omitempty" validate="min=0,max=150"(true)
	// Email    string exported=true  json="email"         validate="required"(true)
	// password string exported=false json=""              validate=""(false)

	// GOTCHA: uv.Field(3).Interface() với field unexported sẽ PANIC.
	// Đọc kiểu nguyên thuỷ thì được: uv.Field(3).String() → "secret".
	fmt.Println(uv.Field(3).String()) // Output: secret

	// Go 1.26 có thể duyệt bằng iterator: for f := range ut.Fields() {...}
	// (ở đây dùng vòng lặp chỉ số để tương thích go 1.25 của module).

	/* ======================= 3. Set giá trị qua pointer ======================= */
	fmt.Println("==== 3. Set giá trị qua pointer ====")
	// ValueOf(u) là BẢN SAO → không addressable → không set được.
	fmt.Println(reflect.ValueOf(u).Field(0).CanSet()) // Output: false
	// Phải truyền pointer rồi Elem() để lấy giá trị mà pointer trỏ tới.
	pv := reflect.ValueOf(&u).Elem()
	nameField := pv.FieldByName("Name")
	fmt.Println(nameField.CanSet()) // Output: true
	nameField.SetString("Bình")
	pv.FieldByName("Age").SetInt(31)
	fmt.Println(u.Name, u.Age)                       // Output: Bình 31
	fmt.Println(pv.FieldByName("password").CanSet()) // Output: false

	// GOTCHA: SetInt trên field kiểu string → panic. Luôn kiểm tra Kind trước.

	/* ======================= 4. Ứng dụng: mini validator ======================= */
	fmt.Println("==== 4. Mini validator dựa trên tags ====")
	fmt.Println(validate(User{Name: "An", Age: 20, Email: "a@b"})) // Output: <nil>
	fmt.Println(validate(&User{Age: 200}))
	// Output:
	// Name: required
	// Age: phải <= 150
	// Email: required

	/* ======================= 5. Ứng dụng: set field từ map string ======================= */
	fmt.Println("==== 5. Điền struct từ map[string]string ====")
	var u2 User
	err := fill(&u2, map[string]string{"name": "Chi", "age": "25", "email": "c@d"})
	fmt.Printf("%+v %v\n", u2, err) // Output: {Name:Chi Age:25 Email:c@d password:} <nil>
	fmt.Println(fill(u2, nil))      // Output: fill: cần pointer tới struct, nhận main.User

	/* ======================= 6. Gọi method & tạo giá trị động ======================= */
	fmt.Println("==== 6. Gọi method & tạo giá trị động ====")
	m := reflect.ValueOf(u).MethodByName("Greet")
	out := m.Call([]reflect.Value{reflect.ValueOf("Xin chào")})
	fmt.Println(out[0].String()) // Output: Xin chào, Bình

	s := reflect.MakeSlice(reflect.TypeOf([]int{}), 0, 3)
	s = reflect.Append(s, reflect.ValueOf(1), reflect.ValueOf(2))
	fmt.Println(s.Interface().([]int)) // Output: [1 2]

	mp := reflect.ValueOf(map[string]int{"b": 2, "a": 1})
	fmt.Println(mp.Len(), mp.MapIndex(reflect.ValueOf("a"))) // Output: 2 1

	// DeepEqual so sánh sâu slice/map/struct (chậm; trong test hiện đại có thể dùng
	// slices.Equal / maps.Equal cho kiểu cụ thể).
	fmt.Println(reflect.DeepEqual([]int{1, 2}, []int{1, 2})) // Output: true
	// GOTCHA: DeepEqual phân biệt nil slice và empty slice.
	fmt.Println(reflect.DeepEqual([]int(nil), []int{})) // Output: false

	/* ======================= 7. Khi nào KHÔNG nên dùng reflection ======================= */
	fmt.Println("==== 7. Khi nào KHÔNG nên dùng ====")
	// "Clear is better than clever. Reflection is never clear." — Go Proverbs.
	//   - Chậm hơn code thường nhiều lần, thường gây cấp phát (allocation).
	//   - Mất an toàn kiểu ở compile time: lỗi biến thành panic lúc runtime.
	//   - Khó đọc, khó refactor (đổi tên field không báo lỗi compile).
	// Thay thế:
	//   - Generics (Go 1.18+) cho thuật toán dùng chung nhiều kiểu.
	//   - Type switch `switch x := v.(type)` khi tập kiểu hữu hạn.
	//   - Interface nhỏ (Stringer, Validator) để mỗi kiểu tự định nghĩa hành vi.
	//   - go generate để sinh code thay vì phản chiếu lúc runtime.
	// Dùng reflect hợp lý: thư viện serialize (json, xml), ORM, DI, validator, fmt.
	fmt.Println(describe(42), describe("go"), describe(3.5)) // Output: int:42 string:go other:3.5
}

// describe dùng type switch — cách KHÔNG cần reflect, nhanh và an toàn kiểu.
func describe(x any) string {
	switch v := x.(type) {
	case int:
		return "int:" + strconv.Itoa(v)
	case string:
		return "string:" + v
	default:
		return fmt.Sprintf("other:%v", v)
	}
}

// validate đọc tag `validate` và kiểm tra "required", "min=", "max=".
// Chấp nhận cả struct và pointer tới struct.
func validate(x any) error {
	v := reflect.ValueOf(x)
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return fmt.Errorf("validate: cần struct, nhận %v", v.Kind())
	}
	t := v.Type()
	var errs []error
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		tag, ok := f.Tag.Lookup("validate")
		if !ok || !f.IsExported() {
			continue
		}
		fv := v.Field(i)
		for _, rule := range strings.Split(tag, ",") {
			name, arg, _ := strings.Cut(rule, "=")
			switch name {
			case "required":
				if fv.IsZero() {
					errs = append(errs, fmt.Errorf("%s: required", f.Name))
				}
			case "min", "max":
				n, _ := strconv.ParseInt(arg, 10, 64)
				if fv.Kind() != reflect.Int {
					continue
				}
				if name == "min" && fv.Int() < n {
					errs = append(errs, fmt.Errorf("%s: phải >= %d", f.Name, n))
				}
				if name == "max" && fv.Int() > n {
					errs = append(errs, fmt.Errorf("%s: phải <= %d", f.Name, n))
				}
			}
		}
	}
	return errors.Join(errs...) // nil nếu errs rỗng
}

// fill điền struct từ map, key là tên trong tag json (bỏ phần ",omitempty").
func fill(dst any, data map[string]string) error {
	v := reflect.ValueOf(dst)
	if v.Kind() != reflect.Pointer || v.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("fill: cần pointer tới struct, nhận %T", dst)
	}
	v = v.Elem()
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		key, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		raw, ok := data[key]
		if !ok || key == "" {
			continue
		}
		fv := v.Field(i)
		switch fv.Kind() {
		case reflect.String:
			fv.SetString(raw)
		case reflect.Int, reflect.Int64:
			n, err := strconv.ParseInt(raw, 10, 64)
			if err != nil {
				return fmt.Errorf("fill %s: %w", f.Name, err)
			}
			fv.SetInt(n)
		default:
			return fmt.Errorf("fill %s: kiểu %v chưa hỗ trợ", f.Name, fv.Kind())
		}
	}
	return nil
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Thêm hỗ trợ kiểu bool cho fill (strconv.ParseBool).
//   2. Gọi reflect.ValueOf(u).Field(3).Interface() và đọc thông báo panic.
//   3. Viết hàm toMap(x any) map[string]any dùng tag json làm key.
