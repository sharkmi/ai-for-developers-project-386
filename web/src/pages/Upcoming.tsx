import { useEffect, useState } from 'react'
import { fetchUpcoming, type Booking } from '../api'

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

function formatCreatedAt(iso: string): string {
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return iso
  const day = date.getDate()
  const month = MONTHS[date.getMonth()]
  const year = date.getFullYear()
  const time = date.toLocaleTimeString('ru-RU', {
    hour: '2-digit',
    minute: '2-digit',
  })
  return `${day} ${month} ${year}, ${time}`
}

export default function Upcoming() {
  const [bookings, setBookings] = useState<Booking[] | null>(null)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    let cancelled = false
    fetchUpcoming()
      .then((data) => {
        if (!cancelled) setBookings(data.bookings)
      })
      .catch((e: unknown) => {
        if (!cancelled) {
          setError(e instanceof Error ? e.message : 'Не удалось загрузить события')
        }
      })
    return () => {
      cancelled = true
    }
  }, [])

  if (error) return <p className="error">{error}</p>
  if (!bookings) return <p className="hint">Загрузка…</p>

  return (
    <section>
      <h1>Предстоящие события</h1>
      {bookings.length === 0 ? (
        <p className="hint">Пока нет записей на звонок.</p>
      ) : (
        <ul className="bookings">
          {bookings.map((b) => (
            <li key={b.id} className="card booking">
              <p className="booking-name">{b.userName}</p>
              <p className="booking-email">{b.userEmail}</p>
              <p>Слот: {b.date}-{b.time}</p>
              <p className="booking-created">Создано: {formatCreatedAt(b.createdAt)}</p>
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}
