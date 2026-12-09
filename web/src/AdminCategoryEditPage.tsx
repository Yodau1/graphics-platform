import BackNavigation from './BackNavigation'
import { useState, type SubmitEvent } from 'react'
import { useNavigate, useParams } from 'react-router'
import { ApiError, json, message, request } from './api'
import type { Category } from './resourceTypes'
import { useLoad } from './useLoad'
import styles from './AccountPages.module.css'

export default function AdminCategoryEditPage() {
  const { id = '' } = useParams()
  const path = `/categories/${encodeURIComponent(id)}`

  // Форма получает актуальное название по ID даже при прямом открытии страницы.
  const result = useLoad<Category>(path)

  return (
    <main className={styles.page}>
      <BackNavigation fallback="/admin/categories" />
      <h1>Редактирование категории</h1>
      {result.state === 'loading' && <p role="status">Загружаем категорию…</p>}
      {result.state === 'error' && <p className={styles.panel} role="alert">
        {result.error instanceof ApiError && result.error.status === 404
          ? 'Категория не найдена.'
          : message(result.error, 'Не удалось загрузить категорию')}
      </p>}
      {result.state === 'ready' && <CategoryForm key={id} category={result.data} path={path} />}
    </main>
  )
}

function CategoryForm({ category, path }: { category: Category; path: string }) {
  const navigate = useNavigate()
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  async function save(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    const name = String(new FormData(event.currentTarget).get('name') ?? '').trim()
    if (!name) {
      setError('Укажите название категории.')
      return
    }
    if (name === category.name) {
      navigate('/admin/categories', { replace: true })
      return
    }
    setBusy(true)
    setError('')
    try {
      await request<Category>(path, json('PATCH', { name }))
      navigate('/admin/categories', { replace: true })
    } catch (problem) {
      setError(message(problem, 'Не удалось сохранить категорию',
        'Категория с таким названием уже есть или запись изменилась.'))
    } finally {
      setBusy(false)
    }
  }

  return (
    <form className={styles.form} onSubmit={save}>
      <label>Название<input name="name" defaultValue={category.name} required maxLength={100} disabled={busy} /></label>
      {error && <p role="alert">{error}</p>}
      <button className={styles.primary} disabled={busy} type="submit">Сохранить</button>
    </form>
  )
}
