import { useState } from 'react'
import Booking from './pages/Booking'
import Home from './pages/Home'
import Upcoming from './pages/Upcoming'

type Page = 'home' | 'book' | 'upcoming'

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
            className={page === 'upcoming' ? 'active' : ''}
            onClick={() => setPage('upcoming')}
          >
            Предстоящие события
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
        {page === 'upcoming' && <Upcoming />}
      </main>
    </div>
  )
}
