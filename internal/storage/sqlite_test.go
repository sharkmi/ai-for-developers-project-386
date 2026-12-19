package storage

import (
	"errors"
	"testing"
	"time"

	"github.com/sharkmi/ai-for-developers-project-386/internal/domain"
)

func openTestStorage(t *testing.T) *Storage {
	t.Helper()
	s, err := Open(":memory:")
	if err != nil {
		t.Fatalf("не удалось открыть тестовую базу: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestCreateAndList(t *testing.T) {
	t.Parallel()
	s := openTestStorage(t)

	now := time.Date(2026, 3, 27, 14, 40, 0, 0, time.UTC)
	booking, err := s.Create(domain.BookingRequest{
		Date:  "2026-03-28",
		Time:  "09:00",
		Name:  "Demo User 1",
		Email: "demo-1@example.com",
	}, now)
	if err != nil {
		t.Fatalf("ошибка создания брони: %v", err)
	}
	if booking.ID == 0 {
		t.Error("ожидался ненулевой id брони")
	}
	if booking.CreatedAt != now.UTC().Format(time.RFC3339) {
		t.Errorf("неверное время создания: %s", booking.CreatedAt)
	}

	_, err = s.Create(domain.BookingRequest{
		Date:  "2026-03-28",
		Time:  "10:00",
		Name:  "Demo User 2",
		Email: "demo-2@example.com",
	}, now)
	if err != nil {
		t.Fatalf("ошибка создания второй брони: %v", err)
	}

	bookings, err := s.ListUpcoming()
	if err != nil {
		t.Fatalf("ошибка списка броней: %v", err)
	}
	if len(bookings) != 2 {
		t.Fatalf("ожидалось 2 брони, получено %d", len(bookings))
	}
	if bookings[0].Time != "09:00" || bookings[1].Time != "10:00" {
		t.Errorf("брони отсортированы неверно: %v", bookings)
	}
}

func TestCreateDuplicateSlot(t *testing.T) {
	t.Parallel()
	s := openTestStorage(t)

	now := time.Date(2026, 3, 27, 14, 40, 0, 0, time.UTC)
	req := domain.BookingRequest{Date: "2026-03-28", Time: "09:00"}
	if _, err := s.Create(req, now); err != nil {
		t.Fatalf("ошибка первой брони: %v", err)
	}

	_, err := s.Create(req, now.Add(time.Minute))
	if !errors.Is(err, domain.ErrSlotTaken) {
		t.Errorf("ожидался ErrSlotTaken, получено: %v", err)
	}
}

func TestTakenTimes(t *testing.T) {
	t.Parallel()
	s := openTestStorage(t)

	now := time.Date(2026, 3, 27, 14, 40, 0, 0, time.UTC)
	for _, tt := range []string{"09:00", "11:30"} {
		if _, err := s.Create(domain.BookingRequest{Date: "2026-03-28", Time: tt}, now); err != nil {
			t.Fatalf("ошибка создания брони на %s: %v", tt, err)
		}
	}
	// Другой день не должен влиять на выборку.
	if _, err := s.Create(domain.BookingRequest{Date: "2026-03-29", Time: "09:00"}, now); err != nil {
		t.Fatalf("ошибка создания брони на другой день: %v", err)
	}

	taken, err := s.TakenTimes("2026-03-28")
	if err != nil {
		t.Fatalf("ошибка выборки занятых слотов: %v", err)
	}
	if len(taken) != 2 || !taken["09:00"] || !taken["11:30"] {
		t.Errorf("неверный набор занятых слотов: %v", taken)
	}

	other, err := s.TakenTimes("2026-03-29")
	if err != nil {
		t.Fatalf("ошибка выборки занятых слотов: %v", err)
	}
	if len(other) != 1 || !other["09:00"] {
		t.Errorf("неверный набор занятых слотов другого дня: %v", other)
	}
}
