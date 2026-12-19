package domain

import (
	"testing"
)

func TestGenerateSlots(t *testing.T) {
	t.Parallel()

	slots, err := GenerateSlots("2026-03-28")
	if err != nil {
		t.Fatalf("ошибка генерации слотов: %v", err)
	}

	// С 09:00 до 18:00 с шагом 30 минут — 18 слотов.
	if len(slots) != 18 {
		t.Fatalf("ожидалось 18 слотов, получено %d", len(slots))
	}

	first := slots[0]
	if first.Start != "09:00" || first.End != "09:30" {
		t.Errorf("первый слот: ожидалось 09:00–09:30, получено %s–%s", first.Start, first.End)
	}

	last := slots[len(slots)-1]
	if last.Start != "17:30" || last.End != "18:00" {
		t.Errorf("последний слот: ожидалось 17:30–18:00, получено %s–%s", last.Start, last.End)
	}

	for _, s := range slots {
		if s.Status != SlotAvailable {
			t.Errorf("слот %s должен быть свободен, статус %q", s.Start, s.Status)
		}
		if s.Date != "2026-03-28" {
			t.Errorf("у слота %s неверная дата: %s", s.Start, s.Date)
		}
	}
}

func TestGenerateSlotsInvalidDate(t *testing.T) {
	t.Parallel()

	for _, date := range []string{"", "28-03-2026", "2026-13-01", "abc", "2026-02-30"} {
		if _, err := GenerateSlots(date); err == nil {
			t.Errorf("ожидалась ошибка для даты %q", date)
		}
	}
}

func TestIsKnownSlot(t *testing.T) {
	t.Parallel()

	tests := []struct {
		time string
		want bool
	}{
		{"09:00", true},
		{"09:30", true},
		{"17:30", true},
		{"18:00", false}, // конец дня, слот не начинается
		{"08:30", false}, // до начала дня
		{"10:15", false}, // не кратно 30 минутам
		{"10:60", false},
		{"abc", false},
	}
	for _, tt := range tests {
		if got := IsKnownSlot(tt.time); got != tt.want {
			t.Errorf("IsKnownSlot(%q) = %v, ожидалось %v", tt.time, got, tt.want)
		}
	}
}

func TestMarkTaken(t *testing.T) {
	t.Parallel()

	slots, err := GenerateSlots("2026-03-28")
	if err != nil {
		t.Fatalf("ошибка генерации слотов: %v", err)
	}

	MarkTaken(slots, map[string]bool{"09:00": true, "10:30": true})

	taken := map[string]SlotStatus{}
	for _, s := range slots {
		taken[s.Start] = s.Status
	}
	if taken["09:00"] != SlotTaken || taken["10:30"] != SlotTaken {
		t.Errorf("занятые слоты не помечены: %v", taken)
	}
	if taken["09:30"] != SlotAvailable {
		t.Errorf("свободный слот помечен занятым: %v", taken)
	}
}
