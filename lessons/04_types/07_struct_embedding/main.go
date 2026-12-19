// Bài 04.07 — Struct embedding (nhúng struct)
// Nguồn: https://gobyexample.com/struct-embedding (mở rộng thêm)
// Chạy:  go run ./lessons/04_types/07_struct_embedding
//
// Mục tiêu:
//   - Nhúng struct để tái sử dụng field/method (composition, không phải kế thừa).
//   - Hiểu "promotion" (thăng cấp) field/method và quy tắc shadowing (che khuất).
//   - Nhúng struct để "thừa hưởng" việc implement interface; nhúng interface vào struct.
//   - Biết các bẫy: không có đa hình kiểu OOP, xung đột tên cùng độ sâu.
package main

import (
	"fmt"
	"sort"
	"sync"
)

type base struct {
	num int
}

func (b base) describe() string {
	return fmt.Sprintf("base with num=%v", b.num)
}

// container NHÚNG base: khai báo giống field nhưng không có tên.
type container struct {
	base
	str string
}

/* ---------- Shadowing ---------- */

type Animal struct{ Name string }

func (a Animal) Speak() string { return a.Name + " phát ra âm thanh" }
func (a Animal) Intro() string { return "Tôi là " + a.Name + ": " + a.Speak() }

type Dog struct {
	Animal
	Name string // che khuất Animal.Name
}

// Speak của Dog che khuất Animal.Speak.
func (d Dog) Speak() string { return d.Name + " sủa gâu gâu" }

/* ---------- Nhúng sync.Mutex ---------- */

// SafeCounter nhúng sync.Mutex => có luôn method Lock/Unlock.
// GOTCHA: Lock/Unlock trở thành method PUBLIC của SafeCounter. Nếu không muốn lộ ra API,
// dùng field có tên: `mu sync.Mutex`.
type SafeCounter struct {
	sync.Mutex
	n int
}

/* ---------- Nhúng interface vào struct ---------- */

// reverse nhúng sort.Interface: có sẵn Len, Swap từ giá trị bên trong, chỉ ghi đè Less.
// Đây chính là cách sort.Reverse được cài đặt trong stdlib.
type reverse struct {
	sort.Interface
}

func (r reverse) Less(i, j int) bool { return r.Interface.Less(j, i) }

// Logger interface + struct nhúng interface để "decorate" một phần hành vi.
type Logger interface {
	Log(msg string)
	Level() string
}

type stdLogger struct{}

func (stdLogger) Log(msg string) { fmt.Println("[log]", msg) }
func (stdLogger) Level() string  { return "info" }

type prefixLogger struct {
	Logger // mọi method chưa ghi đè sẽ được chuyển tiếp tới Logger bên trong
	prefix string
}

func (p prefixLogger) Log(msg string) { p.Logger.Log(p.prefix + msg) }

func main() {
	/* ======================= 1. Promotion ======================= */
	fmt.Println("==== 1. Promotion ====")
	// Khi khởi tạo bằng literal, phải khởi tạo phần nhúng tường minh; tên kiểu là tên field.
	co := container{
		base: base{
			num: 1,
		},
		str: "some name",
	}

	// Field của base được "thăng cấp": truy cập trực tiếp co.num.
	fmt.Printf("co={num: %v, str: %v}\n", co.num, co.str) // Output: co={num: 1, str: some name}

	// Hoặc viết đầy đủ đường dẫn.
	fmt.Println("also num:", co.base.num) // Output: also num: 1

	// Method của base cũng được thăng cấp lên container.
	fmt.Println("describe:", co.describe()) // Output: describe: base with num=1

	type describer interface {
		describe() string
	}

	// container implement describer nhờ nhúng base.
	var d describer = co
	fmt.Println("describer:", d.describe()) // Output: describer: base with num=1

	/* ======================= 2. Shadowing ======================= */
	fmt.Println("==== 2. Shadowing ====")
	dog := Dog{Animal: Animal{Name: "động vật"}, Name: "Mực"}
	fmt.Println(dog.Name, "|", dog.Animal.Name) // Output: Mực | động vật
	fmt.Println(dog.Speak())                    // Output: Mực sủa gâu gâu
	fmt.Println(dog.Animal.Speak())             // Output: động vật phát ra âm thanh

	// GOTCHA QUAN TRỌNG: KHÔNG có virtual method / đa hình kiểu OOP!
	// dog.Intro() thực chất là dog.Animal.Intro(): receiver là Animal, nên bên trong
	// a.Speak() gọi Animal.Speak, KHÔNG phải Dog.Speak.
	fmt.Println(dog.Intro()) // Output: Tôi là động vật: động vật phát ra âm thanh
	// => Embedding là composition ("has-a" + chuyển tiếp method), không phải inheritance ("is-a").
	// Muốn đa hình, hãy dùng interface.

	// GOTCHA: nếu 2 kiểu nhúng ở CÙNG độ sâu có cùng tên field/method, truy cập tắt bị
	// lỗi "ambiguous selector" — chỉ báo lỗi khi bạn thực sự dùng tên đó.

	// Dog KHÔNG thể gán vào biến kiểu Animal: var a Animal = dog // compile error.
	var a Animal = dog.Animal // phải lấy phần nhúng tường minh
	fmt.Println(a.Name)       // Output: động vật

	/* ======================= 3. Nhúng sync.Mutex ======================= */
	fmt.Println("==== 3. Nhúng sync.Mutex ====")
	var sc SafeCounter
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() { // sync.WaitGroup.Go có từ Go 1.25
			sc.Lock()
			sc.n++
			sc.Unlock()
		})
	}
	wg.Wait()
	fmt.Println(sc.n) // Output: 100

	/* ======================= 4. Nhúng pointer ======================= */
	fmt.Println("==== 4. Nhúng pointer ====")
	// Có thể nhúng *T. Khi đó nhiều struct có thể CHIA SẺ cùng một T.
	type wrapper struct{ *base }
	shared := &base{num: 7}
	w1, w2 := wrapper{shared}, wrapper{shared}
	w1.num = 8
	fmt.Println(w2.num) // Output: 8
	// GOTCHA: nhúng *T mà để nil => truy cập field promoted sẽ panic nil pointer.

	/* ======================= 5. Nhúng interface vào struct ======================= */
	fmt.Println("==== 5. Nhúng interface vào struct ====")
	nums := []int{3, 1, 2}
	sort.Sort(reverse{sort.IntSlice(nums)})
	fmt.Println(nums) // Output: [3 2 1]

	var lg Logger = prefixLogger{Logger: stdLogger{}, prefix: "[api] "}
	lg.Log("started")       // Output: [log] [api] started
	fmt.Println(lg.Level()) // Output: info   (chuyển tiếp tới stdLogger)

	// GOTCHA: nhúng interface mà để nil => struct vẫn "implement" interface ở compile time
	// nhưng gọi method chưa ghi đè sẽ panic lúc runtime. Hay gặp khi viết mock trong test:
	//   type fakeStore struct{ Store }  // chỉ ghi đè vài method, method khác panic nếu bị gọi.
	// TIP: Ưu tiên composition qua embedding cho "chuyển tiếp hành vi"; tránh cây nhúng sâu nhiều tầng.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Tạo struct Cat nhúng Animal nhưng không định nghĩa Speak — gọi Cat.Speak() in gì?
//   2. Nhúng thêm struct khác có field Name vào Dog ở cùng cấp với Animal, rồi xoá field Name
//      của Dog — đọc lỗi "ambiguous selector".
//   3. Đổi SafeCounter dùng `mu sync.Mutex` (không nhúng) và sửa phần còn lại cho đúng.
