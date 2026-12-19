package domain

import (
	"testing"
	"time"
)

func TestBookingRequestValidate(t *testing.T) {
	t.Parallel()

	valid := BookingRequest{Date: "2026-03-28", Time: "09:00"}
	if err := valid.Validate(); err != nil {
		t.Errorf("валидный запрос отклонён: %v", err)
	}

	withEmail := BookingRequest{Date: "2026-03-28", Time: "09:00", Email: "user@example.com"}
	if err := withEmail.Validate(); err != nil {
		t.Errorf("запрос с email отклонён: %v", err)
	}

	tests := []struct {
		name string
		req  BookingRequest
	}{
		{"битая дата", BookingRequest{Date: "28.03.2026", Time: "09:00"}},
		{"битое время", BookingRequest{Date: "2026-03-28", Time: "nine"}},
		{"вне сетки", BookingRequest{Date: "2026-03-28", Time: "08:00"}},
		{"некратное время", BookingRequest{Date: "2026-03-28", Time: "09:15"}},
		{"плохой email", BookingRequest{Date: "2026-03-28", Time: "09:00", Email: "not-an-email"}},
	}
	for _, tt := range tests {
		if err := tt.req.Validate(); err == nil {
			t.Errorf("%s: ожидалась ошибка", tt.name)
		}
	}
}

func TestGenerateDemoUser(t *testing.T) {
	t.Parallel()

	now := time.UnixMilli(1774622445303)
	name, email := GenerateDemoUser(now)
	if name != "Demo User 1774622445303" {
		t.Errorf("неверное имя демо-пользователя: %q", name)
	}
	if email != "demo-1774622445303@example.com" {
		t.Errorf("неверный email демо-пользователя: %q", email)
	}
}

func TestNormalize(t *testing.T) {
	t.Parallel()

	now := time.UnixMilli(1000)

	// Пустые имя и email — создаётся демо-пользователь.
	r := BookingRequest{Date: "2026-03-28", Time: "09:00"}
	r = r.Normalize(now)
	if r.Name != "Demo User 1000" || r.Email != "demo-1000@example.com" {
		t.Errorf("демо-пользователь не подставлен: %q %q", r.Name, r.Email)
	}

	// Только email — имя берётся из локальной части.
	r = BookingRequest{Date: "2026-03-28", Time: "09:00", Email: "ivan@example.com"}
	r = r.Normalize(now)
	if r.Name != "ivan" {
		t.Errorf("ожидалось имя ivan, получено %q", r.Name)
	}

	// Только имя — добавляется demo-email.
	r = BookingRequest{Date: "2026-03-28", Time: "09:00", Name: "Иван"}
	r = r.Normalize(now)
	if r.Email != "demo-1000@example.com" {
		t.Errorf("ожидался demo-email, получено %q", r.Email)
	}
}

func TestIsPast(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 28, 12, 0, 0, 0, time.Local)
	if !IsPast("2026-03-28", "09:00", now) {
		t.Error("прошедший слот не определён как прошедший")
	}
	if IsPast("2026-03-28", "15:00", now) {
		t.Error("будущий слот определён как прошедший")
	}
	if !IsPast("2026-03-27", "17:30", now) {
		t.Error("вчерашний слот не определён как прошедший")
	}
}

func TestIsPastInvalidInput(t *testing.T) {
	t.Parallel()

	// Некорректные дата и время не парсятся — слот считается прошедшим.
	now := time.Date(2026, 3, 28, 12, 0, 0, 0, time.Local)
	if !IsPast("28.03.2026", "09:00", now) {
		t.Error("некорректная дата должна считаться прошедшей")
	}
	if !IsPast("2026-03-28", "nine", now) {
		t.Error("некорректное время должно считаться прошедшим")
	}
}

func TestSlotKeyAndLabel(t *testing.T) {
	t.Parallel()

	if got := SlotKey("2026-03-28", "09:00"); got != "2026-03-28 09:00" {
		t.Errorf("неверный ключ слота: %q", got)
	}
	if got := SlotLabel("2026-03-28", "09:00"); got != "2026-03-28-09:00" {
		t.Errorf("неверная метка слота: %q", got)
	}
}

func TestNormalizeTrimsAndHandlesEmailWithoutAt(t *testing.T) {
	t.Parallel()

	now := time.UnixMilli(1000)

	// Пробелы вокруг имени и email обрезаются.
	r := BookingRequest{
		Date:  "2026-03-28",
		Time:  "09:00",
		Name:  "  Иван ",
		Email: " ivan@example.com ",
	}
	r = r.Normalize(now)
	if r.Name != "Иван" || r.Email != "ivan@example.com" {
		t.Errorf("пробелы не обрезаны: %q %q", r.Name, r.Email)
	}

	// Email без @ — имя равно всему email.
	r = BookingRequest{Date: "2026-03-28", Time: "09:00", Email: "ivan"}
	r = r.Normalize(now)
	if r.Name != "ivan" {
		t.Errorf("ожидалось имя ivan, получено %q", r.Name)
	}
}
