import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import Upcoming from './Upcoming'

const booking = {
  id: 1,
  userName: 'Иван',
  userEmail: 'ivan@example.com',
  date: '2026-03-28',
  time: '09:00',
  // ISO-строка без Z парсится как локальное время:
  // дата и время в ассерте не зависят от часового пояса тестов.
  createdAt: '2026-03-27T12:00:00',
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
  it('показывает список броней', async () => {
    mockFetch({ bookings: [booking] })
    render(<Upcoming />)

    expect(await screen.findByText('Иван')).toBeDefined()
    expect(screen.getByText('ivan@example.com')).toBeDefined()
    expect(screen.getByText('Слот: 2026-03-28-09:00')).toBeDefined()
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
