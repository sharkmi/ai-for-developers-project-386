package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sharkmi/ai-for-developers-project-386/internal/domain"
	"github.com/sharkmi/ai-for-developers-project-386/internal/storage"
)

const testNow = "2026-03-27 12:00:00"

func newTestServer(t *testing.T) (*Server, *http.ServeMux) {
	t.Helper()
	s, err := storage.Open(":memory:")
	if err != nil {
		t.Fatalf("не удалось открыть тестовую базу: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })

	server := NewServer(s)
	// Время тестов задаётся в локальной зоне, как и слоты.
	now, err := time.ParseInLocation("2006-01-02 15:04:05", testNow, time.Local)
	if err != nil {
		t.Fatalf("неверное тестовое время: %v", err)
	}
	server.now = func() time.Time { return now }

	mux := http.NewServeMux()
	server.RegisterRoutes(mux)
	return server, mux
}

func decode(t *testing.T, resp *httptest.ResponseRecorder, target any) {
	t.Helper()
	if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
		t.Fatalf("не удалось разобрать ответ: %v", err)
	}
}

// assertInternalError проверяет, что ответ — 500 с стандартным сообщением.
func assertInternalError(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("ожидался 500, получен %d: %s", rec.Code, rec.Body.String())
	}
	var payload bookingError
	decode(t, rec, &payload)
	if payload.Error != "внутренняя ошибка сервера" {
		t.Errorf("ожидалось сообщение об внутренней ошибке, получено: %q", payload.Error)
	}
}

func TestHandleSlots(t *testing.T) {
	t.Parallel()
	_, mux := newTestServer(t)

	req := httptest.NewRequest(http.MethodGet, "/api/slots?date=2026-03-28", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("ожидался 200, получен %d: %s", rec.Code, rec.Body.String())
	}

	var payload struct {
		Slots []domain.Slot `json:"slots"`
	}
	decode(t, rec, &payload)
	if len(payload.Slots) != 18 {
		t.Fatalf("ожидалось 18 слотов, получено %d", len(payload.Slots))
	}
	if payload.Slots[0].Status != domain.SlotAvailable {
		t.Errorf("первый слот должен быть свободен: %+v", payload.Slots[0])
	}
}

func TestHandleSlotsBadDate(t *testing.T) {
	t.Parallel()
	_, mux := newTestServer(t)

	req := httptest.NewRequest(http.MethodGet, "/api/slots?date=abc", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("ожидался 400, получен %d", rec.Code)
	}
}

func TestHandleCreateBooking(t *testing.T) {
	t.Parallel()
	_, mux := newTestServer(t)

	body := `{"date":"2026-03-28","time":"09:00"}`
	req := httptest.NewRequest(http.MethodPost, "/api/bookings", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("ожидался 201, получен %d: %s", rec.Code, rec.Body.String())
	}

	var payload struct {
		Booking domain.Booking `json:"booking"`
	}
	decode(t, rec, &payload)
	if payload.Booking.UserName == "" {
		t.Error("ожидалось имя демо-пользователя")
	}
	if payload.Booking.Time != "09:00" {
		t.Errorf("неверное время брони: %s", payload.Booking.Time)
	}
}

func TestHandleCreateBookingConflict(t *testing.T) {
	t.Parallel()
	_, mux := newTestServer(t)

	body := `{"date":"2026-03-28","time":"09:00"}`
	for i, wantStatus := range []int{http.StatusCreated, http.StatusConflict} {
		req := httptest.NewRequest(http.MethodPost, "/api/bookings", bytes.NewBufferString(body))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != wantStatus {
			t.Fatalf("бронь #%d: ожидался %d, получен %d: %s", i+1, wantStatus, rec.Code, rec.Body.String())
		}
	}
}

func TestHandleCreateBookingPastSlot(t *testing.T) {
	t.Parallel()
	_, mux := newTestServer(t)

	// Тестовое «сейчас» — 27.03.2026 12:00, слот 09:00 того же дня уже прошёл.
	body := `{"date":"2026-03-27","time":"09:00"}`
	req := httptest.NewRequest(http.MethodPost, "/api/bookings", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("ожидался 400, получен %d: %s", rec.Code, rec.Body.String())
	}
}

func TestHandleCreateBookingInvalidJSON(t *testing.T) {
	t.Parallel()
	_, mux := newTestServer(t)

	req := httptest.NewRequest(http.MethodPost, "/api/bookings", bytes.NewBufferString("{"))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("ожидался 400, получен %d", rec.Code)
	}
}

func TestHandleUpcoming(t *testing.T) {
	t.Parallel()
	_, mux := newTestServer(t)

	for _, tt := range []string{"09:00", "10:00"} {
		body := `{"date":"2026-03-28","time":"` + tt + `"}`
		req := httptest.NewRequest(http.MethodPost, "/api/bookings", bytes.NewBufferString(body))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("ожидался 201, получен %d", rec.Code)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/api/bookings/upcoming", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("ожидался 200, получен %d", rec.Code)
	}

	var payload struct {
		Bookings []domain.Booking `json:"bookings"`
	}
	decode(t, rec, &payload)
	if len(payload.Bookings) != 2 {
		t.Fatalf("ожидалось 2 брони, получено %d", len(payload.Bookings))
	}
	if payload.Bookings[0].Time != "09:00" {
		t.Errorf("брони отсортированы неверно: %v", payload.Bookings)
	}
}

func TestHandleSlotsMissingDate(t *testing.T) {
	t.Parallel()
	_, mux := newTestServer(t)

	req := httptest.NewRequest(http.MethodGet, "/api/slots", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("ожидался 400, получен %d", rec.Code)
	}
}

func TestHandleCreateBookingValidation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
	}{
		{"битая дата", `{"date":"28.03.2026","time":"09:00"}`},
		{"битое время", `{"date":"2026-03-28","time":"nine"}`},
		{"вне сетки", `{"date":"2026-03-28","time":"08:00"}`},
		{"плохой email", `{"date":"2026-03-28","time":"09:00","email":"not-an-email"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, mux := newTestServer(t)

			req := httptest.NewRequest(http.MethodPost, "/api/bookings", bytes.NewBufferString(tt.body))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("ожидался 400, получен %d: %s", rec.Code, rec.Body.String())
			}
			var payload bookingError
			decode(t, rec, &payload)
			if payload.Error == "" {
				t.Error("ожидалось сообщение об ошибке в ответе")
			}
		})
	}
}

func TestHandleUpcomingEmpty(t *testing.T) {
	t.Parallel()
	_, mux := newTestServer(t)

	req := httptest.NewRequest(http.MethodGet, "/api/bookings/upcoming", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("ожидался 200, получен %d", rec.Code)
	}
	// Пустой список — это массив, а не null.
	if !strings.Contains(rec.Body.String(), `"bookings":[]`) {
		t.Errorf("ожидался пустой массив, получен: %s", rec.Body.String())
	}
}

// Ветки 500 достижимы: закрываем хранилище и дёргаем обработчики.

func TestHandleSlotsStorageError(t *testing.T) {
	t.Parallel()
	server, mux := newTestServer(t)
	if err := server.storage.Close(); err != nil {
		t.Fatalf("ошибка закрытия хранилища: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/slots?date=2026-03-28", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	assertInternalError(t, rec)
}

func TestHandleCreateBookingStorageError(t *testing.T) {
	t.Parallel()
	server, mux := newTestServer(t)
	if err := server.storage.Close(); err != nil {
		t.Fatalf("ошибка закрытия хранилища: %v", err)
	}

	// Тело валидно и слот будущий — запрос дойдёт до хранилища и упадёт.
	body := `{"date":"2026-03-28","time":"09:00"}`
	req := httptest.NewRequest(http.MethodPost, "/api/bookings", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	assertInternalError(t, rec)
}

func TestHandleUpcomingStorageError(t *testing.T) {
	t.Parallel()
	server, mux := newTestServer(t)
	if err := server.storage.Close(); err != nil {
		t.Fatalf("ошибка закрытия хранилища: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/bookings/upcoming", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	assertInternalError(t, rec)
}

func TestHandleCreateMeetingType(t *testing.T) {
	t.Parallel()
	_, mux := newTestServer(t)

	body := `{"id":"intro","title":"Знакомство","description":"Первый звонок","durationMinutes":30}`
	req := httptest.NewRequest(http.MethodPost, "/api/meeting-types", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("ожидался 201, получен %d: %s", rec.Code, rec.Body.String())
	}

	var payload struct {
		MeetingType domain.MeetingType `json:"meetingType"`
	}
	decode(t, rec, &payload)
	if payload.MeetingType.ID != "intro" {
		t.Errorf("неверный id типа: %s", payload.MeetingType.ID)
	}
	if payload.MeetingType.Title != "Знакомство" ||
		payload.MeetingType.Description != "Первый звонок" ||
		payload.MeetingType.DurationMinutes != 30 {
		t.Errorf("неверные поля типа: %+v", payload.MeetingType)
	}
}

func TestHandleCreateMeetingTypeTrimsID(t *testing.T) {
	t.Parallel()
	_, mux := newTestServer(t)

	// Пробелы вокруг id обрезаются: публичная ссылка вида /<id> не должна содержать пробелы.
	body := `{"id":"  intro  ","title":"Знакомство","durationMinutes":30}`
	req := httptest.NewRequest(http.MethodPost, "/api/meeting-types", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("ожидался 201, получен %d: %s", rec.Code, rec.Body.String())
	}
	var payload struct {
		MeetingType domain.MeetingType `json:"meetingType"`
	}
	decode(t, rec, &payload)
	if payload.MeetingType.ID != "intro" {
		t.Errorf("ожидался id без пробелов, получен: %q", payload.MeetingType.ID)
	}
}

func TestHandleCreateMeetingTypeValidation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
	}{
		{"пустой id", `{"id":"","title":"Знакомство","durationMinutes":30}`},
		{"id из пробелов", `{"id":"   ","title":"Знакомство","durationMinutes":30}`},
		{"нулевая длительность", `{"id":"intro","title":"Знакомство","durationMinutes":0}`},
		{"отрицательная длительность", `{"id":"intro","title":"Знакомство","durationMinutes":-30}`},
		{"без длительности", `{"id":"intro","title":"Знакомство"}`},
		{"дробная длительность", `{"id":"intro","title":"Знакомство","durationMinutes":30.5}`},
		{"битый JSON", `{`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, mux := newTestServer(t)

			req := httptest.NewRequest(http.MethodPost, "/api/meeting-types", bytes.NewBufferString(tt.body))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("ожидался 400, получен %d: %s", rec.Code, rec.Body.String())
			}
			var payload bookingError
			decode(t, rec, &payload)
			if payload.Error == "" {
				t.Error("ожидалось сообщение об ошибке в ответе")
			}
		})
	}
}

func TestHandleCreateMeetingTypeDuplicateID(t *testing.T) {
	t.Parallel()
	_, mux := newTestServer(t)

	body := `{"id":"intro","title":"Знакомство","durationMinutes":30}`
	var rec *httptest.ResponseRecorder
	for i, wantStatus := range []int{http.StatusCreated, http.StatusConflict} {
		req := httptest.NewRequest(http.MethodPost, "/api/meeting-types", bytes.NewBufferString(body))
		rec = httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != wantStatus {
			t.Fatalf("создание #%d: ожидался %d, получен %d: %s", i+1, wantStatus, rec.Code, rec.Body.String())
		}
	}

	var payload bookingError
	decode(t, rec, &payload)
	if payload.Error != "тип встречи с таким id уже существует" {
		t.Errorf("неверное сообщение о конфликте: %q", payload.Error)
	}
}

func TestHandleListMeetingTypes(t *testing.T) {
	t.Parallel()
	_, mux := newTestServer(t)

	for _, body := range []string{
		`{"id":"intro","title":"Знакомство","description":"Первый звонок","durationMinutes":30}`,
		`{"id":"deep","title":"Глубокое интервью","description":"Техническое собеседование","durationMinutes":60}`,
	} {
		req := httptest.NewRequest(http.MethodPost, "/api/meeting-types", bytes.NewBufferString(body))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("ожидался 201, получен %d: %s", rec.Code, rec.Body.String())
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/api/meeting-types", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("ожидался 200, получен %d: %s", rec.Code, rec.Body.String())
	}

	var payload struct {
		MeetingTypes []domain.MeetingType `json:"meetingTypes"`
	}
	decode(t, rec, &payload)
	if len(payload.MeetingTypes) != 2 {
		t.Fatalf("ожидалось 2 типа, получено %d", len(payload.MeetingTypes))
	}
	// Публичный список отсортирован по id.
	if payload.MeetingTypes[0].ID != "deep" || payload.MeetingTypes[1].ID != "intro" {
		t.Errorf("типы отсортированы неверно: %v", payload.MeetingTypes)
	}
	intro := payload.MeetingTypes[1]
	if intro.Title != "Знакомство" || intro.Description != "Первый звонок" || intro.DurationMinutes != 30 {
		t.Errorf("неверные поля типа: %+v", intro)
	}
}

func TestHandleListMeetingTypesEmpty(t *testing.T) {
	t.Parallel()
	_, mux := newTestServer(t)

	req := httptest.NewRequest(http.MethodGet, "/api/meeting-types", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("ожидался 200, получен %d", rec.Code)
	}
	// Пустой список — это массив, а не null.
	if !strings.Contains(rec.Body.String(), `"meetingTypes":[]`) {
		t.Errorf("ожидался пустой массив, получен: %s", rec.Body.String())
	}
}

func TestHandleCreateMeetingTypeStorageError(t *testing.T) {
	t.Parallel()
	server, mux := newTestServer(t)
	if err := server.storage.Close(); err != nil {
		t.Fatalf("ошибка закрытия хранилища: %v", err)
	}

	body := `{"id":"intro","title":"Знакомство","durationMinutes":30}`
	req := httptest.NewRequest(http.MethodPost, "/api/meeting-types", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	assertInternalError(t, rec)
}

func TestHandleListMeetingTypesStorageError(t *testing.T) {
	t.Parallel()
	server, mux := newTestServer(t)
	if err := server.storage.Close(); err != nil {
		t.Fatalf("ошибка закрытия хранилища: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/meeting-types", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	assertInternalError(t, rec)
}
