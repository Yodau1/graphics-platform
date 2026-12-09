import { useState } from 'react'
import { Link } from 'react-router'
import { message, request } from './api'
import { useLoad } from './useLoad'
import type { FavoriteResource } from './resourceTypes'
import styles from './AccountPages.module.css'

export function Favorites() {
  const [revision, setRevision] = useState(0)
  const [busy, setBusy] = useState<string | null>(null)
  const [error, setError] = useState('')
  const favorites = useLoad<FavoriteResource[]>('/users/me/favorites', revision)

  async function remove(id: string) {
    setBusy(id)
    setError('')
    try {
      await request<void>(`/users/me/favorites/${encodeURIComponent(id)}`, { method: 'DELETE' })
      setRevision((value) => value + 1)
    } catch (problem) {
      setError(message(problem, 'Не удалось удалить карточку из избранного'))
    } finally {
      setBusy(null)
    }
  }

  return <section className="stack">
    <h2>Избранное</h2>
    {error && <p role="alert">{error}</p>}
    {favorites.state === 'loading' && <p role="status">Загружаем избранное…</p>}
    {favorites.state === 'error' && <p role="alert">{message(favorites.error, 'Не удалось загрузить избранное')}</p>}
    {favorites.state === 'ready' && (favorites.data.length === 0
      ? <p className={styles.panel}>В избранном пока ничего нет. <Link to="/">Открыть каталог</Link></p>
      : <ul className={styles.list}>
          {favorites.data.map((resource) => <li key={resource.id}>
            {resource.available ? (
              <Link to={`/catalog/${resource.id}`}>{resource.title}</Link>
            ) : (
              <span>Ресурс недоступен</span>
            )}
            <button type="button" className={styles.secondary} disabled={busy !== null}
              onClick={() => void remove(resource.id)}>Убрать из избранного</button>
          </li>)}
        </ul>
    )}
  </section>
}

type Download = {
  id: string
  resource_id: string
  resource_title: string
  original_name: string
  issued_at: string
  available: boolean
}

export function Downloads() {
  const history = useLoad<Download[]>('/users/me/downloads')
  return <section className="stack">
    <h2>История скачиваний</h2>
    {history.state === 'loading' && <p role="status">Загружаем историю…</p>}
    {history.state === 'error' && <p role="alert">{message(history.error, 'Не удалось загрузить историю')}</p>}
    {history.state === 'ready' && (history.data.length === 0
      ? <p className={styles.panel}>Скачиваний пока нет. <Link to="/">Открыть каталог</Link></p>
      : <ul className={styles.list}>
          {history.data.map((item) => <li key={item.id}>
            <div className="resource-list-title">
              {item.available ? (
                <Link to={`/catalog/${item.resource_id}`}>{item.resource_title}</Link>) : (<span>Материал недоступен</span>)}
              <span>{item.original_name}</span>
            </div>
            <time dateTime={item.issued_at}>{new Date(item.issued_at).toLocaleString('ru-RU')}</time>
          </li>)}
        </ul>
    )}
  </section>
}
