import { useState, type SubmitEvent } from 'react'
import { useNavigate } from 'react-router'
import { json, message, request } from './api'
import type { Resource } from './resourceTypes'
import styles from './AccountPages.module.css'

export default function HideResourceForm({ resource, publishedVersion, onHidden }: { resource: Resource; publishedVersion: number; onHidden: () => void }) {
  const navigate = useNavigate()
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  async function hide(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    const reason = String(new FormData(event.currentTarget).get('reason') ?? '').trim()
    if (!reason) {
      setError('Укажите причину снятия с публикации.')
      return
    }
    setBusy(true)
    setError('')
    try {
      // Сервер сверяет версию опубликованной карточки перед сменой статуса.
      await request<Resource>(
        `/moderation/resources/${encodeURIComponent(resource.id)}/hide`,
        json('POST', { version: publishedVersion, reason }),)
      onHidden()
      navigate(`/moderation/${resource.id}`, { replace: true })
    } catch (problem) {
      setError(message(problem, 'Не удалось снять карточку с публикации', 'Статус или редакция изменились. Обновите страницу.'))
    } finally {
      setBusy(false)
    }
  }

  return (
    <form className={styles.form} onSubmit={hide}>
      <h2>Снять с публикации</h2>
      <label>Причина<textarea name="reason" rows={4} required /></label>
      {error && <p role="alert">{error}</p>}
      <button className={styles.danger} type="submit" disabled={busy}>
        {busy ? 'Сохраняем…' : 'Снять с публикации'}
      </button>
    </form>
  )
}
