import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import Booking from './Booking'

// Слоты — моменты RFC3339 в UTC; в зафиксированном поясе тестов
// (America/New_York, EDT = UTC-4) 13:00Z — это 09:00 местного времени.
const slots = [
  { start: '2026-03-28T13:00:00Z', end: '2026-03-28T13:30:00Z', status: 'available' },
  { start: '2026-03-28T13:30:00Z', end: '2026-03-28T14:00:00Z', status: 'available' },
]
const ownerTimeZone = 'Europe/Moscow'

// Заглушка API: слоты всегда свободные; бронь либо создаётся,
// либо (в режиме conflict) получает 409.
function mockApi(options: { conflict?: boolean } = {}) {
  const fetchMock = vi.fn(async (url: string, init?: RequestInit) => {
    if (url.startsWith('/api/slots')) {
      return { ok: true, status: 200, json: async () => ({ slots, timeZone: ownerTimeZone }) }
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
  it('показывает начальный экран записи и пояс Гостя', () => {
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
    // Время показывается в часовом поясе Гостя (пояс браузера).
    expect(
      screen.getByText(/Время показано в вашем часовом поясе: America\/New_York/),
    ).toBeDefined()
  })

  it('бронирует слот от выбора дня до экрана успеха', async () => {
    const fetchMock = mockApi()
    render(<Booking />)

    fireEvent.click(enabledDayButton())
    expect(await screen.findByText('09:00 — 09:30')).toBeDefined()
    // Пояс Владельца подписан после загрузки сетки.
    expect(screen.getByText(/Часовой пояс Владельца: Europe\/Moscow/)).toBeDefined()

    fireEvent.click(screen.getByRole('button', { name: /09:00/ }))
    expect(await screen.findByText('Подтверждение записи')).toBeDefined()
    // Выбранное время — в часовом поясе Гостя.
    expect(screen.getByText('09:00')).toBeDefined()

    fireEvent.click(screen.getByRole('button', { name: 'Подтвердить запись' }))
    expect(await screen.findByText('Бронь подтверждена. До встречи!')).toBeDefined()

    // Бронь отправлена с днём Владельца и моментом начала слота в RFC3339.
    const post = fetchMock.mock.calls.find(([, init]) => init?.method === 'POST')
    expect(post).toBeDefined()
    const body = JSON.parse(String(post?.[1]?.body)) as { date: string; start: string }
    expect(body.start).toBe('2026-03-28T13:00:00Z')
    expect(body.date).toMatch(/^\d{4}-\d{2}-\d{2}$/)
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