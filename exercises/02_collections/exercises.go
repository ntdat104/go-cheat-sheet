//go:build !solution

// Package collections chứa bài tập chặng 02 — Collections (array, slice, map, string).
//
// Cách làm: sửa các hàm trong file này rồi chạy
//
//	go test ./exercises/02_collections/
//
// Lời giải mẫu ở solution.go (go test -tags solution ./exercises/02_collections/).
// Lưu ý chung: KHÔNG được sửa slice/map đầu vào trừ khi đề bài cho phép.
package collections

// Bài 1 (dễ) — Reverse trả về slice MỚI chứa các phần tử của s theo thứ tự ngược lại.
// Không được thay đổi s.
//
// Ví dụ: Reverse([]int{1, 2, 3}) == []int{3, 2, 1}
// Gợi ý: make([]int, len(s)) rồi điền từ cuối; hoặc slices.Clone + slices.Reverse.
func Reverse(s []int) []int {
	// TODO: viết code ở đây
	return nil
}

// Bài 2 (dễ) — Unique loại bỏ phần tử trùng lặp, GIỮ thứ tự xuất hiện đầu tiên.
// Không được thay đổi s.
//
// Ví dụ: Unique([]int{3, 1, 3, 2, 1}) == []int{3, 1, 2}
// Gợi ý: dùng map[int]bool (hoặc map[int]struct{}) làm "set" để nhớ phần tử đã gặp.
func Unique(s []int) []int {
	// TODO: viết code ở đây
	return nil
}

// Bài 3 (dễ) — ReverseString đảo ngược chuỗi theo KÝ TỰ (rune), đúng với UTF-8.
//
// Ví dụ: ReverseString("Việt Nam") == "maN tệiV"
// Gợi ý: đảo theo byte sẽ làm hỏng ký tự nhiều byte; chuyển sang []rune.
func ReverseString(s string) string {
	// TODO: viết code ở đây
	return ""
}

// Bài 4 (trung bình) — WordFreq đếm tần suất từ trong text. Từ được tách theo khoảng trắng
// (strings.Fields) và chuẩn hóa về chữ thường (strings.ToLower). Text rỗng → map rỗng (len 0).
//
// Ví dụ: WordFreq("Go go GO là") == map[string]int{"go": 3, "là": 1}
// Gợi ý: zero value của int giúp `m[w]++` hoạt động ngay cả khi w chưa có trong map.
func WordFreq(text string) map[string]int {
	// TODO: viết code ở đây
	return nil
}

// Bài 5 (trung bình) — Chunk chia s thành các slice con có tối đa size phần tử.
// size <= 0 → trả về nil. Các chunk phải ĐỘC LẬP: append vào một chunk không được
// ghi đè dữ liệu của chunk kế tiếp hay của s.
//
// Ví dụ: Chunk([]int{1, 2, 3, 4, 5}, 2) == [][]int{{1, 2}, {3, 4}, {5}}
// Gợi ý: dùng full slice expression s[lo:hi:hi] hoặc slices.Clone để cắt đứt aliasing.
func Chunk(s []int, size int) [][]int {
	// TODO: viết code ở đây
	return nil
}

// Bài 6 (khó) — Transpose chuyển vị ma trận m (m có R hàng, mỗi hàng C cột, C giống nhau)
// thành ma trận C hàng, R cột. Ma trận rỗng (0 hàng hoặc 0 cột) → trả về slice rỗng (len 0).
//
// Ví dụ: Transpose([][]int{{1, 2, 3}, {4, 5, 6}}) == [][]int{{1, 4}, {2, 5}, {3, 6}}
// Gợi ý: cấp phát trước bằng make cho từng hàng của kết quả.
func Transpose(m [][]int) [][]int {
	// TODO: viết code ở đây
	return nil
}

// Bài 7 (tổng hợp) — TopKWords trả về k từ xuất hiện nhiều nhất trong text
// (dùng cùng quy tắc tách/chuẩn hóa như WordFreq). Sắp xếp theo:
//  1. tần suất GIẢM dần,
//  2. nếu bằng nhau thì theo thứ tự từ điển TĂNG dần (so sánh string thông thường).
//
// k <= 0 → nil. Nếu số từ khác nhau < k thì trả về tất cả.
//
// Ví dụ: TopKWords("b a c b a b", 2) == []string{"b", "a"}
// Gợi ý: WordFreq → lấy keys (slices.Collect(maps.Keys(m))) → slices.SortFunc với
// hàm so sánh 2 tiêu chí (cmp.Compare) → cắt k phần tử đầu.
func TopKWords(text string, k int) []string {
	// TODO: viết code ở đây
	return nil
}
