package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

/* ======================= Test doubles viết tay ======================= */

// fakeRepo — FAKE: cài đặt chạy được, đơn giản (map), có thể cấu hình lỗi.
type fakeRepo struct {
	users map[int]User
	err   error // nếu khác nil: mọi lời gọi trả lỗi này (giả lập DB sập)
}

func (f *fakeRepo) FindByID(_ context.Context, id int) (User, error) {
	if f.err != nil {
		return User{}, f.err
	}
	u, ok := f.users[id]
	if !ok {
		return User{}, ErrUserNotFound
	}
	return u, nil
}

// sentMail ghi lại một lần gửi.
type sentMail struct{ To, Subject, Body string }

// spyMailer — SPY: ghi lại mọi lời gọi để test kiểm tra sau; có thể trả lỗi.
type spyMailer struct {
	sent []sentMail
	err  error
}

func (s *spyMailer) Send(to, subject, body string) error {
	s.sent = append(s.sent, sentMail{to, subject, body})
	return s.err
}

// Compile-time check cho test double.
var (
	_ UserRepo = (*fakeRepo)(nil)
	_ Mailer   = (*spyMailer)(nil)
	_ Clock    = fixedClock{}
)

func date(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

/* ======================= Test service ======================= */

func TestSendBirthdayGreeting(t *testing.T) {
	lan := User{ID: 1, Name: "Lan", Email: "lan@example.com", Birthday: date(1995, 3, 15)}
	dbDown := errors.New("db down")

	tests := []struct {
		name      string
		repo      *fakeRepo
		mailErr   error
		today     time.Time
		id        int
		wantSent  bool
		wantErrIs error // nil = không lỗi
		wantMails int
	}{
		{"birthday today", &fakeRepo{users: map[int]User{1: lan}}, nil, date(2026, 3, 15), 1, true, nil, 1},
		{"not birthday", &fakeRepo{users: map[int]User{1: lan}}, nil, date(2026, 3, 16), 1, false, nil, 0},
		{"user missing", &fakeRepo{users: map[int]User{}}, nil, date(2026, 3, 15), 1, false, ErrUserNotFound, 0},
		{"repo error", &fakeRepo{err: dbDown}, nil, date(2026, 3, 15), 1, false, dbDown, 0},
		{"mail error", &fakeRepo{users: map[int]User{1: lan}}, errSMTP, date(2026, 3, 15), 1, false, errSMTP, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mailer := &spyMailer{err: tt.mailErr}
			svc := NewGreetingService(tt.repo, mailer, fixedClock{tt.today})

			sent, err := svc.SendBirthdayGreeting(context.Background(), tt.id)

			if sent != tt.wantSent {
				t.Errorf("sent = %v, want %v", sent, tt.wantSent)
			}
			if tt.wantErrIs == nil && err != nil {
				t.Errorf("err = %v, want nil", err)
			}
			if tt.wantErrIs != nil && !errors.Is(err, tt.wantErrIs) {
				t.Errorf("err = %v, want errors.Is(..., %v)", err, tt.wantErrIs)
			}
			if len(mailer.sent) != tt.wantMails {
				t.Fatalf("gửi %d mail, want %d", len(mailer.sent), tt.wantMails)
			}
		})
	}
}

var errSMTP = errors.New("smtp down")

// Kiểm tra NỘI DUNG lời gọi qua spy.
func TestSendBirthdayGreetingContent(t *testing.T) {
	repo := &fakeRepo{users: map[int]User{7: {ID: 7, Name: "Huy", Email: "huy@x.vn", Birthday: date(2006, 1, 2)}}}
	mailer := &spyMailer{}
	svc := NewGreetingService(repo, mailer, fixedClock{date(2026, 1, 2)})

	if _, err := svc.SendBirthdayGreeting(context.Background(), 7); err != nil {
		t.Fatal(err)
	}
	got := mailer.sent[0]
	if got.To != "huy@x.vn" {
		t.Errorf("To = %q", got.To)
	}
	if !strings.Contains(got.Body, "Huy") || !strings.Contains(got.Body, "Tuổi 20") {
		t.Errorf("Body = %q, muốn chứa tên và tuổi 20", got.Body)
	}
}

// Stub nhanh bằng MailerFunc — không cần khai báo type mới.
func TestMailerFuncStub(t *testing.T) {
	calls := 0
	stub := MailerFunc(func(to, subject, body string) error {
		calls++
		return nil
	})
	repo := &fakeRepo{users: map[int]User{1: {Birthday: date(2000, 5, 5)}}}
	svc := NewGreetingService(repo, stub, fixedClock{date(2026, 5, 5)})
	if sent, _ := svc.SendBirthdayGreeting(context.Background(), 1); !sent || calls != 1 {
		t.Errorf("sent=%v calls=%d, want true 1", sent, calls)
	}
}

/* ======================= Fake HTTP API bằng httptest ======================= */

func TestWeatherClient(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
		want    float64
		wantErr string
	}{
		{
			name: "ok",
			handler: func(w http.ResponseWriter, r *http.Request) {
				// Fake cũng có thể kiểm tra request mà client gửi.
				if r.URL.Path != "/v1/weather" || r.URL.Query().Get("city") != "hue" {
					t.Errorf("request sai: %s", r.URL)
				}
				w.Write([]byte(`{"temp_c": 28.25}`))
			},
			want: 28.25,
		},
		{
			name:    "server error",
			handler: func(w http.ResponseWriter, r *http.Request) { http.Error(w, "boom", 500) },
			wantErr: "status 500",
		},
		{
			name:    "bad json",
			handler: func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`not json`)) },
			wantErr: "weather api",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(tt.handler)
			t.Cleanup(srv.Close)
			c := &WeatherClient{BaseURL: srv.URL, HTTP: srv.Client()}

			got, err := c.TempC(context.Background(), "hue")
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("err = %v, muốn chứa %q", err, tt.wantErr)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Errorf("got (%v, %v), want (%v, nil)", got, err, tt.want)
			}
		})
	}
}
