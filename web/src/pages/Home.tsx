interface Props {
  onBook: () => void
}

export default function Home({ onBook }: Props) {
  return (
    <section className="card home">
      <h1>Календарь звонков</h1>
      <h2>Что доступно прямо сейчас:</h2>
      <ul>
        <li>Фиксированные 30-минутные слоты с 09:00 до 18:00.</li>
        <li>Проверка конфликта при бронировании.</li>
        <li>Просмотр предстоящих событий в отдельном разделе.</li>
      </ul>
      <button type="button" className="button primary" onClick={onBook}>
        Записаться →
      </button>
    </section>
  )
}
