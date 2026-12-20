// Форматирование моментов времени в часовом поясе Гостя.
// Пояс Гостя — пояс браузера (Intl по умолчанию); параметра «пояс Гостя»
// на сервере нет, конвертация выполняется на фронте (исследование #3).

const MONTHS = [
  'января',
  'февраля',
  'марта',
  'апреля',
  'мая',
  'июня',
  'июля',
  'августа',
  'сентября',
  'октября',
  'ноября',
  'декабря',
]

// formatTime — время момента в часовом поясе Гостя: «09:30».
export function formatTime(iso: string): string {
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return iso
  return date.toLocaleTimeString('ru-RU', { hour: '2-digit', minute: '2-digit' })
}

// formatDateTime — дата и время момента в часовом поясе Гостя:
// «28 марта 2026, 09:30».
export function formatDateTime(iso: string): string {
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return iso
  const day = date.getDate()
  const month = MONTHS[date.getMonth()]
  const year = date.getFullYear()
  const time = date.toLocaleTimeString('ru-RU', { hour: '2-digit', minute: '2-digit' })
  return `${day} ${month} ${year}, ${time}`
}

// guestTimeZone — IANA-имя часового пояса Гостя (пояса браузера).
export function guestTimeZone(): string {
  return Intl.DateTimeFormat().resolvedOptions().timeZone
}
