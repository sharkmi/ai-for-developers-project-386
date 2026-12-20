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
	// SlotStepMinutes — шаг стартов слотов в минутах (решение D3): общий для
	// всех типов встреч; длительность слота задаёт Тип встречи.
	SlotStepMinutes = 30

	// DateFormat — формат даты в API и в расписании.
	DateFormat = "2006-01-02"

	// OwnerTimeZone — IANA-пояс Владельца (ADR 0004: Владелец один,
	// предустановленный; решение D2: рабочие часы задаются в его поясе).
	OwnerTimeZone = "Europe/Moscow"
)

// SlotStatus — состояние слота: свободен или занят бронью.
type SlotStatus string

const (
	SlotAvailable SlotStatus = "available"
	SlotTaken     SlotStatus = "taken"
)

// Slot — бронируемый интервал дня: момент начала и конец — RFC3339 в UTC
// (ADR 0001). Гость видит время в своём часовом поясе: конвертация выполняется
// на фронтенде, параметра «пояс Гостя» на сервере нет (исследование #3).
type Slot struct {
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

// OwnerLocation загружает часовой пояс Владельца.
func OwnerLocation() (*time.Location, error) {
	loc, err := time.LoadLocation(OwnerTimeZone)
	if err != nil {
		return nil, fmt.Errorf("не удалось загрузить часовой пояс Владельца %q: %w", OwnerTimeZone, err)
	}
	return loc, nil
}

// WindowForDay возвращает рабочие часы дня в поясе Владельца loc как
// полуоткрытый интервал [начало, конец) в UTC: настенные часы 09:00–18:00.
// Границы считаются через time.Date в поясе Владельца, поэтому в дни
// переходов DST настенная сетка не сдвигается — меняется только UTC-отображение
// (исследование #3).
func WindowForDay(date string, loc *time.Location) (time.Time, time.Time, error) {
	if err := ValidateDate(date); err != nil {
		return time.Time{}, time.Time{}, err
	}
	day, err := time.Parse(DateFormat, date)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	y, m, d := day.Date()
	start := time.Date(y, m, d, DayStartHour, 0, 0, 0, loc)
	end := time.Date(y, m, d, DayEndHour, 0, 0, 0, loc)
	return start.UTC(), end.UTC(), nil
}

// GenerateSlots строит расписание слотов дня в поясе Владельца loc:
// старты с 09:00 с шагом SlotStepMinutes (решение D3), слот длится
// durationMinutes (длительность Типа встречи) и целиком помещается
// в рабочие часы 09:00–18:00. Моменты выдаются инстантами RFC3339
// в UTC (ADR 0001).
func GenerateSlots(date string, durationMinutes int, loc *time.Location) ([]Slot, error) {
	if durationMinutes <= 0 {
		return nil, ErrInvalidDuration
	}
	winStart, winEnd, err := WindowForDay(date, loc)
	if err != nil {
		return nil, err
	}

	slotDuration := time.Duration(durationMinutes) * time.Minute
	step := time.Duration(SlotStepMinutes) * time.Minute
	var slots []Slot
	for start := winStart; start.Add(slotDuration).Compare(winEnd) <= 0; start = start.Add(step) {
		end := start.Add(slotDuration)
		slots = append(slots, Slot{
			Start:  start.UTC().Format(time.RFC3339),
			End:    end.UTC().Format(time.RFC3339),
			Status: SlotAvailable,
		})
	}
	return slots, nil
}

// MarkTaken помечает занятые слоты из переданного набора моментов начала.
func MarkTaken(slots []Slot, taken map[string]bool) {
	for i := range slots {
		if taken[slots[i].Start] {
			slots[i].Status = SlotTaken
		}
	}
}
