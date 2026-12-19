// Bài 10.06 — Phân tích URL (net/url)
// Nguồn: https://gobyexample.com/url-parsing (mở rộng thêm)
// Chạy:  go run ./lessons/10_stdlib_utilities/06_url_parsing
//
// Mục tiêu:
//   - Tách URL thành scheme, user info, host, port, path, query, fragment.
//   - Đọc/ghi query string với url.Values; xây URL an toàn bằng url.URL / JoinPath.
//   - Escape đúng chỗ: QueryEscape vs PathEscape; hiểu Path vs RawPath.
//   - Biết bẫy: url.Parse rất "dễ dãi", ResolveReference, không log mật khẩu trong URL.
package main

import (
	"fmt"
	"net"
	"net/url"
)

func main() {
	/* ======================= 1. Ví dụ gốc gobyexample ======================= */
	fmt.Println("==== 1. url.Parse ====")
	// URL mẫu có đủ: scheme, thông tin đăng nhập, host, port, path, query, fragment.
	s := "postgres://user:pass@host.com:5432/path?k=v#f"

	u, err := url.Parse(s)
	if err != nil {
		panic(err)
	}

	fmt.Println(u.Scheme) // Output: postgres

	// User chứa thông tin xác thực; Username/Password lấy từng phần.
	fmt.Println(u.User)            // Output: user:pass
	fmt.Println(u.User.Username()) // Output: user
	p, _ := u.User.Password()
	fmt.Println(p) // Output: pass

	// Host gồm cả hostname và port; tách bằng net.SplitHostPort (hoặc u.Hostname()/u.Port()).
	fmt.Println(u.Host) // Output: host.com:5432
	host, port, _ := net.SplitHostPort(u.Host)
	fmt.Println(host) // Output: host.com
	fmt.Println(port) // Output: 5432

	fmt.Println(u.Path)     // Output: /path
	fmt.Println(u.Fragment) // Output: f

	// RawQuery là chuỗi "k=v"; ParseQuery chuyển thành map[string][]string.
	fmt.Println(u.RawQuery) // Output: k=v
	m, _ := url.ParseQuery(u.RawQuery)
	fmt.Println(m)         // Output: map[k:[v]]
	fmt.Println(m["k"][0]) // Output: v

	/* ======================= 2. Tiện ích của *url.URL ======================= */
	fmt.Println("\n==== 2. Helpers ====")
	fmt.Println(u.Hostname(), u.Port()) // Output: host.com 5432  (xử lý được cả IPv6 [::1]:80)
	v6, _ := url.Parse("http://[::1]:8080/x")
	fmt.Println(v6.Hostname(), v6.Port()) // Output: ::1 8080
	// Redacted() thay mật khẩu bằng xxxxx — dùng khi LOG URL kết nối DB.
	fmt.Println(u.Redacted()) // Output: postgres://user:xxxxx@host.com:5432/path?k=v#f
	// GOTCHA: in u.String() hay chuỗi gốc vào log sẽ lộ mật khẩu.
	fmt.Println(u.Query().Get("k"), u.Query().Get("missing") == "") // Output: v true
	fmt.Println(u.RequestURI())                                     // Output: /path?k=v

	/* ======================= 3. url.Values: đọc & xây query ======================= */
	fmt.Println("\n==== 3. url.Values ====")
	q, _ := url.ParseQuery("tag=go&tag=web&q=xin+ch%C3%A0o&empty=")
	fmt.Println(q["tag"])                   // Output: [go web]   (một key có thể có nhiều giá trị)
	fmt.Println(q.Get("tag"))               // Output: go         (Get chỉ lấy giá trị đầu)
	fmt.Println(q.Get("q"))                 // Output: xin chào   (đã được decode: + → space, %C3%A0 → à)
	fmt.Println(q.Has("empty"), q.Has("x")) // Output: true false

	params := url.Values{}
	params.Set("q", "go & rust")
	params.Add("page", "2")
	params.Add("tag", "a b")
	params.Add("tag", "c/d")
	fmt.Println(params.Encode()) // Output: page=2&q=go+%26+rust&tag=a+b&tag=c%2Fd  (key được sắp xếp)

	// Xây URL hoàn chỉnh bằng struct — an toàn hơn nối chuỗi.
	built := url.URL{
		Scheme:   "https",
		Host:     "api.example.com",
		Path:     "/v1/search/món ăn",
		RawQuery: params.Encode(),
	}
	fmt.Println(built.String())
	// Output: https://api.example.com/v1/search/m%C3%B3n%20%C4%83n?page=2&q=go+%26+rust&tag=a+b&tag=c%2Fd

	// Sửa query của URL có sẵn: lấy Query(), sửa, rồi gán lại RawQuery.
	qq := u.Query()
	qq.Set("sslmode", "disable")
	u.RawQuery = qq.Encode()
	fmt.Println(u.Redacted()) // Output: postgres://user:xxxxx@host.com:5432/path?k=v&sslmode=disable#f
	// GOTCHA: u.Query() trả về BẢN SAO; sửa nó mà quên gán lại RawQuery thì URL không đổi.

	/* ======================= 4. Escape ======================= */
	fmt.Println("\n==== 4. Escaping ====")
	raw := "a b/c?d=é"
	fmt.Println(url.QueryEscape(raw)) // Output: a+b%2Fc%3Fd%3D%C3%A9  (cho giá trị query)
	fmt.Println(url.PathEscape(raw))  // Output: a%20b%2Fc%3Fd=%C3%A9  (cho MỘT đoạn path)
	un, _ := url.QueryUnescape("a+b%2Fc")
	fmt.Println(un) // Output: a b/c
	// GOTCHA: dùng QueryEscape cho path sẽ ra "+" thay vì "%20" — server hiểu "+" trong path là dấu cộng thật.

	// JoinPath (Go 1.19): nối path và tự xử lý dấu "/".
	j, _ := url.JoinPath("https://api.example.com/v1/", "users", "42", "../43")
	fmt.Println(j) // Output: https://api.example.com/v1/users/43

	// Path đã decode vs EscapedPath giữ nguyên dạng mã hoá (quan trọng khi path chứa %2F).
	ep, _ := url.Parse("https://x.io/files/a%2Fb.txt")
	fmt.Println(ep.Path, "|", ep.EscapedPath()) // Output: /files/a/b.txt | /files/a%2Fb.txt

	/* ======================= 5. Tham chiếu tương đối & bẫy ======================= */
	fmt.Println("\n==== 5. Relative refs & gotchas ====")
	base, _ := url.Parse("https://go.dev/doc/tutorial/")
	for _, ref := range []string{"getting-started", "../effective_go", "/blog", "//pkg.go.dev/fmt", "?q=1"} {
		r, _ := url.Parse(ref)
		fmt.Println(base.ResolveReference(r))
	}
	// Output:
	// https://go.dev/doc/tutorial/getting-started
	// https://go.dev/doc/effective_go
	// https://go.dev/blog
	// https://pkg.go.dev/fmt
	// https://go.dev/doc/tutorial/?q=1

	// GOTCHA: url.Parse chấp nhận gần như mọi chuỗi → "không lỗi" KHÔNG có nghĩa là URL hợp lệ.
	weird, err := url.Parse("example.com/path")
	fmt.Printf("scheme=%q host=%q path=%q err=%v\n", weird.Scheme, weird.Host, weird.Path, err)
	// Output: scheme="" host="" path="example.com/path" err=<nil>
	// TIP: validate URL tuyệt đối bằng url.ParseRequestURI + kiểm tra Scheme và Host khác rỗng.
	_, err = url.ParseRequestURI("example.com/path")
	fmt.Println(err) // Output: parse "example.com/path": invalid URI for request

	_, err = url.Parse("http://[bad")
	fmt.Println(err) // Output: parse "http://[bad": missing ']' in host
	_, err = url.Parse("http://host:port")
	fmt.Println(err) // Output: parse "http://host:port": invalid port ":port" after host
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Viết hàm thêm tham số utm_source=newsletter vào mọi URL, giữ nguyên query cũ.
//   2. Từ "mysql://root:secret@10.0.0.5/shop?parseTime=true" in ra DSN đã ẩn mật khẩu.
//   3. Chứng minh u.Query() trả về bản sao bằng cách sửa nó mà không gán lại RawQuery.
