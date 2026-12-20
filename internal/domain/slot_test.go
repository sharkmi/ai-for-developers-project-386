package domain

import (
	"testing"
	"time"
)

// testLocation загружает тестовый часовой пояс по IANA-имени.
func testLocation(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Fatalf("не удалось загрузить часовой пояс %q: %v", name, err)
	}
	return loc
}

func TestGenerateSlots(t *testing.T) {
	t.Parallel()
	msk := testLocation(t, OwnerTimeZone)

	slots, err := GenerateSlots("2026-03-28", msk)
	if err != nil {
		t.Fatalf("ошибка генерации слотов: %v", err)
	}

	// С 09:00 до 18:00 с шагом 30 минут — 18 слотов.
	// Москва в 2026 году всё год UTC+3: 09:00 MSK — это 06:00Z.
	if len(slots) != 18 {
		t.Fatalf("ожидалось 18 слотов, получено %d", len(slots))
	}

	first := slots[0]
	if first.Start != "2026-03-28T06:00:00Z" || first.End != "2026-03-28T06:30:00Z" {
		t.Errorf("первый слот: ожидалось 06:00Z–06:30Z (09:00–09:30 MSK), получено %s–%s",
			first.Start, first.End)
	}

	last := slots[len(slots)-1]
	if last.Start != "2026-03-28T14:30:00Z" || last.End != "2026-03-28T15:00:00Z" {
		t.Errorf("последний слот: ожидалось 14:30Z–15:00Z (17:30–18:00 MSK), получено %s–%s",
			last.Start, last.End)
	}

	for _, s := range slots {
		if s.Status != SlotAvailable {
			t.Errorf("слот %s должен быть свободен, статус %q", s.Start, s.Status)
		}
	}
}

func TestGenerateSlotsInvalidDate(t *testing.T) {
	t.Parallel()
	msk := testLocation(t, OwnerTimeZone)

	for _, date := range []string{"", "28-03-2026", "2026-13-01", "abc", "2026-02-30"} {
		if _, err := GenerateSlots(date, msk); err == nil {
			t.Errorf("ожидалась ошибка для даты %q", date)
		}
	}
}

// TestGenerateSlotsDST проверяет вывод исследования #3: в день перехода DST
// локальная сетка рабочих часов не сдвигается — меняется только UTC-отображение.
func TestGenerateSlotsDST(t *testing.T) {
	t.Parallel()
	ny := testLocation(t, "America/New_York")

	tests := []struct {
		name       string
		date       string
		firstStart string // 09:00 местного времени в UTC
		lastStart  string // 17:30 местного времени в UTC
		lastEnd    string // 18:00 местного времени в UTC
	}{
		{
			name:       "день весеннего перехода (23 часа)",
			date:       "2026-03-08",
			firstStart: "2026-03-08T13:00:00Z",
			lastStart:  "2026-03-08T21:30:00Z",
			lastEnd:    "2026-03-08T22:00:00Z",
		},
		{
			name:       "день осеннего перехода (25 часов)",
			date:       "2026-11-01",
			firstStart: "2026-11-01T14:00:00Z",
			lastStart:  "2026-11-01T22:30:00Z",
			lastEnd:    "2026-11-01T23:00:00Z",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			slots, err := GenerateSlots(tt.date, ny)
			if err != nil {
				t.Fatalf("ошибка генерации слотов: %v", err)
			}
			if len(slots) != 18 {
				t.Fatalf("ожидалось 18 слотов, получено %d", len(slots))
			}
			if slots[0].Start != tt.firstStart {
				t.Errorf("первый слот: ожидалось %s, получено %s", tt.firstStart, slots[0].Start)
			}
			last := slots[len(slots)-1]
			if last.Start != tt.lastStart || last.End != tt.lastEnd {
				t.Errorf("последний слот: ожидалось %s–%s, получено %s–%s",
					tt.lastStart, tt.lastEnd, last.Start, last.End)
			}

			// Локальная сетка не сдвинулась: первый слот начинается в 09:00 местного времени.
			first, err := time.Parse(time.RFC3339, slots[0].Start)
			if err != nil {
				t.Fatalf("не удалось разобрать время слота: %v", err)
			}
			if first.In(ny).Hour() != DayStartHour {
				t.Errorf("первый слот начинается не в %d:00 местного времени: %s",
					DayStartHour, first.In(ny))
			}
		})
	}
}

// TestWindowForDay проверяет окно рабочих часов дня в UTC для зон с DST
// и без: границы считаются через time.Date в поясе Владельца (исследование #3).
func TestWindowForDay(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		date      string
		timeZone  string
		wantStart string // 09:00 местного времени в UTC
		wantEnd   string // 18:00 местного времени в UTC
	}{
		{"Москва, обычный день", "2026-03-28", OwnerTimeZone, "2026-03-28T06:00:00Z", "2026-03-28T15:00:00Z"},
		{"Берлин, день весеннего перехода (23 часа)", "2026-03-29", "Europe/Berlin", "2026-03-29T07:00:00Z", "2026-03-29T16:00:00Z"},
		{"Берлин, день осеннего перехода (25 часов)", "2026-10-25", "Europe/Berlin", "2026-10-25T08:00:00Z", "2026-10-25T17:00:00Z"},
		{"Нью-Йорк, день весеннего перехода", "2026-03-08", "America/New_York", "2026-03-08T13:00:00Z", "2026-03-08T22:00:00Z"},
		{"Нью-Йорк, день осеннего перехода", "2026-11-01", "America/New_York", "2026-11-01T14:00:00Z", "2026-11-01T23:00:00Z"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			loc := testLocation(t, tt.timeZone)
			start, end, err := WindowForDay(tt.date, loc)
			if err != nil {
				t.Fatalf("ошибка окна: %v", err)
			}
			if got := start.UTC().Format(time.RFC3339); got != tt.wantStart {
				t.Errorf("начало окна: ожидалось %s, получено %s", tt.wantStart, got)
			}
			if got := end.UTC().Format(time.RFC3339); got != tt.wantEnd {
				t.Errorf("конец окна: ожидалось %s, получено %s", tt.wantEnd, got)
			}
			// Окно покрывает 9 часов рабочих часов.
			if end.Sub(start) != 9*time.Hour {
				t.Errorf("длительность окна: ожидалось 9ч, получено %v", end.Sub(start))
			}
		})
	}
}

func TestWindowForDayInvalidDate(t *testing.T) {
	t.Parallel()
	msk := testLocation(t, OwnerTimeZone)

	if _, _, err := WindowForDay("28.03.2026", msk); err == nil {
		t.Error("ожидалась ошибка для некорректной даты")
	}
}

func TestMarkTaken(t *testing.T) {
	t.Parallel()
	msk := testLocation(t, OwnerTimeZone)

	slots, err := GenerateSlots("2026-03-28", msk)
	if err != nil {
		t.Fatalf("ошибка генерации слотов: %v", err)
	}

	// Заняты 09:00 и 10:30 MSK — 06:00Z и 07:30Z.
	MarkTaken(slots, map[string]bool{
		"2026-03-28T06:00:00Z": true,
		"2026-03-28T07:30:00Z": true,
	})

	taken := map[string]SlotStatus{}
	for _, s := range slots {
		taken[s.Start] = s.Status
	}
	if taken["2026-03-28T06:00:00Z"] != SlotTaken || taken["2026-03-28T07:30:00Z"] != SlotTaken {
		t.Errorf("занятые слоты не помечены: %v", taken)
	}
	if taken["2026-03-28T06:30:00Z"] != SlotAvailable {
		t.Errorf("свободный слот помечен занятым: %v", taken)
	}
}
