// Bài 05.03 — Range over iterators (Go 1.23+)
// Nguồn: https://gobyexample.com/range-over-iterators (mở rộng thêm)
// Chạy:  go run ./lessons/05_generics_iterators/03_range_over_iterators
//
// Mục tiêu:
//   - Hiểu iterator là hàm func(yield func(T) bool); iter.Seq và iter.Seq2.
//   - Viết iterator cho kiểu riêng, iterator vô hạn, dừng sớm bằng break.
//   - Dùng iterator trong stdlib: slices.All/Values/Collect/Sorted, maps.Keys/Values, strings.SplitSeq.
//   - Biến push iterator thành pull iterator với iter.Pull; viết adapter Filter/Map/Take.
package main

import (
	"fmt"
	"iter"
	"maps"
	"slices"
	"strings"
)

type List[T any] struct {
	head, tail *element[T]
}

type element[T any] struct {
	next *element[T]
	val  T
}

func (lst *List[T]) Push(v T) {
	if lst.tail == nil {
		lst.head = &element[T]{val: v}
		lst.tail = lst.head
	} else {
		lst.tail.next = &element[T]{val: v}
		lst.tail = lst.tail.next
	}
}

// All trả về iterator. iter.Seq[T] chính là: func(yield func(T) bool).
func (lst *List[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		// Hàm iterator gọi yield cho từng phần tử. yield trả về false khi vòng range
		// muốn dừng (break/return) => iterator PHẢI dừng ngay.
		for e := lst.head; e != nil; e = e.next {
			if !yield(e.val) {
				return
			}
		}
	}
}

// genFib: iterator không cần cấu trúc dữ liệu bên dưới và có thể VÔ HẠN.
func genFib() iter.Seq[int] {
	return func(yield func(int) bool) {
		a, b := 1, 1
		for {
			if !yield(a) {
				return
			}
			a, b = b, a+b
		}
	}
}

// Enumerate: iter.Seq2[K, V] = func(yield func(K, V) bool) — dùng với `for k, v := range`.
func (lst *List[T]) Enumerate() iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		i := 0
		for e := lst.head; e != nil; e = e.next {
			if !yield(i, e.val) {
				return
			}
			i++
		}
	}
}

/* ---------- Adapter: nhận Seq trả về Seq (lazy — chỉ tính khi được kéo) ---------- */

func Filter[T any](seq iter.Seq[T], keep func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range seq {
			if keep(v) && !yield(v) {
				return
			}
		}
	}
}

func Map[T, U any](seq iter.Seq[T], f func(T) U) iter.Seq[U] {
	return func(yield func(U) bool) {
		for v := range seq {
			if !yield(f(v)) {
				return
			}
		}
	}
}

func Take[T any](seq iter.Seq[T], n int) iter.Seq[T] {
	return func(yield func(T) bool) {
		if n <= 0 {
			return
		}
		i := 0
		for v := range seq {
			if !yield(v) {
				return
			}
			i++
			if i == n {
				return
			}
		}
	}
}

// Countdown: iterator dạng hàm (không cần kiểu) — range-over-func cũng nhận func trực tiếp.
func Countdown(n int) func(func(int) bool) {
	return func(yield func(int) bool) {
		for i := n; i > 0; i-- {
			if !yield(i) {
				return
			}
		}
	}
}

func main() {
	/* ======================= 1. Iterator cơ bản ======================= */
	fmt.Println("==== 1. Iterator cơ bản ====")
	lst := List[int]{}
	lst.Push(10)
	lst.Push(13)
	lst.Push(23)

	for e := range lst.All() {
		fmt.Println(e)
	}
	// Output:
	// 10
	// 13
	// 23

	// slices.Collect gom mọi giá trị của iterator vào slice.
	all := slices.Collect(lst.All())
	fmt.Println("all:", all) // Output: all: [10 13 23]

	for i, v := range lst.Enumerate() {
		fmt.Print(i, ":", v, " ")
	}
	fmt.Println() // Output: 0:10 1:13 2:23

	/* ======================= 2. Iterator vô hạn & dừng sớm ======================= */
	fmt.Println("==== 2. Iterator vô hạn & dừng sớm ====")
	for n := range genFib() {
		// Khi gặp break hoặc return, yield trả về false.
		if n >= 10 {
			break
		}
		fmt.Print(n, " ")
	}
	fmt.Println() // Output: 1 1 2 3 5 8

	// GOTCHA: iterator BỎ QUA giá trị trả về của yield và tiếp tục gọi yield sau khi đã nhận
	// false => runtime panic: "range function continued iteration after function for loop body returned false".
	func() {
		defer func() { fmt.Println("panic:", recover() != nil) }() // Output: panic: true
		bad := func(yield func(int) bool) {
			yield(1)
			yield(2) // không kiểm tra kết quả!
		}
		for v := range bad {
			_ = v
			break
		}
	}()

	for i := range Countdown(3) {
		fmt.Print(i, " ")
	}
	fmt.Println() // Output: 3 2 1

	/* ======================= 3. Iterator trong stdlib ======================= */
	fmt.Println("==== 3. Iterator trong stdlib ====")
	fruits := []string{"cam", "táo", "chuối"}
	for i, f := range slices.All(fruits) { // Seq2[int, string]
		fmt.Print(i, "=", f, " ")
	}
	fmt.Println()                                      // Output: 0=cam 1=táo 2=chuối
	fmt.Println(slices.Collect(slices.Values(fruits))) // Output: [cam táo chuối]
	for _, f := range slices.Backward(fruits) {
		fmt.Print(f, " ")
	}
	fmt.Println() // Output: chuối táo cam

	ages := map[string]int{"An": 30, "Bình": 25, "Chi": 35}
	// GOTCHA: thứ tự duyệt map là ngẫu nhiên; maps.Keys trả về iterator, cần sắp xếp nếu muốn ổn định.
	fmt.Println(slices.Sorted(maps.Keys(ages)))        // Output: [An Bình Chi]
	fmt.Println(slices.Sorted(maps.Values(ages)))      // Output: [25 30 35]
	m2 := maps.Collect(slices.All([]string{"x", "y"})) // Seq2 -> map[int]string
	fmt.Println(m2)                                    // Output: map[0:x 1:y]

	// strings.SplitSeq / FieldsSeq (Go 1.24) — tách lười, không cấp phát slice.
	for part := range strings.SplitSeq("a,b,c", ",") {
		fmt.Print("[", part, "]")
	}
	fmt.Println() // Output: [a][b][c]

	/* ======================= 4. Adapter lazy: Filter / Map / Take ======================= */
	fmt.Println("==== 4. Adapter lazy: Filter / Map / Take ====")
	// 5 số Fibonacci chẵn đầu tiên, bình phương — trên iterator VÔ HẠN mà vẫn kết thúc.
	evens := Filter(genFib(), func(n int) bool { return n%2 == 0 })
	squares := Map(evens, func(n int) int { return n * n })
	fmt.Println(slices.Collect(Take(squares, 5))) // Output: [4 64 1156 20736 372100]

	/* ======================= 5. iter.Pull ======================= */
	fmt.Println("==== 5. iter.Pull ====")
	// Range là "push": iterator đẩy giá trị vào thân vòng lặp. Đôi khi cần "pull": tự kéo từng
	// giá trị — ví dụ duyệt song song 2 iterator (zip, merge).
	next, stop := iter.Pull(genFib())
	defer stop() // GOTCHA: LUÔN gọi stop() nếu không kéo hết, tránh rò rỉ tài nguyên.
	for range 4 {
		v, ok := next()
		fmt.Print(v, ok, " ")
	}
	fmt.Println() // Output: 1 true 1 true 2 true 3 true

	// zip 2 iterator bằng Pull
	nA, sA := iter.Pull(slices.Values([]string{"a", "b", "c"}))
	defer sA()
	for n := range Countdown(5) {
		s, ok := nA()
		if !ok {
			break
		}
		fmt.Print(s, n, " ")
	}
	fmt.Println() // Output: a5 b4 c3

	// TIP: quy ước đặt tên: method All() trả về mọi phần tử, Backward(), Keys(), Values()...
	// TIP: trả về iter.Seq thay vì slice khi dữ liệu lớn/vô hạn hoặc khi người gọi thường dừng sớm.
	// Nếu người gọi luôn cần toàn bộ và dữ liệu nhỏ, slice vẫn đơn giản hơn.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Viết Range(start, end, step int) iter.Seq[int].
//   2. Viết method Backward() iter.Seq[T] cho List (gợi ý: collect rồi duyệt ngược).
//   3. Viết Zip[A, B any](a iter.Seq[A], b iter.Seq[B]) iter.Seq2[A, B] dùng iter.Pull.
