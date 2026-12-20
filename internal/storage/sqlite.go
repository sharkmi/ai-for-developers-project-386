package storage

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"github.com/sharkmi/ai-for-developers-project-386/internal/domain"
)

// Storage — хранилище броней на SQLite.
type Storage struct {
	db *sql.DB
}

// Момент начала брони хранится в UTC (ADR 0001); UNIQUE по нормализованному
// моменту делает двойную бронь одного и того же времени невозможной.
// Бронь связывается с Типом встречи и может содержать комментарий Гостя.
const schema = `
CREATE TABLE IF NOT EXISTS bookings (
	id              INTEGER PRIMARY KEY AUTOINCREMENT,
	meeting_type_id TEXT NOT NULL REFERENCES meeting_types(id),
	user_name       TEXT NOT NULL,
	user_email      TEXT NOT NULL,
	comment         TEXT NOT NULL DEFAULT '',
	start_at        TEXT NOT NULL UNIQUE,
	created_at      TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS meeting_types (
	id               TEXT PRIMARY KEY,
	title            TEXT NOT NULL,
	description      TEXT NOT NULL,
	duration_minutes INTEGER NOT NULL
);
`

// Open открывает базу SQLite по пути path и создаёт таблицы броней и типов встреч.
// Путь ":memory:" использует базу в памяти.
func Open(path string) (*Storage, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("не удалось открыть базу: %w", err)
	}
	db.SetMaxOpenConns(1) // SQLite не любит параллельные записи
	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("не удалось создать схему: %w", err)
	}
	return &Storage{db: db}, nil
}

// Close закрывает соединение с базой.
func (s *Storage) Close() error {
	return s.db.Close()
}

// TakenTimes возвращает множество моментов начала занятых слотов (RFC3339 в UTC)
// для дня date в поясе Владельца loc: день Владельца — полуоткрытый интервал
// рабочих часов [09:00, 18:00), выведенный в UTC.
func (s *Storage) TakenTimes(date string, loc *time.Location) (map[string]bool, error) {
	winStart, winEnd, err := domain.WindowForDay(date, loc)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Query(
		`SELECT start_at FROM bookings WHERE start_at >= ? AND start_at < ?`,
		winStart.Format(time.RFC3339), winEnd.Format(time.RFC3339),
	)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить занятые слоты: %w", err)
	}
	defer func() { _ = rows.Close() }()

	taken := map[string]bool{}
	for rows.Next() {
		var startAt string
		if err := rows.Scan(&startAt); err != nil {
			return nil, fmt.Errorf("не удалось прочитать слот: %w", err)
		}
		taken[startAt] = true
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка выборки слотов: %w", err)
	}
	return taken, nil
}

// Create сохраняет бронь: момент начала хранится в UTC (ADR 0001),
// бронь ссылается на тип встречи. Занятый момент отклоняется уникальным
// индексом, поэтому гонка при одновременных запросах невозможна.
func (s *Storage) Create(req domain.BookingRequest, start time.Time, now time.Time) (domain.Booking, error) {
	startAt := start.UTC().Format(time.RFC3339)
	createdAt := now.UTC().Format(time.RFC3339)
	res, err := s.db.Exec(
		`INSERT INTO bookings (meeting_type_id, user_name, user_email, comment, start_at, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		req.MeetingTypeID, req.Name, req.Email, req.Comment, startAt, createdAt,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return domain.Booking{}, domain.ErrSlotTaken
		}
		return domain.Booking{}, fmt.Errorf("не удалось сохранить бронь: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return domain.Booking{}, fmt.Errorf("не удалось определить id брони: %w", err)
	}
	return domain.Booking{
		ID:            id,
		MeetingTypeID: req.MeetingTypeID,
		UserName:      req.Name,
		UserEmail:     req.Email,
		Comment:       req.Comment,
		StartAt:       startAt,
		CreatedAt:     createdAt,
	}, nil
}

// ListUpcoming возвращает все брони с типами встреч для списка Владельца:
// все типы в одном списке, отсортированном по моменту начала. Статус брони
// вычисляется вызывающей стороной при чтении (в хранилище он не хранится —
// ADR 0005).
func (s *Storage) ListUpcoming() ([]domain.OwnerBooking, error) {
	rows, err := s.db.Query(
		`SELECT b.id, b.meeting_type_id, b.user_name, b.user_email, b.comment, b.start_at, b.created_at,
		        mt.id, mt.title, mt.description, mt.duration_minutes
		 FROM bookings b
		 JOIN meeting_types mt ON mt.id = b.meeting_type_id
		 ORDER BY b.start_at`,
	)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить список броней: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var bookings []domain.OwnerBooking
	for rows.Next() {
		var b domain.OwnerBooking
		if err := rows.Scan(
			&b.ID, &b.MeetingTypeID, &b.UserName, &b.UserEmail, &b.Comment, &b.StartAt, &b.CreatedAt,
			&b.MeetingType.ID, &b.MeetingType.Title, &b.MeetingType.Description, &b.MeetingType.DurationMinutes,
		); err != nil {
			return nil, fmt.Errorf("не удалось прочитать бронь: %w", err)
		}
		bookings = append(bookings, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка выборки броней: %w", err)
	}
	return bookings, nil
}

// isUniqueViolation проверяет ошибку SQLite на нарушение UNIQUE-индекса.
func isUniqueViolation(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed")
}

// CreateMeetingType сохраняет тип встречи. Занятый id отклоняется
// первичным ключом, поэтому гонка при одновременных запросах невозможна.
func (s *Storage) CreateMeetingType(req domain.MeetingTypeRequest) (domain.MeetingType, error) {
	_, err := s.db.Exec(
		`INSERT INTO meeting_types (id, title, description, duration_minutes)
		 VALUES (?, ?, ?, ?)`,
		req.ID, req.Title, req.Description, req.DurationMinutes,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return domain.MeetingType{}, domain.ErrMeetingTypeIDTaken
		}
		return domain.MeetingType{}, fmt.Errorf("не удалось сохранить тип встречи: %w", err)
	}
	return domain.MeetingType(req), nil
}

// GetMeetingType возвращает тип встречи по id.
func (s *Storage) GetMeetingType(id string) (domain.MeetingType, error) {
	var mt domain.MeetingType
	err := s.db.QueryRow(
		`SELECT id, title, description, duration_minutes FROM meeting_types WHERE id = ?`, id,
	).Scan(&mt.ID, &mt.Title, &mt.Description, &mt.DurationMinutes)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.MeetingType{}, domain.ErrMeetingTypeNotFound
		}
		return domain.MeetingType{}, fmt.Errorf("не удалось получить тип встречи: %w", err)
	}
	return mt, nil
}

// ListMeetingTypes возвращает все типы встреч, отсортированные по id.
func (s *Storage) ListMeetingTypes() ([]domain.MeetingType, error) {
	rows, err := s.db.Query(
		`SELECT id, title, description, duration_minutes
		 FROM meeting_types
		 ORDER BY id`,
	)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить список типов встреч: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var types []domain.MeetingType
	for rows.Next() {
		var mt domain.MeetingType
		if err := rows.Scan(&mt.ID, &mt.Title, &mt.Description, &mt.DurationMinutes); err != nil {
			return nil, fmt.Errorf("не удалось прочитать тип встречи: %w", err)
		}
		types = append(types, mt)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка выборки типов встреч: %w", err)
	}
	return types, nil
}
