package domain

import (
	"fmt"
	"time"
)

const (
	// DayStartHour — начало рабочего дня, с которого стартуют слоты.
	DayStartHour = 9
	// DayEndHour — конец рабочего дня: последний слот заканчивается к этому часу.
	DayEndHour = 18
	// SlotMinutes — длительность одного слота в минутах.
	SlotMinutes = 30

	// DateFormat — формат даты в API и в расписании.
	DateFormat = "2006-01-02"
	// TimeFormat — формат времени в API и в расписании.
	TimeFormat = "15:04"
)

// SlotStatus — состояние слота: свободен или занят бронью.
type SlotStatus string

const (
	SlotAvailable SlotStatus = "available"
	SlotTaken     SlotStatus = "taken"
)

// Slot — фиксированный получасовой слот в конкретный день.
type Slot struct {
	Date   string     `json:"date"`
	Start  string     `json:"start"`
	End    string     `json:"end"`
	Status SlotStatus `json:"status"`
}

// ValidateDate проверяет, что дата задана форматом YYYY-MM-DD и существует.
func ValidateDate(date string) error {
	if _, err := time.Parse(DateFormat, date); err != nil {
		return fmt.Errorf("неверный формат даты %q, ожидается YYYY-MM-DD", date)
	}
	return nil
}

// ValidateTime проверяет, что время задано форматом HH:MM.
func ValidateTime(t string) error {
	if _, err := time.Parse(TimeFormat, t); err != nil {
		return fmt.Errorf("неверный формат времени %q, ожидается HH:MM", t)
	}
	return nil
}

// GenerateSlots строит расписание слотов на день: с 09:00 до 18:00 с шагом 30 минут.
func GenerateSlots(date string) ([]Slot, error) {
	if err := ValidateDate(date); err != nil {
		return nil, err
	}

	day, err := time.Parse(DateFormat, date)
	if err != nil {
		return nil, err
	}

	var slots []Slot
	for h := DayStartHour; h < DayEndHour; h++ {
		for _, m := range []int{0, SlotMinutes} {
			start := day.Add(time.Duration(h)*time.Hour + time.Duration(m)*time.Minute)
			end := start.Add(time.Duration(SlotMinutes) * time.Minute)
			slots = append(slots, Slot{
				Date:   start.Format(DateFormat),
				Start:  start.Format(TimeFormat),
				End:    end.Format(TimeFormat),
				Status: SlotAvailable,
			})
		}
	}
	return slots, nil
}

// IsKnownSlot проверяет, что время попадает в сетку слотов дня.
func IsKnownSlot(t string) bool {
	parsed, err := time.Parse(TimeFormat, t)
	if err != nil {
		return false
	}
	h, m, _ := parsed.Clock()
	if m != 0 && m != SlotMinutes {
		return false
	}
	return h >= DayStartHour && h < DayEndHour
}

// SlotDateTime возвращает момент начала слота в локальной зоне.
func SlotDateTime(date, t string) (time.Time, error) {
	return time.ParseInLocation(DateFormat+" "+TimeFormat, date+" "+t, time.Local)
}

// MarkTaken помечает занятые слоты из переданного набора времени.
func MarkTaken(slots []Slot, taken map[string]bool) {
	for i := range slots {
		if taken[slots[i].Start] {
			slots[i].Status = SlotTaken
		}
	}
}
