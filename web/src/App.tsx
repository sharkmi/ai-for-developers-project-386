import { useState } from 'react'
import Booking from './pages/Booking'
import Home from './pages/Home'
import MeetingTypes from './pages/MeetingTypes'
import Owner from './pages/Owner'
import Upcoming from './pages/Upcoming'

type Page = 'home' | 'book' | 'types' | 'upcoming' | 'owner'

export default function App() {
  const [page, setPage] = useState<Page>('home')

  return (
    <div className="app">
      <header className="header">
        <button
          type="button"
          className="logo"
          onClick={() => setPage('home')}
        >
          📅 Calendar
        </button>
        <nav className="nav">
          <button
            type="button"
            className={page === 'book' ? 'active' : ''}
            onClick={() => setPage('book')}
          >
            Записаться
          </button>
          <button
            type="button"
            className={page === 'types' ? 'active' : ''}
            onClick={() => setPage('types')}
          >
            Типы встреч
          </button>
          <button
            type="button"
            className={page === 'upcoming' ? 'active' : ''}
            onClick={() => setPage('upcoming')}
          >
            Предстоящие события
          </button>
          <button
            type="button"
            className={page === 'owner' ? 'active' : ''}
            onClick={() => setPage('owner')}
          >
            Владелец
          </button>
        </nav>
      </header>

      <main className="main">
        {page === 'home' && (
          <Home
            onBook={() => setPage('book')}
            onUpcoming={() => setPage('upcoming')}
          />
        )}
        {page === 'book' && <Booking />}
        {page === 'types' && <MeetingTypes />}
        {page === 'upcoming' && <Upcoming />}
        {page === 'owner' && <Owner />}
      </main>
    </div>
  )
}
