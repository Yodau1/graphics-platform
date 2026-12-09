import BackNavigation from './BackNavigation'
import { useState, type SubmitEvent } from 'react'
import { Link, NavLink } from 'react-router'
import { json, message, request } from './api'
import { useLoad } from './useLoad'
import type { Category } from './resourceTypes'
import styles from './AccountPages.module.css'

export function AdminNavigation() {
  return (
    <nav className="section-tabs" aria-label="Управление платформой">
      <NavLink to="/admin/categories">Категории</NavLink>
      <NavLink to="/admin/users">Пользователи</NavLink>
      <NavLink to="/admin/tags">Теги</NavLink>
      <NavLink to="/admin/statistics">Статистика</NavLink>
    </nav>
  )
}

export default function AdminCategoriesPage() {
  const [revision, setRevision] = useState(0)
  const result = useLoad<Category[]>('/categories', revision)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  async function createCategory(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = event.currentTarget
    const name = String(new FormData(form).get('name') ?? '').trim()
    if (!name) {
      setError('Укажите название категории.')
      return
    }
    setError('')
    setBusy(true)
    try {
      await request<Category>('/categories', json('POST', { name }))
      form.reset()
      setRevision((previous) => previous + 1)
    } catch (problem) {
      setError(message(problem, 'Не удалось создать категорию', 'Категория с таким названием уже есть.'))
    } finally {
      setBusy(false)
    }
  }

  async function deleteCategory(category: Category) {
    if (!window.confirm(`Удалить категорию «${category.name}»?`)) return
    setError('')
    setBusy(true)
    try {
      await request<void>(`/categories/${encodeURIComponent(category.id)}`, { method: 'DELETE' })
      setRevision((previous) => previous + 1)
    } catch (problem) {
      setError(message(problem, 'Не удалось удалить категорию', 'Категория используется в карточках.'))
    } finally {
      setBusy(false)
    }
  }

  return (
    <main className={styles.page}>
      <BackNavigation fallback="/my-resources" />
      <h1>Категории</h1>
      <AdminNavigation />
      <div className="admin-grid">
        <form className={styles.form} onSubmit={createCategory}>
          <h2>Добавить категорию</h2>
          <label>Название<input name="name" required maxLength={100} /></label>
          <button className={styles.primary} disabled={busy} type="submit">Добавить</button>
        </form>
        <section className="stack">
          <h2>Список категорий</h2>
          {error && <p className={styles.panel} role="alert">{error}</p>}
          {result.state === 'loading' && <p role="status">Загружаем категории…</p>}
          {result.state === 'error' && <p role="alert">{message(result.error, 'Не удалось загрузить категории')}</p>}
          {result.state === 'ready' && (result.data.length === 0
            ? <p className={styles.panel}>Категорий пока нет.</p>
            : <ul className={styles.list}>
                {result.data.map((category) => (
                  <li key={category.id}>
                    <strong>{category.name}</strong>
                    <div className={styles.resourceMeta}>
                      <Link className={styles.secondary} to={`/admin/categories/${category.id}/edit`}>
                        Редактировать
                      </Link>
                      <button className={styles.danger} disabled={busy} type="button"
                        onClick={() => void deleteCategory(category)}>Удалить</button>
                    </div>
                  </li>
                ))}
              </ul>
          )}
        </section>
      </div>
    </main>
  )
}
