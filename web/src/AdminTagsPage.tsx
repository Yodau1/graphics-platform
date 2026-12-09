import BackNavigation from './BackNavigation'
import { useState, type SubmitEvent } from 'react'
import { json, message, request } from './api'
import { useLoad } from './useLoad'
import type { Tag } from './resourceTypes'
import { AdminNavigation } from './AdminCategoriesPage'
import styles from './AccountPages.module.css'

export default function AdminTagsPage() {
  const [revision, setRevision] = useState(0)
  const [editing, setEditing] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const result = useLoad<Tag[]>('/tags', revision)

  async function saveTag(event: SubmitEvent<HTMLFormElement>, tag?: Tag) {
    event.preventDefault()
    const form = event.currentTarget
    const name = String(new FormData(form).get('name') ?? '').trim()
    if (!name) {
      setError('Укажите название тега.')
      return
    }

    setError('')
    setBusy(true)
    try {
      const path = tag ? `/tags/${encodeURIComponent(tag.id)}` : '/tags'
      await request<Tag>(path, json(tag ? 'PATCH' : 'POST', { name }))
      form.reset()
      setEditing(null)
      setRevision((value) => value + 1)
    } catch (problem) {
      setError(message(problem, 'Не удалось сохранить тег', 'Название уже занято или тег успели изменить.'))
    } finally {
      setBusy(false)
    }
  }

  async function deleteTag(tag: Tag) {
    if (!window.confirm(`Удалить тег «${tag.name}»?`)) return
    setError('')
    setBusy(true)
    try {
      await request<void>(`/tags/${encodeURIComponent(tag.id)}`, { method: 'DELETE' })
      setEditing(null)
      setRevision((value) => value + 1)
    } catch (problem) {
      setError(message(problem, 'Не удалось удалить тег', 'Тег используется в карточках.'))
    } finally {
      setBusy(false)
    }
  }

  return <main className={styles.page}>
    <BackNavigation fallback="/my-resources" />
    <h1>Теги</h1>
    <AdminNavigation />
    {error && <p className={styles.panel} role="alert">{error}</p>}
    <div className="admin-grid">
      <form className={styles.form} onSubmit={(event) => void saveTag(event)}>
        <h2>Добавить тег</h2>
        <label>Название<input name="name" required maxLength={100} /></label>
        <button className={styles.primary} type="submit" disabled={busy}>Добавить</button>
      </form>
      <section className="stack">
        <h2>Список тегов</h2>
        {result.state === 'loading' && <p role="status">Загружаем теги…</p>}
        {result.state === 'error' && <p role="alert">{message(result.error, 'Не удалось загрузить теги')}</p>}
        {result.state === 'ready' && (result.data.length === 0
          ? <p className={styles.panel}>Тегов пока нет.</p>
          : <ul className={styles.list}>
            {result.data.map((tag) => <li key={tag.id}>
              {editing === tag.id
                ? <form className={`${styles.form} inline-form`} onSubmit={(event) => void saveTag(event, tag)}>
                    <label>Название<input name="name" defaultValue={tag.name} required maxLength={100} /></label>
                    <div className={styles.resourceMeta}>
                      <button className={styles.primary} type="submit" disabled={busy}>Сохранить</button>
                      <button className={styles.secondary} type="button" disabled={busy}
                        onClick={() => setEditing(null)}>Отмена</button>
                    </div>
                  </form>
                : <>
                    <strong>{tag.name}</strong>
                    <div className={styles.resourceMeta}>
                      <button className={styles.secondary} type="button" disabled={busy} onClick={() => {
                        setError('')
                        setEditing(tag.id)
                      }}>Переименовать</button>
                      <button className={styles.danger} type="button" disabled={busy}
                        onClick={() => void deleteTag(tag)}>Удалить</button>
                    </div>
                  </>}
            </li>)}
          </ul>)}
      </section>
    </div>
  </main>
}
