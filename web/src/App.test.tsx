import { act, fireEvent, render, screen, within } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import App from './App'

function mockEmptyUpcoming() {
  vi.stubGlobal(
    'fetch',
    vi.fn(async () => ({
      ok: true,
      status: 200,
      json: async () => ({ bookings: [] }),
    })),
  )
}

// Типы встреч для тестов публичной ссылки: id — сегмент пути /<slug>.
const meetingTypes = [
  { id: 'intro', title: 'Знакомство', description: 'Первый звонок', durationMinutes: 30 },
]

// Ответ заглушки fetch: форма как у Response в браузере.
type MockResponse = { ok: boolean; status: number; json: () => Promise<unknown> }

// Заглушка API: список типов встреч (публичная ссылка разбирается по нему).
function mockMeetingTypesApi() {
  vi.stubGlobal(
    'fetch',
    vi.fn(async (url: string) => {
      if (url === '/api/meeting-types') {
        return { ok: true, status: 200, json: async () => ({ meetingTypes }) }
      }
      throw new Error(`неожиданный запрос: ${url}`)
    }),
  )
}

// Путь читается из window.location.pathname при монтировании приложения.
function stubPathname(pathname: string) {
  vi.stubGlobal('location', { ...window.location, pathname })
}

describe('App', () => {
  it('открывается с главной страницы', () => {
    render(<App />)
    expect(
      screen.getByRole('heading', { level: 1, name: 'Календарь звонков' }),
    ).toBeDefined()
  })

  it('открывает запись с типом встречи по публичной ссылке', async () => {
    stubPathname('/intro')
    mockMeetingTypesApi()
    render(<App />)

    // Фаза выбора типа пропущена: запись открыта сразу на выборе слота.
    expect(
      await screen.findByRole('heading', { level: 1, name: 'Запись на звонок' }),
    ).toBeDefined()
    expect(
      screen.queryByRole('heading', { level: 2, name: 'Выберите тип встречи' }),
    ).toBeNull()
    // Выбранный тип виден в информации о записи.
    expect(screen.getByText('Знакомство')).toBeDefined()
    expect(screen.getByRole('button', { name: 'Изменить тип' })).toBeDefined()
  })

  it('неизвестный slug ведёт на главную страницу', async () => {
    stubPathname('/unknown')
    mockMeetingTypesApi()
    render(<App />)
    expect(
      screen.getByRole('heading', { level: 1, name: 'Календарь звонков' }),
    ).toBeDefined()
    // Даём разбору ссылки завершиться: после ответа API остаёмся на главной.
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 0))
    })
    expect(
      screen.queryByRole('heading', { level: 1, name: 'Запись на звонок' }),
    ).toBeNull()
  })

  it('переход по навигации после открытия по ссылке открывает обычный выбор типа', async () => {
    stubPathname('/intro')
    mockMeetingTypesApi()
    render(<App />)
    expect(
      await screen.findByRole('heading', { level: 1, name: 'Запись на звонок' }),
    ).toBeDefined()

    // На главную и обратно — уже без предвыбора по ссылке.
    fireEvent.click(screen.getByRole('button', { name: /Calendar/ }))
    fireEvent.click(screen.getByRole('button', { name: 'Записаться' }))
    expect(
      await screen.findByRole('heading', { level: 2, name: 'Выберите тип встречи' }),
    ).toBeDefined()
  })

  it('переход по навигации во время запроса типов встреч отменяет разбор публичной ссылки', async () => {
    stubPathname('/intro')
    // Ответ на запрос типов встреч приходит по команде теста: гость успевает
    // перейти по навигации раньше, чем приложение разберёт ссылку.
    let resolveTypes: (response: MockResponse) => void = () => {}
    const typesResponse = new Promise<MockResponse>((resolve) => {
      resolveTypes = resolve
    })
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) => {
        if (url === '/api/meeting-types') return typesResponse
        if (url === '/api/bookings/upcoming') {
          return { ok: true, status: 200, json: async () => ({ bookings: [] }) }
        }
        throw new Error(`неожиданный запрос: ${url}`)
      }),
    )
    render(<App />)

    // Гость переходит по навигации, пока запрос типов встреч не разрешился
    // (на главной одноимённые кнопки навигации и hero — берём кнопку навигации).
    fireEvent.click(
      within(screen.getByRole('navigation')).getByRole('button', {
        name: 'Предстоящие события',
      }),
    )
    expect(
      await screen.findByRole('heading', { level: 1, name: 'Предстоящие события' }),
    ).toBeDefined()

    // Поздний ответ API: разбор публичной ссылки уже не действует —
    // приложение остаётся на странице, куда перешёл гость.
    await act(async () => {
      resolveTypes({ ok: true, status: 200, json: async () => ({ meetingTypes }) })
    })
    expect(
      screen.queryByRole('heading', { level: 1, name: 'Запись на звонок' }),
    ).toBeNull()
    expect(
      screen.getByRole('heading', { level: 1, name: 'Предстоящие события' }),
    ).toBeDefined()
  })

  it('переключается между разделами и возвращается на главную', async () => {
    mockEmptyUpcoming()
    render(<App />)

    fireEvent.click(screen.getByRole('button', { name: 'Записаться' }))
    expect(
      await screen.findByRole('heading', { level: 1, name: 'Запись на звонок' }),
    ).toBeDefined()

    fireEvent.click(screen.getByRole('button', { name: 'Предстоящие события' }))
    expect(await screen.findByText('Пока нет записей на звонок.')).toBeDefined()

    fireEvent.click(screen.getByRole('button', { name: /Calendar/ }))
    expect(
      screen.getByRole('heading', { level: 1, name: 'Календарь звонков' }),
    ).toBeDefined()
  })

  it('кнопки-призывы главной страницы переключают разделы', async () => {
    mockEmptyUpcoming()
    render(<App />)

    fireEvent.click(screen.getByRole('button', { name: 'Записаться на звонок' }))
    expect(
      await screen.findByRole('heading', { level: 1, name: 'Запись на звонок' }),
    ).toBeDefined()

    fireEvent.click(screen.getByRole('button', { name: /Calendar/ }))
    // На главной одноимённые кнопки навигации и hero — ищем CTA внутри main.
    fireEvent.click(
      within(screen.getByRole('main')).getByRole('button', {
        name: 'Предстоящие события',
      }),
    )
    expect(await screen.findByText('Пока нет записей на звонок.')).toBeDefined()
  })

  it('открывает публичный список типов встреч', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) => ({
        ok: true,
        status: 200,
        json: async () =>
          url === '/api/meeting-types'
            ? {
                meetingTypes: [
                  {
                    id: 'intro',
                    title: 'Знакомство',
                    description: 'Первый звонок',
                    durationMinutes: 30,
                  },
                ],
              }
            : { bookings: [] },
      })),
    )
    render(<App />)

    fireEvent.click(screen.getByRole('button', { name: 'Типы встреч' }))
    expect(
      await screen.findByRole('heading', { level: 2, name: 'Знакомство' }),
    ).toBeDefined()
  })

  it('открывает раздел Владельца с формой создания типа', async () => {
    mockEmptyUpcoming()
    render(<App />)

    fireEvent.click(screen.getByRole('button', { name: 'Владелец' }))
    expect(
      await screen.findByRole('heading', { level: 1, name: 'Владелец' }),
    ).toBeDefined()
    expect(screen.getByRole('button', { name: 'Создать' })).toBeDefined()
  })
})
