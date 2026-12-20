import type { Slot } from '../api'
import { formatTime } from '../time'

interface Props {
  slots: Slot[] | null
  loading: boolean
  selected: string | null
  onSelect: (start: string) => void
}

export default function SlotList({ slots, loading, selected, onSelect }: Props) {
  if (loading) return <p className="hint">Загрузка слотов…</p>
  if (!slots) return <p className="hint">Выберите дату в календаре.</p>
  if (slots.length === 0) return <p className="hint">Нет слотов на этот день.</p>

  return (
    <ul className="slots">
      {slots.map((slot) => {
        const available = slot.status === 'available'
        return (
          <li key={slot.start}>
            <button
              type="button"
              disabled={!available}
              className={[
                'slot',
                selected === slot.start ? 'selected' : '',
                available ? '' : 'taken',
              ].join(' ')}
              onClick={() => onSelect(slot.start)}
            >
              <span className="slot-time">
                {formatTime(slot.start)} — {formatTime(slot.end)}
              </span>
              <span className="slot-status">
                {available ? 'Свободно' : 'Занято'}
              </span>
            </button>
          </li>
        )
      })}
    </ul>
  )
}
