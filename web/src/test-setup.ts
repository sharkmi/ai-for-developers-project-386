import { afterEach, vi } from 'vitest'
import { cleanup } from '@testing-library/react'

// RTL не регистрирует очистку DOM автоматически, пока выключены глобальные
// хуки vitest, поэтому чистим явно после каждого теста.
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})
