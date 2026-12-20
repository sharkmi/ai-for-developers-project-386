import { describe, expect, it, vi } from 'vitest'
import {
  ApiError,
  createBooking,
  createMeetingType,
  fetchMeetingTypes,
  fetchSlots,
  fetchUpcoming,
} from './api'

// Заглушка ответа fetch: в jsdom полного Response нет.
function jsonResponse(body: unknown, status = 200) {
  return {
    ok: status >= 200 && status < 300,
    status,
    json: async () => body,
  }
}

describe('api', () => {
  it('fetchSlots запрашивает сетку слотов дня и типа и получает пояс Владельца', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValue(jsonResponse({ slots: [], timeZone: 'Europe/Moscow' }))
    vi.stubGlobal('fetch', fetchMock)

    const data = await fetchSlots('2026-03-28', 'intro')

    expect(data.slots).toEqual([])
    expect(data.timeZone).toBe('Europe/Moscow')
    expect(fetchMock).toHaveBeenCalledOnce()
    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(url).toBe('/api/slots?date=2026-03-28&id=intro')
    expect(init?.headers).toMatchObject({ 'Content-Type': 'application/json' })
  })

  it('createBooking отправляет POST с днём, моментом начала, типом и данными Гостя', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValue(jsonResponse({ booking: { id: 1 } }, 201))
    vi.stubGlobal('fetch', fetchMock)

    await createBooking({
      date: '2026-03-28',
      start: '2026-03-28T06:00:00Z',
      meetingTypeId: 'intro',
      name: 'Иван',
      email: 'ivan@example.com',
      comment: 'Позвоните за 10 минут',
    })

    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(url).toBe('/api/bookings')
    expect(init?.method).toBe('POST')
    expect(JSON.parse(String(init?.body))).toEqual({
      date: '2026-03-28',
      start: '2026-03-28T06:00:00Z',
      meetingTypeId: 'intro',
      name: 'Иван',
      email: 'ivan@example.com',
      comment: 'Позвоните за 10 минут',
    })
  })

  it('fetchUpcoming запрашивает предстоящие брони', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ bookings: [] }))
    vi.stubGlobal('fetch', fetchMock)

    const data = await fetchUpcoming()

    expect(data.bookings).toEqual([])
    const [url] = fetchMock.mock.calls[0] as [string]
    expect(url).toBe('/api/bookings/upcoming')
  })

  it('бросает ApiError с сообщением сервера', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(jsonResponse({ error: 'слот уже занят' }, 409)),
    )

    const error: unknown = await createBooking({
      date: '2026-03-28',
      start: '2026-03-28T06:00:00Z',
      meetingTypeId: 'intro',
      name: 'Иван',
      email: 'ivan@example.com',
    }).catch((e: unknown) => e)

    expect(error).toBeInstanceOf(ApiError)
    expect((error as ApiError).status).toBe(409)
    expect((error as ApiError).message).toBe('слот уже занят')
  })

  it('использует сообщение по умолчанию, если тело ответа не JSON', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue({
        ok: false,
        status: 500,
        json: async () => {
          throw new Error('не JSON')
        },
      }),
    )

    const error: unknown = await fetchUpcoming().catch((e: unknown) => e)

    expect(error).toBeInstanceOf(ApiError)
    expect((error as ApiError).status).toBe(500)
    expect((error as ApiError).message).toBe('Ошибка запроса: 500')
  })

  it('fetchMeetingTypes запрашивает публичный список типов встреч', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ meetingTypes: [] }))
    vi.stubGlobal('fetch', fetchMock)

    const data = await fetchMeetingTypes()

    expect(data.meetingTypes).toEqual([])
    const [url] = fetchMock.mock.calls[0] as [string]
    expect(url).toBe('/api/meeting-types')
  })

  it('createMeetingType отправляет POST с телом JSON', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValue(jsonResponse({ meetingType: { id: 'intro' } }, 201))
    vi.stubGlobal('fetch', fetchMock)

    await createMeetingType({
      id: 'intro',
      title: 'Знакомство',
      description: 'Первый звонок',
      durationMinutes: 30,
    })

    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(url).toBe('/api/meeting-types')
    expect(init?.method).toBe('POST')
    expect(JSON.parse(String(init?.body))).toEqual({
      id: 'intro',
      title: 'Знакомство',
      description: 'Первый звонок',
      durationMinutes: 30,
    })
  })
})
