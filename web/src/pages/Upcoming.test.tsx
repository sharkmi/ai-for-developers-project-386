import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import Upcoming from './Upcoming'

// Моменты — RFC3339 в UTC; в зафиксированном поясе тестов
// (America/New_York) 13:00Z — это 09:00 EDT, 16:00Z — 12:00 EDT.
const booking = {
  id: 1,
  userName: 'Иван',
  userEmail: 'ivan@example.com',
  startAt: '2026-03-28T13:00:00Z',
  createdAt: '2026-03-27T16:00:00Z',
}

function mockFetch(body: unknown, status = 200) {
  const fetchMock = vi.fn().mockResolvedValue({
    ok: status >= 200 && status < 300,
    status,
    json: async () => body,
  })
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

describe('Upcoming', () => {
  it('показывает список броней во времени Гостя', async () => {
    mockFetch({ bookings: [booking] })
    render(<Upcoming />)

    expect(await screen.findByText('Иван')).toBeDefined()
    expect(screen.getByText('ivan@example.com')).toBeDefined()
    expect(screen.getByText('Слот: 28 марта 2026, 09:00')).toBeDefined()
    expect(screen.getByText(/Создано: 27 марта 2026, 12:00/)).toBeDefined()
  })

  it('сообщает, если записей ещё нет', async () => {
    mockFetch({ bookings: [] })
    render(<Upcoming />)
    expect(await screen.findByText('Пока нет записей на звонок.')).toBeDefined()
  })

  it('показывает ошибку, если запрос не удался', async () => {
    mockFetch({ error: 'внутренняя ошибка сервера' }, 500)
    render(<Upcoming />)
    expect(
      await screen.findByText('внутренняя ошибка сервера'),
    ).toBeDefined()
  })
})