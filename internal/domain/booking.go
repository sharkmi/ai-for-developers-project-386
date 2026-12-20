package domain

import (
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
)

// Ошибки домена бронирования.
var (
	ErrSlotTaken         = errors.New("слот уже занят")
	ErrPastSlot          = errors.New("нельзя забронировать прошедший слот")
	ErrUnknownSlot       = errors.New("время не входит в сетку слотов")
	ErrInvalidBooking    = errors.New("неверные данные брони")
	ErrDateOutsideWindow = errors.New("дата вне окна записи")
)

// BookingWindowDays — окно записи: 14 календарных дней, начиная с сегодняшнего
// (решение D1). Границы включительно: [сегодня, сегодня + BookingWindowDays - 1].
const BookingWindowDays = 14

// Booking — запись Гостя на звонок: момент начала (RFC3339 в UTC),
// данные Гостя и момент создания.
type Booking struct {
	ID        int64  `json:"id"`
	UserName  string `json:"userName"`
	UserEmail string `json:"userEmail"`
	StartAt   string `json:"startAt"`
	CreatedAt string `json:"createdAt"`
}

// BookingRequest — данные брони из запроса: день Владельца и момент начала
// слота в RFC3339; имя и email могут быть пустыми.
type BookingRequest struct {
	Date  string `json:"date"`
	Start string `json:"start"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Validate проверяет формат запроса на бронирование: дату и email.
func (r BookingRequest) Validate() error {
	if err := ValidateDate(r.Date); err != nil {
		return err
	}
	if r.Email != "" {
		addr, err := mail.ParseAddress(r.Email)
		if err != nil || addr.Address != r.Email {
			return fmt.Errorf("%w: некорректный email %q", ErrInvalidBooking, r.Email)
		}
	}
	return nil
}

// ValidateDateInWindow проверяет, что день Владельца входит в окно записи:
// [сегодня, сегодня + BookingWindowDays - 1] в поясе Владельца loc.
// «Сегодня» вычисляется из момента now в поясе Владельца; календарная
// арифметика — только через AddDate, не через Add(24h) (исследование #3).
// Интервал полуоткрытый: [начало сегодняшнего дня, начало дня за окном).
func ValidateDateInWindow(date string, now time.Time, loc *time.Location) error {
	if err := ValidateDate(date); err != nil {
		return err
	}
	day, err := time.Parse(DateFormat, date)
	if err != nil {
		return err
	}
	y, m, d := day.Date()
	target := time.Date(y, m, d, 0, 0, 0, 0, loc)

	today := now.In(loc)
	ty, tm, td := today.Date()
	windowStart := time.Date(ty, tm, td, 0, 0, 0, 0, loc)
	windowEnd := windowStart.AddDate(0, 0, BookingWindowDays)
	if target.Before(windowStart) || !target.Before(windowEnd) {
		lastDay := windowStart.AddDate(0, 0, BookingWindowDays-1)
		return fmt.Errorf("%w: доступны дни с %s по %s", ErrDateOutsideWindow,
			windowStart.Format(DateFormat), lastDay.Format(DateFormat))
	}
	return nil
}

// BookingStart разбирает момент начала брони (RFC3339) и проверяет, что он
// входит в сетку слотов дня Владельца: рабочие часы 09:00–18:00 в поясе
// Владельца, шаг 30 минут, слот целиком помещается в рабочие часы.
// Момент возвращается в UTC; один и тот же момент в разных зонах даёт
// одно значение (исследование #3).
func BookingStart(date, start string, loc *time.Location) (time.Time, error) {
	moment, err := time.Parse(time.RFC3339, start)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: момент начала %q должен быть в формате RFC3339", ErrInvalidBooking, start)
	}
	winStart, winEnd, err := WindowForDay(date, loc)
	if err != nil {
		return time.Time{}, err
	}
	slotDuration := time.Duration(SlotMinutes) * time.Minute
	// Момент — внутри полуоткрытого интервала рабочих часов, кратен шагу
	// от начала окна, и слот целиком помещается в рабочие часы.
	if moment.Before(winStart) || !moment.Before(winEnd) ||
		moment.Sub(winStart)%slotDuration != 0 ||
		moment.Add(slotDuration).After(winEnd) {
		return time.Time{}, fmt.Errorf("%w: %s", ErrUnknownSlot, start)
	}
	return moment.UTC(), nil
}

// GenerateDemoUser создаёт демо-пользователя на основе текущего времени.
// Используется, когда бронь оформляется без имени и email.
func GenerateDemoUser(now time.Time) (name, email string) {
	id := now.UnixMilli()
	return fmt.Sprintf("Demo User %d", id), fmt.Sprintf("demo-%d@example.com", id)
}

// Normalize подставляет демо-пользователя и нормализует пробелы.
// Если имя и email не заданы, создаётся демо-пользователь; недостающее
// поле дополняется из другого (имя из email или demo-email).
func (r BookingRequest) Normalize(now time.Time) BookingRequest {
	r.Name = strings.TrimSpace(r.Name)
	r.Email = strings.TrimSpace(r.Email)
	if r.Name == "" && r.Email == "" {
		r.Name, r.Email = GenerateDemoUser(now)
		return r
	}
	if r.Name == "" {
		if at := strings.Index(r.Email, "@"); at > 0 {
			r.Name = r.Email[:at]
		} else {
			r.Name = r.Email
		}
	}
	if r.Email == "" {
		_, email := GenerateDemoUser(now)
		r.Email = email
	}
	return r
}

// IsPast проверяет, что момент начала брони уже прошёл: сравнение инстантов,
// момент, равный «сейчас», не прошедший.
func IsPast(start, now time.Time) bool {
	return start.Before(now)
}
