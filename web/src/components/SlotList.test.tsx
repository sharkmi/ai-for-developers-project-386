import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import type { ComponentProps } from 'react'
import type { Slot } from '../api'
import SlotList from './SlotList'

const slots: Slot[] = [
  { date: '2026-03-28', start: '09:00', end: '09:30', status: 'available' },
  { date: '2026-03-28', start: '09:30', end: '10:00', status: 'taken' },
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

  it('показывает свободные и занятые слоты', () => {
    renderList()
    expect(screen.getByText('09:00 — 09:30')).toBeDefined()
    expect(screen.getByText('Свободно')).toBeDefined()
    expect(screen.getByText('Занято')).toBeDefined()

    const taken = screen.getByRole<HTMLButtonElement>('button', { name: /^09:30/ })
    expect(taken.disabled).toBe(true)
    const available = screen.getByRole<HTMLButtonElement>('button', { name: /^09:00/ })
    expect(available.disabled).toBe(false)
  })

  it('вызывает onSelect с временем свободного слота', () => {
    const onSelect = vi.fn()
    renderList({ onSelect })
    fireEvent.click(screen.getByRole('button', { name: /09:00/ }))
    expect(onSelect).toHaveBeenCalledOnce()
    expect(onSelect).toHaveBeenCalledWith('09:00')
  })

  it('подсвечивает выбранный слот', () => {
    renderList({ selected: '09:00' })
    const button = screen.getByRole('button', { name: /09:00/ })
    expect(button.className).toContain('selected')
  })
})
