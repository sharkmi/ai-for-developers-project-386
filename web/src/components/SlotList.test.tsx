import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import type { ComponentProps } from 'react'
import type { Slot } from '../api'
import SlotList from './SlotList'

// Слоты — моменты RFC3339 в UTC; в зафиксированном поясе тестов
// (America/New_York, EDT = UTC-4) 13:00Z — это 09:00 местного времени.
const slots: Slot[] = [
  { start: '2026-03-28T13:00:00Z', end: '2026-03-28T13:30:00Z', status: 'available' },
  { start: '2026-03-28T13:30:00Z', end: '2026-03-28T14:00:00Z', status: 'taken' },
]

type Props = ComponentProps<typeof SlotList>

function renderList(overrides: Partial<Props> = {}) {
  return render(
    <SlotList slots={slots} loading={false} selected={null} onSelect={() => {}} {...overrides} />,
  )
}

describe('SlotList', () => {
  it('показывает состояние загрузки', () => {
    renderList({ loading: true })
    expect(screen.getByText('Загрузка слотов…')).toBeDefined()
  })

  it('предлагает выбрать дату, если слоты ещё не загружены', () => {
    renderList({ slots: null })
    expect(screen.getByText('Выберите дату в календаре.')).toBeDefined()
  })

  it('сообщает, если на день нет слотов', () => {
    renderList({ slots: [] })
    expect(screen.getByText('Нет слотов на этот день.')).toBeDefined()
  })

  it('показывает свободные и занятые слоты во времени Гостя', () => {
    renderList()
    expect(screen.getByText('09:00 — 09:30')).toBeDefined()
    expect(screen.getByText('Свободно')).toBeDefined()
    expect(screen.getByText('Занято')).toBeDefined()

    const taken = screen.getByRole<HTMLButtonElement>('button', { name: /^09:30/ })
    expect(taken.disabled).toBe(true)
    const available = screen.getByRole<HTMLButtonElement>('button', { name: /^09:00/ })
    expect(available.disabled).toBe(false)
  })

  it('вызывает onSelect с моментом начала свободного слота', () => {
    const onSelect = vi.fn()
    renderList({ onSelect })
    fireEvent.click(screen.getByRole('button', { name: /09:00/ }))
    expect(onSelect).toHaveBeenCalledOnce()
    expect(onSelect).toHaveBeenCalledWith('2026-03-28T13:00:00Z')
  })

  it('подсвечивает выбранный слот', () => {
    renderList({ selected: '2026-03-28T13:00:00Z' })
    const button = screen.getByRole('button', { name: /09:00/ })
    expect(button.className).toContain('selected')
  })
})
