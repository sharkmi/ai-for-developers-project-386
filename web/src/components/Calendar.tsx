import { useState } from 'react'

const TODAY = new Date()

const WEEKDAYS = ['пн', 'вт', 'ср', 'чт', 'пт', 'сб', 'вс']
const MONTHS = [
  'январь',
  'февраль',
  'март',
  'апрель',
  'май',
  'июнь',
  'июль',
  'август',
  'сентябрь',
  'октябрь',
  'ноябрь',
  'декабрь',
]

function toKey(year: number, month: number, day: number): string {
  return `${year}-${String(month + 1).padStart(2, '0')}-${String(day).padStart(2, '0')}`
}

interface Props {
  selected: string | null
  onSelect: (date: string) => void
}

export default function Calendar({ selected, onSelect }: Props) {
  const [view, setView] = useState({
    year: TODAY.getFullYear(),
    month: TODAY.getMonth(),
  })

  // Понедельник — первый день недели.
  const firstWeekday = (new Date(view.year, view.month, 1).getDay() + 6) % 7
  const daysInMonth = new Date(view.year, view.month + 1, 0).getDate()

  const cells: (number | null)[] = [
    ...Array.from({ length: firstWeekday }, () => null),
    ...Array.from({ length: daysInMonth }, (_, i) => i + 1),
  ]

  const prevMonth = () =>
    setView((v) =>
      v.month === 0 ? { year: v.year - 1, month: 11 } : { ...v, month: v.month - 1 },
    )
  const nextMonth = () =>
    setView((v) =>
      v.month === 11 ? { year: v.year + 1, month: 0 } : { ...v, month: v.month + 1 },
    )

  const isPast = (day: number) => {
    const start = new Date(TODAY.getFullYear(), TODAY.getMonth(), TODAY.getDate())
    return new Date(view.year, view.month, day) < start
  }

  return (
    <div className="calendar">
      <div className="calendar-header">
        <button type="button" onClick={prevMonth} aria-label="Предыдущий месяц">
          ‹
        </button>
        <span className="calendar-title">
          {MONTHS[view.month]} {view.year} г.
        </span>
        <button type="button" onClick={nextMonth} aria-label="Следующий месяц">
          ›
        </button>
      </div>
      <div className="calendar-grid">
        {WEEKDAYS.map((w) => (
          <span key={w} className="calendar-weekday">
            {w}
          </span>
        ))}
        {cells.map((day, i) =>
          day === null ? (
            <span key={`empty-${i}`} />
          ) : (
            <button
              key={day}
              type="button"
              disabled={isPast(day)}
              className={[
                'calendar-day',
                selected === toKey(view.year, view.month, day) ? 'selected' : '',
                isPast(day) ? 'past' : '',
              ].join(' ')}
              onClick={() => onSelect(toKey(view.year, view.month, day))}
            >
              {day}
            </button>
          ),
        )}
      </div>
    </div>
  )
}
