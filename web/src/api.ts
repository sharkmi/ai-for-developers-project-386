export interface Slot {
  // Моменты начала и конца слота — RFC3339 в UTC; Гость видит их
  // в своём часовом поясе (конвертация на фронтенде, исследование #3).
  start: string
  end: string
  status: 'available' | 'taken'
}

export interface Booking {
  id: number
  // Ссылка на Тип встречи, на который оформлена бронь.
  meetingTypeId: string
  userName: string
  userEmail: string
  // Комментарий Гостя (необязательный).
  comment: string
  // Момент начала брони — RFC3339 в UTC (ADR 0001).
  startAt: string
  createdAt: string
}

// Статус брони (канонический термин глоссария): вычисляется при чтении,
// на сервере не хранится (ADR 0005: отмены нет, истории нет).
export type BookingStatus = 'upcoming' | 'completed'

// UpcomingBooking — бронь из списка Владельца: дополнена Типом встречи
// и статусом, вычисляемыми при чтении.
export interface UpcomingBooking extends Booking {
  meetingType: MeetingType
  status: BookingStatus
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

// fetchSlots запрашивает сетку слотов дня Владельца для типа встречи
// (длительность слота задаёт тип) и часовой пояс Владельца.
export function fetchSlots(
  date: string,
  meetingTypeId: string,
): Promise<{ slots: Slot[]; timeZone: string }> {
  return request(
    `/api/slots?date=${encodeURIComponent(date)}&id=${encodeURIComponent(meetingTypeId)}`,
  )
}

// createBooking бронирует слот: день Владельца, момент начала RFC3339,
// тип встречи, обязательные имя и email Гостя, необязательный комментарий.
export function createBooking(body: {
  date: string
  start: string
  meetingTypeId: string
  name: string
  email: string
  comment?: string
}): Promise<{ booking: Booking }> {
  return request('/api/bookings', {
    method: 'POST',
    body: JSON.stringify(body),
  })
}

// fetchUpcoming запрашивает список предстоящих броней Владельца: все типы
// в одном списке, отсортированном по моменту начала; статус каждой брони
// вычисляется сервером при чтении.
export function fetchUpcoming(): Promise<{ bookings: UpcomingBooking[] }> {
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
