import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import Owner from './Owner'

function mockFetch(body: unknown, status = 200) {
  const fetchMock = vi.fn().mockResolvedValue({
    ok: status >= 200 && status < 300,
    status,
    json: async () => body,
  })
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

function fillForm() {
  fireEvent.change(screen.getByLabelText('Id'), { target: { value: 'intro' } })
  fireEvent.change(screen.getByLabelText('Название'), {
    target: { value: 'Знакомство' },
  })
  fireEvent.change(screen.getByLabelText('Описание'), {
    target: { value: 'Первый звонок' },
  })
  fireEvent.change(screen.getByLabelText('Длительность (мин)'), {
    target: { value: '30' },
  })
}

describe('Owner', () => {
  it('создаёт тип встречи и сообщает об успехе', async () => {
    const fetchMock = mockFetch({ meetingType: { id: 'intro' } }, 201)
    render(<Owner />)

    fillForm()
    fireEvent.click(screen.getByRole('button', { name: 'Создать' }))

    expect(await screen.findByText('Тип встречи создан')).toBeDefined()
    expect(fetchMock).toHaveBeenCalledOnce()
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

  it('показывает ошибку валидации сервера', async () => {
    mockFetch({ error: 'длительность должна быть целым положительным числом минут' }, 400)
    render(<Owner />)

    fillForm()
    fireEvent.click(screen.getByRole('button', { name: 'Создать' }))

    expect(
      await screen.findByText('длительность должна быть целым положительным числом минут'),
    ).toBeDefined()
  })

  it('показывает конфликт при занятом id', async () => {
    mockFetch({ error: 'тип встречи с таким id уже существует' }, 409)
    render(<Owner />)

    fillForm()
    fireEvent.click(screen.getByRole('button', { name: 'Создать' }))

    expect(
      await screen.findByText('тип встречи с таким id уже существует'),
    ).toBeDefined()
  })
})
