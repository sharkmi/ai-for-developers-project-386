import { useCallback, useState } from 'react'
import { ApiError, createBooking, fetchSlots, type Slot } from '../api'
import Calendar from '../components/Calendar'
import SlotList from '../components/SlotList'
import { formatTime, guestTimeZone } from '../time'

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

type Phase = 'choose' | 'confirm' | 'done'

function formatDate(date: string): string {
  const [year, month, day] = date.split('-').map(Number)
  if (!year || !month || !day) return date
  return `${day} ${MONTHS[month - 1]} ${year} г.`
}

function weekdayName(date: string): string {
  const weekday = new Date(`${date}T00:00:00`).getDay()
  const names = ['воскресенье', 'понедельник', 'вторник', 'среда', 'четверг', 'пятница', 'суббота']
  return names[weekday]
}

export default function Booking() {
  const [selectedDate, setSelectedDate] = useState<string | null>(null)
  // Момент начала выбранного слота — RFC3339 в UTC.
  const [selectedStart, setSelectedStart] = useState<string | null>(null)
  const [slots, setSlots] = useState<Slot[] | null>(null)
  // Часовой пояс Владельца из ответа API.
  const [ownerTimeZone, setOwnerTimeZone] = useState<string | null>(null)
  const [loading, setLoading] = useState(false)
  const [phase, setPhase] = useState<Phase>('choose')
  const [error, setError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  const loadSlots = useCallback(async (date: string) => {
    setLoading(true)
    try {
      const data = await fetchSlots(date)
      setSlots(data.slots)
      setOwnerTimeZone(data.timeZone)
    } catch (e) {
      setSlots(null)
      setError(e instanceof Error ? e.message : 'Не удалось загрузить слоты')
    } finally {
      setLoading(false)
    }
  }, [])

  const handleSelectDate = (date: string) => {
    setSelectedDate(date)
    setSelectedStart(null)
    setPhase('choose')
    setError(null)
    void loadSlots(date)
  }

  const handleSelectStart = (start: string) => {
    setSelectedStart(start)
    setPhase('confirm')
    setError(null)
  }

  const handleConfirm = async () => {
    if (!selectedDate || !selectedStart) return
    setSubmitting(true)
    setError(null)
    try {
      await createBooking({ date: selectedDate, start: selectedStart })
      setPhase('done')
      // Обновляем список: забронированный слот становится занятым.
      await loadSlots(selectedDate)
    } catch (e) {
      if (e instanceof ApiError && e.status === 409) {
        setError('Этот слот уже заняли. Выберите другой.')
        setSelectedStart(null)
        setPhase('choose')
        await loadSlots(selectedDate)
      } else {
        setError(e instanceof Error ? e.message : 'Не удалось создать бронь')
      }
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <section>
      <h1>Запись на звонок</h1>
      <div className="booking-grid">
        <div className="card panel">
          {phase === 'done' && selectedDate && selectedStart ? (
            <div className="phase">
              <h2>Бронь подтверждена. До встречи!</h2>
              <dl className="summary">
                <div>
                  <dt>Выбранная дата</dt>
                  <dd>
                    {formatDate(selectedDate)},<br />
                    {weekdayName(selectedDate)}
                  </dd>
                </div>
                <div>
                  <dt>Выбранное время</dt>
                  <dd>{formatTime(selectedStart)}</dd>
                </div>
                <div>
                  <dt>Длительности в дне</dt>
                  <dd>30 мин</dd>
                </div>
              </dl>
            </div>
          ) : phase === 'confirm' && selectedDate && selectedStart ? (
            <div className="phase">
              <h2>Подтверждение записи</h2>
              <dl className="summary">
                <div>
                  <dt>Выбранная дата</dt>
                  <dd>
                    {formatDate(selectedDate)},<br />
                    {weekdayName(selectedDate)}
                  </dd>
                </div>
                <div>
                  <dt>Выбранное время</dt>
                  <dd>{formatTime(selectedStart)}</dd>
                </div>
                <div>
                  <dt>Статус</dt>
                  <dd>Свободно</dd>
                </div>
                <div>
                  <dt>Длительности в дне</dt>
                  <dd>30 мин</dd>
                </div>
              </dl>
              <div className="actions">
                <button
                  type="button"
                  className="button primary"
                  onClick={handleConfirm}
                  disabled={submitting}
                >
                  {submitting ? 'Подтверждаем…' : 'Подтвердить запись'}
                </button>
                <button
                  type="button"
                  className="button"
                  onClick={() => setPhase('choose')}
                >
                  Изменить
                </button>
              </div>
            </div>
          ) : (
            <div className="phase">
              <h2>Информация</h2>
              <dl className="summary">
                <div>
                  <dt>Выбранная дата</dt>
                  <dd>
                    {selectedDate
                      ? `${formatDate(selectedDate)}, ${weekdayName(selectedDate)}`
                      : 'Дата не выбрана'}
                  </dd>
                </div>
                <div>
                  <dt>Выбранное время</dt>
                  <dd>{selectedStart ? formatTime(selectedStart) : 'Время не выбрано'}</dd>
                </div>
                <div>
                  <dt>Длительности в дне</dt>
                  <dd>30 мин</dd>
                </div>
              </dl>
              <p className="hint">
                Выберите дату в календаре, а затем свободный слот.
              </p>
            </div>
          )}
        </div>

        <div className="card panel">
          <h2>Календарь</h2>
          <Calendar selected={selectedDate} onSelect={handleSelectDate} />
        </div>

        <div className="card panel">
          <h2>Статус слотов</h2>
          {error && <p className="error">{error}</p>}
          <SlotList
            slots={slots}
            loading={loading}
            selected={selectedStart}
            onSelect={handleSelectStart}
          />
          <p className="hint">
            Время показано в вашем часовом поясе: {guestTimeZone()}.
            {ownerTimeZone ? ` Часовой пояс Владельца: ${ownerTimeZone}.` : ''}
          </p>
        </div>
      </div>
    </section>
  )
}