package domain

import (
	"errors"
	"testing"
	"time"
)

func TestBookingRequestValidate(t *testing.T) {
	t.Parallel()

	valid := BookingRequest{Date: "2026-03-28", Start: "2026-03-28T06:00:00Z"}
	if err := valid.Validate(); err != nil {
		t.Errorf("валидный запрос отклонён: %v", err)
	}

	withEmail := BookingRequest{
		Date:  "2026-03-28",
		Start: "2026-03-28T06:00:00Z",
		Email: "user@example.com",
	}
	if err := withEmail.Validate(); err != nil {
		t.Errorf("запрос с email отклонён: %v", err)
	}

	tests := []struct {
		name string
		req  BookingRequest
	}{
		{"битая дата", BookingRequest{Date: "28.03.2026", Start: "2026-03-28T06:00:00Z"}},
		{"плохой email", BookingRequest{Date: "2026-03-28", Start: "2026-03-28T06:00:00Z", Email: "not-an-email"}},
	}
	for _, tt := range tests {
		if err := tt.req.Validate(); err == nil {
			t.Errorf("%s: ожидалась ошибка", tt.name)
		}
	}
}

// TestBookingStart проверяет, что момент начала брони входит в сетку слотов
// дня Владельца: рабочие часы 09:00–18:00, шаг 30 минут, слот целиком в окне.
func TestBookingStart(t *testing.T) {
	t.Parallel()
	msk := testLocation(t, OwnerTimeZone)

	// 09:00 MSK — первый слот дня.
	start, err := BookingStart("2026-03-28", "2026-03-28T06:00:00Z", msk)
	if err != nil {
		t.Fatalf("валидный момент отклонён: %v", err)
	}
	if got := start.UTC().Format(time.RFC3339); got != "2026-03-28T06:00:00Z" {
		t.Errorf("ожидался момент 06:00Z, получено %s", got)
	}

	// Тот же момент в другом смещении зоны — то же значение.
	other, err := BookingStart("2026-03-28", "2026-03-28T09:00:00+03:00", msk)
	if err != nil {
		t.Fatalf("момент со смещением отклонён: %v", err)
	}
	if !other.Equal(start) {
		t.Errorf("смещение не учтено: %s и %s — разные моменты", other, start)
	}

	// 17:30 MSK — последний слот дня: заканчивается ровно в 18:00.
	if _, err := BookingStart("2026-03-28", "2026-03-28T14:30:00Z", msk); err != nil {
		t.Errorf("последний слот отклонён: %v", err)
	}

	tests := []struct {
		name  string
		date  string
		start string
		want  error
	}{
		{"до начала рабочего дня", "2026-03-28", "2026-03-28T05:30:00Z", ErrUnknownSlot}, // 08:30 MSK
		{"конец рабочего дня", "2026-03-28", "2026-03-28T15:00:00Z", ErrUnknownSlot},     // 18:00 MSK
		{"не по сетке 30 минут", "2026-03-28", "2026-03-28T06:15:00Z", ErrUnknownSlot},   // 09:15 MSK
		{"момент другого дня Владельца", "2026-03-28", "2026-03-27T06:00:00Z", ErrUnknownSlot},
		{"битый момент", "2026-03-28", "nine", ErrInvalidBooking},
		{"момент без зоны", "2026-03-28", "2026-03-28T06:00:00", ErrInvalidBooking},
	}
	for _, tt := range tests {
		if _, err := BookingStart(tt.date, tt.start, msk); !errors.Is(err, tt.want) {
			t.Errorf("%s: ожидалась ошибка %v, получено %v", tt.name, tt.want, err)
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
	r := BookingRequest{Date: "2026-03-28", Start: "2026-03-28T06:00:00Z"}
	r = r.Normalize(now)
	if r.Name != "Demo User 1000" || r.Email != "demo-1000@example.com" {
		t.Errorf("демо-пользователь не подставлен: %q %q", r.Name, r.Email)
	}

	// Только email — имя берётся из локальной части.
	r = BookingRequest{Date: "2026-03-28", Start: "2026-03-28T06:00:00Z", Email: "ivan@example.com"}
	r = r.Normalize(now)
	if r.Name != "ivan" {
		t.Errorf("ожидалось имя ivan, получено %q", r.Name)
	}

	// Только имя — добавляется demo-email.
	r = BookingRequest{Date: "2026-03-28", Start: "2026-03-28T06:00:00Z", Name: "Иван"}
	r = r.Normalize(now)
	if r.Email != "demo-1000@example.com" {
		t.Errorf("ожидался demo-email, получено %q", r.Email)
	}
}

func TestNormalizeTrimsAndHandlesEmailWithoutAt(t *testing.T) {
	t.Parallel()

	now := time.UnixMilli(1000)

	// Пробелы вокруг имени и email обрезаются.
	r := BookingRequest{
		Date:  "2026-03-28",
		Start: "2026-03-28T06:00:00Z",
		Name:  "  Иван ",
		Email: " ivan@example.com ",
	}
	r = r.Normalize(now)
	if r.Name != "Иван" || r.Email != "ivan@example.com" {
		t.Errorf("пробелы не обрезаны: %q %q", r.Name, r.Email)
	}

	// Email без @ — имя равно всему email.
	r = BookingRequest{Date: "2026-03-28", Start: "2026-03-28T06:00:00Z", Email: "ivan"}
	r = r.Normalize(now)
	if r.Name != "ivan" {
		t.Errorf("ожидалось имя ivan, получено %q", r.Name)
	}
}

// TestValidateDateInWindow проверяет окно записи (решение D1): 14 календарных
// дней, начиная с сегодняшнего в поясе Владельца, границы включительно.
func TestValidateDateInWindow(t *testing.T) {
	t.Parallel()
	msk := testLocation(t, OwnerTimeZone)

	// Опорное «сейчас» тестов: 2026-03-27T12:00:00Z — сегодня в Москве 2026-03-27,
	// окно — [2026-03-27, 2026-04-09].
	now := time.Date(2026, 3, 27, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		date string
		want error
	}{
		{"сегодняшний день", "2026-03-27", nil},
		{"последний день окна (сегодня + 13)", "2026-04-09", nil},
		{"день после окна (сегодня + 14)", "2026-04-10", ErrDateOutsideWindow},
		{"день до окна", "2026-03-26", ErrDateOutsideWindow},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := ValidateDateInWindow(tt.date, now, msk)
			if tt.want == nil {
				if err != nil {
					t.Errorf("дата %q внутри окна, но получена ошибка: %v", tt.date, err)
				}
				return
			}
			if !errors.Is(err, tt.want) {
				t.Errorf("дата %q: ожидалась ошибка %v, получено %v", tt.date, tt.want, err)
			}
		})
	}

	// Некорректная дата отклоняется проверкой формата.
	if err := ValidateDateInWindow("28.03.2026", now, msk); err == nil {
		t.Error("ожидалась ошибка для некорректной даты")
	}
}

// TestValidateDateInWindowOwnerTimeZone проверяет, что «сегодня» окна записи
// считается в поясе Владельца: 2026-03-27T23:00:00Z — это уже 2026-03-28 по Москве.
func TestValidateDateInWindowOwnerTimeZone(t *testing.T) {
	t.Parallel()
	msk := testLocation(t, OwnerTimeZone)

	now := time.Date(2026, 3, 27, 23, 0, 0, 0, time.UTC)
	if err := ValidateDateInWindow("2026-03-28", now, msk); err != nil {
		t.Errorf("сегодняшний день Владельца отклонён: %v", err)
	}
	if err := ValidateDateInWindow("2026-03-27", now, msk); !errors.Is(err, ErrDateOutsideWindow) {
		t.Errorf("вчерашний день Владельца не отклонён: %v", err)
	}
}

// TestIsPast проверяет сравнение моментов в UTC: слот прошёл, если его
// начало строго раньше «сейчас».
func TestIsPast(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 28, 12, 0, 0, 0, time.UTC)

	if !IsPast(time.Date(2026, 3, 28, 9, 0, 0, 0, time.UTC), now) {
		t.Error("прошедший момент не определён как прошедший")
	}
	if IsPast(now, now) {
		t.Error("момент, равный «сейчас», определён как прошедший")
	}
	if IsPast(time.Date(2026, 3, 28, 15, 0, 0, 0, time.UTC), now) {
		t.Error("будущий момент определён как прошедший")
	}
	if !IsPast(time.Date(2026, 3, 27, 17, 30, 0, 0, time.UTC), now) {
		t.Error("вчерашний момент не определён как прошедший")
	}
}
