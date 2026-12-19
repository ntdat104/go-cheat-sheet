// Bài 14.03 — Mocking bằng interface (không cần framework)
// Nguồn: bổ sung
// Chạy:  go run ./lessons/14_testing/03_mocking_with_interfaces
//
//	go test -v ./lessons/14_testing/03_mocking_with_interfaces
//
// Mục tiêu:
//   - Dependency injection (DI) qua interface nhỏ: code phụ thuộc "hành vi", không phụ thuộc cài đặt.
//   - Viết test double thủ công: fake (cài đặt đơn giản chạy được), stub (trả kết quả soạn sẵn),
//     spy (ghi lại lời gọi để kiểm tra).
//   - Tiêm thời gian (Clock) và URL (baseURL) để test chạy xác định, không cần mạng thật.
//   - Idiom: "accept interfaces, return structs"; interface do NGƯỜI DÙNG định nghĩa.
//
// Phần test nằm ở main_test.go — đọc nó cùng file này.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"
)

/* ======================= 1. Domain + interface nhỏ ======================= */

type User struct {
	ID       int
	Name     string
	Email    string
	Birthday time.Time
}

var ErrUserNotFound = errors.New("user not found")

// UserRepo — chỉ khai báo ĐÚNG những method service cần (1 method).
// TIP: interface nhỏ dễ fake. Interface 20 method = test phải fake 20 method.
type UserRepo interface {
	FindByID(ctx context.Context, id int) (User, error)
}

// Mailer — gửi email.
type Mailer interface {
	Send(to, subject, body string) error
}

// Clock — tiêm thời gian. GOTCHA: gọi time.Now() trực tiếp trong logic
// làm test phụ thuộc vào ngày chạy test → test "lúc pass lúc fail".
type Clock interface {
	Now() time.Time
}

// MailerFunc — adapter kiểu hàm (giống http.HandlerFunc): biến một hàm thành Mailer.
// Rất tiện để tạo stub ngay trong test bằng một closure.
type MailerFunc func(to, subject, body string) error

func (f MailerFunc) Send(to, subject, body string) error { return f(to, subject, body) }

/* ======================= 2. Service nhận dependency qua constructor ======================= */

// GreetingService là struct cụ thể ("return structs"), nhận interface ("accept interfaces").
type GreetingService struct {
	repo   UserRepo
	mailer Mailer
	clock  Clock
}

func NewGreetingService(repo UserRepo, mailer Mailer, clock Clock) *GreetingService {
	return &GreetingService{repo: repo, mailer: mailer, clock: clock}
}

// SendBirthdayGreeting gửi lời chúc nếu hôm nay là sinh nhật user.
// Trả về (đã gửi?, lỗi).
func (s *GreetingService) SendBirthdayGreeting(ctx context.Context, id int) (bool, error) {
	u, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return false, fmt.Errorf("birthday greeting for %d: %w", id, err)
	}
	now := s.clock.Now()
	if now.Month() != u.Birthday.Month() || now.Day() != u.Birthday.Day() {
		return false, nil
	}
	age := now.Year() - u.Birthday.Year()
	body := fmt.Sprintf("Chúc mừng sinh nhật %s! Tuổi %d thật rực rỡ.", u.Name, age)
	if err := s.mailer.Send(u.Email, "Happy birthday 🎂", body); err != nil {
		return false, fmt.Errorf("send mail: %w", err)
	}
	return true, nil
}

/* ======================= 3. Cài đặt "thật" (production) ======================= */

type realClock struct{}

func (realClock) Now() time.Time { return time.Now() }

// memoryRepo — ở production có thể là PostgresRepo; service không cần biết.
type memoryRepo struct{ users map[int]User }

func (r *memoryRepo) FindByID(_ context.Context, id int) (User, error) {
	u, ok := r.users[id]
	if !ok {
		return User{}, ErrUserNotFound
	}
	return u, nil
}

// consoleMailer — giả lập SMTP bằng cách in ra writer.
type consoleMailer struct{ w io.Writer }

func (m consoleMailer) Send(to, subject, body string) error {
	_, err := fmt.Fprintf(m.w, "[mail] to=%s subject=%q body=%q\n", to, subject, body)
	return err
}

// fixedClock — đồng hồ "đứng yên", dùng trong main để output xác định
// (và cũng chính là fake dùng trong test).
type fixedClock struct{ t time.Time }

func (c fixedClock) Now() time.Time { return c.t }

// Compile-time check: nếu type không còn thỏa interface → lỗi biên dịch ngay.
var (
	_ UserRepo = (*memoryRepo)(nil)
	_ Mailer   = consoleMailer{}
	_ Mailer   = MailerFunc(nil)
	_ Clock    = realClock{}
)

/* ======================= 4. Client gọi API ngoài: tiêm baseURL + *http.Client ======================= */

// WeatherClient gọi một API thời tiết. baseURL và HTTP client được tiêm vào →
// test trỏ baseURL tới httptest.Server (fake của API thật).
type WeatherClient struct {
	BaseURL string
	HTTP    *http.Client
}

func (c *WeatherClient) TempC(ctx context.Context, city string) (float64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/v1/weather?city="+city, nil)
	if err != nil {
		return 0, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("weather api: status %d", resp.StatusCode)
	}
	var out struct {
		TempC float64 `json:"temp_c"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return 0, fmt.Errorf("weather api: %w", err)
	}
	return out.TempC, nil
}

func main() {
	ctx := context.Background()
	repo := &memoryRepo{users: map[int]User{
		1: {ID: 1, Name: "Lan", Email: "lan@example.com", Birthday: time.Date(1995, 3, 15, 0, 0, 0, 0, time.UTC)},
		2: {ID: 2, Name: "Minh", Email: "minh@example.com", Birthday: time.Date(2000, 12, 1, 0, 0, 0, 0, time.UTC)},
	}}

	/* ======================= 1. Lắp ráp (wiring) dependency ======================= */
	fmt.Println("==== 1. Wiring ====")
	// Production: NewGreetingService(repo, smtpMailer, realClock{}).
	// Ở đây dùng fixedClock để output xác định — chính nhờ DI mà làm được việc này.
	var out strings.Builder
	svc := NewGreetingService(repo, consoleMailer{w: &out}, fixedClock{time.Date(2026, 3, 15, 9, 0, 0, 0, time.UTC)})

	sent, err := svc.SendBirthdayGreeting(ctx, 1)
	fmt.Println(sent, err) // Output: true <nil>
	fmt.Print(out.String())
	// Output: [mail] to=lan@example.com subject="Happy birthday 🎂" body="Chúc mừng sinh nhật Lan! Tuổi 31 thật rực rỡ."

	sent, err = svc.SendBirthdayGreeting(ctx, 2)
	fmt.Println(sent, err) // Output: false <nil>

	_, err = svc.SendBirthdayGreeting(ctx, 99)
	fmt.Println(err, errors.Is(err, ErrUserNotFound)) // Output: birthday greeting for 99: user not found true

	/* ======================= 2. Stub bằng MailerFunc ======================= */
	fmt.Println("==== 2. Stub bằng MailerFunc ====")
	failing := MailerFunc(func(to, subject, body string) error { return errors.New("smtp down") })
	svc2 := NewGreetingService(repo, failing, fixedClock{time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC)})
	_, err = svc2.SendBirthdayGreeting(ctx, 1)
	fmt.Println(err) // Output: send mail: smtp down

	/* ======================= 3. Fake API ngoài bằng httptest ======================= */
	fmt.Println("==== 3. Fake API bằng httptest ====")
	fakeAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"temp_c": 31.5, "city": %q}`, r.URL.Query().Get("city"))
	}))
	defer fakeAPI.Close()
	wc := &WeatherClient{BaseURL: fakeAPI.URL, HTTP: fakeAPI.Client()}
	temp, err := wc.TempC(ctx, "hanoi")
	fmt.Println(temp, err) // Output: 31.5 <nil>

	// TIP: các loại test double —
	//   stub:  trả kết quả soạn sẵn (MailerFunc trả lỗi).
	//   fake:  cài đặt thật nhưng đơn giản (memoryRepo thay cho DB).
	//   spy:   ghi lại lời gọi để assert sau (xem spyMailer trong main_test.go).
	//   mock:  spy + tự kiểm tra kỳ vọng (gomock, testify/mock) — thường KHÔNG cần ở Go.
	// GOTCHA: đừng tạo interface "cho có" khi chỉ có một cài đặt và không cần test
	// thay thế — interface nên được định nghĩa ở phía DÙNG khi thật sự cần.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Thêm Logger interface vào GreetingService và viết spy logger trong test.
//   2. Cho WeatherClient một Timeout và viết test với fake API cố tình chậm.
//   3. Viết fakeRepo trả lỗi ngẫu nhiên lần thứ N (fault injection) để test retry.
