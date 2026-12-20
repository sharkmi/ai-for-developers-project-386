export interface Slot {
  // Моменты начала и конца слота — RFC3339 в UTC; Гость видит их
  // в своём часовом поясе (конвертация на фронтенде, исследование #3).
  start: string
  end: string
  status: 'available' | 'taken'
}

export interface Booking {
  id: number
  userName: string
  userEmail: string
  // Момент начала брони — RFC3339 в UTC (ADR 0001).
  startAt: string
  createdAt: string
}

export interface MeetingType {
  id: string
  title: string
  description: string
  durationMinutes: number
}

export class ApiError extends Error {
  status: number

  constructor(message: string, status: number) {
    super(message)
    this.name = 'ApiError'
    this.status = status
  }
}

async function request<T>(url: string, init?: RequestInit): Promise<T> {
  const resp = await fetch(url, {
    headers: { 'Content-Type': 'application/json' },
    ...init,
  })

  if (!resp.ok) {
    let message = `Ошибка запроса: ${resp.status}`
    try {
      const data = (await resp.json()) as { error?: string }
      if (data.error) message = data.error
    } catch {
      // Тело ответа не JSON — используем сообщение по умолчанию.
    }
    throw new ApiError(message, resp.status)
  }

  return (await resp.json()) as T
}

// fetchSlots запрашивает сетку слотов дня Владельца и часовой пояс Владельца.
export function fetchSlots(date: string): Promise<{ slots: Slot[]; timeZone: string }> {
  return request(`/api/slots?date=${encodeURIComponent(date)}`)
}

// createBooking бронирует слот: день Владельца и момент начала RFC3339.
export function createBooking(body: {
  date: string
  start: string
  name?: string
  email?: string
}): Promise<{ booking: Booking }> {
  return request('/api/bookings', {
    method: 'POST',
    body: JSON.stringify(body),
  })
}

export function fetchUpcoming(): Promise<{ bookings: Booking[] }> {
  return request('/api/bookings/upcoming')
}

export function fetchMeetingTypes(): Promise<{ meetingTypes: MeetingType[] }> {
  return request('/api/meeting-types')
}

export function createMeetingType(body: {
  id: string
  title: string
  description: string
  durationMinutes: number
}): Promise<{ meetingType: MeetingType }> {
  return request('/api/meeting-types', {
    method: 'POST',
    body: JSON.stringify(body),
  })
}
