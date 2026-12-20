import { fireEvent, render, screen, within } from '@testing-library/react'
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

describe('App', () => {
  it('открывается с главной страницы', () => {
    render(<App />)
    expect(
      screen.getByRole('heading', { level: 1, name: 'Календарь звонков' }),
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
