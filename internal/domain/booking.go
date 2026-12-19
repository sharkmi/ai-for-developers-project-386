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
	ErrSlotTaken      = errors.New("слот уже занят")
	ErrPastSlot       = errors.New("нельзя забронировать прошедший слот")
	ErrUnknownSlot    = errors.New("время не входит в сетку слотов")
	ErrInvalidBooking = errors.New("неверные данные брони")
)

// Booking — запись на звонок: пользователь, слот и время создания.
type Booking struct {
	ID        int64  `json:"id"`
	UserName  string `json:"userName"`
	UserEmail string `json:"userEmail"`
	Date      string `json:"date"`
	Time      string `json:"time"`
	CreatedAt string `json:"createdAt"`
}

// SlotKey — ключ слота для поиска пересечений.
func SlotKey(date, t string) string {
	return date + " " + t
}

// SlotLabel — человекочитаемый адрес слота, как в списке событий.
func SlotLabel(date, t string) string {
	return date + "-" + t
}

// BookingRequest — данные брони из запроса; имя и email могут быть пустыми.
type BookingRequest struct {
	Date  string `json:"date"`
	Time  string `json:"time"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Validate проверяет формат запроса на бронирование.
func (r BookingRequest) Validate() error {
	if err := ValidateDate(r.Date); err != nil {
		return err
	}
	if err := ValidateTime(r.Time); err != nil {
		return err
	}
	if !IsKnownSlot(r.Time) {
		return fmt.Errorf("%w: %s", ErrUnknownSlot, r.Time)
	}
	if r.Email != "" {
		addr, err := mail.ParseAddress(r.Email)
		if err != nil || addr.Address != r.Email {
			return fmt.Errorf("%w: некорректный email %q", ErrInvalidBooking, r.Email)
		}
	}
	return nil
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

// IsPast проверяет, что слот уже начался.
func IsPast(date, t string, now time.Time) bool {
	start, err := SlotDateTime(date, t)
	if err != nil {
		return true
	}
	return start.Before(now)
}
