import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import Booking from './Booking'

const slots = [
  { date: '2026-03-28', start: '09:00', end: '09:30', status: 'available' },
  { date: '2026-03-28', start: '09:30', end: '10:00', status: 'available' },
]

// Заглушка API: слоты всегда свободные; бронь либо создаётся,
// либо (в режиме conflict) получает 409.
function mockApi(options: { conflict?: boolean } = {}) {
  const fetchMock = vi.fn(async (url: string, init?: RequestInit) => {
    if (url.startsWith('/api/slots')) {
      return { ok: true, status: 200, json: async () => ({ slots }) }
    }
    if (url === '/api/bookings' && init?.method === 'POST') {
      if (options.conflict) {
        return {
          ok: false,
          status: 409,
          json: async () => ({ error: 'слот уже занят' }),
        }
      }
      return { ok: true, status: 201, json: async () => ({ booking: {} }) }
    }
    throw new Error(`неожиданный запрос: ${url}`)
  })
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

function enabledDayButton(): HTMLButtonElement {
  const days = screen.getAllByRole<HTMLButtonElement>('button', {
    name: /^\d{1,2}$/,
  })
  const enabled = days.find((button) => !button.disabled)
  if (!enabled) throw new Error('в календаре не осталось доступных дней')
  return enabled
}

describe('Booking', () => {
  it('показывает начальный экран записи', () => {
    mockApi()
    render(<Booking />)
    expect(
      screen.getByRole('heading', { level: 1, name: 'Запись на звонок' }),
    ).toBeDefined()
    expect(screen.getByText('Календарь')).toBeDefined()
    expect(screen.getByText('Статус слотов')).toBeDefined()
    expect(
      screen.getByText('Выберите дату в календаре, а затем свободный слот.'),
    ).toBeDefined()
  })

  it('бронирует слот от выбора дня до экрана успеха', async () => {
    mockApi()
    render(<Booking />)

    fireEvent.click(enabledDayButton())
    expect(await screen.findByText('09:00 — 09:30')).toBeDefined()

    fireEvent.click(screen.getByRole('button', { name: /09:00/ }))
    expect(await screen.findByText('Подтверждение записи')).toBeDefined()

    fireEvent.click(screen.getByRole('button', { name: 'Подтвердить запись' }))
    expect(await screen.findByText('Бронь подтверждена. До встречи!')).toBeDefined()
  })

  it('возвращает к выбору слота при конфликте 409', async () => {
    mockApi({ conflict: true })
    render(<Booking />)

    fireEvent.click(enabledDayButton())
    expect(await screen.findByText('09:00 — 09:30')).toBeDefined()

    fireEvent.click(screen.getByRole('button', { name: /09:00/ }))
    fireEvent.click(await screen.findByRole('button', { name: 'Подтвердить запись' }))

    expect(
      await screen.findByText('Этот слот уже заняли. Выберите другой.'),
    ).toBeDefined()
    expect(screen.queryByText('Подтверждение записи')).toBeNull()
  })
})
