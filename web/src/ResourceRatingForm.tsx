import { useState, type SubmitEvent } from 'react'
import { json, message, request } from './api'
import { useLoad } from './useLoad'
import styles from './AccountPages.module.css'

export default function ResourceRatingForm({ path }: { path: string }) {
  const rating = useLoad<{ score: number | null }>(path)
  const [selectedScore, setSelectedScore] = useState<number | null>(null)
  const [saved, setSaved] = useState(false)
  const [pending, setPending] = useState(false)
  const [error, setError] = useState('')

  if (rating.state === 'loading') return <p role="status">Загружаем оценку…</p>
  if (rating.state === 'error') {
    return <p role="alert">{message(rating.error, 'Не удалось загрузить вашу оценку.')}</p>
  }

  // Пока пользователь не выбрал новые звёзды, показываем оценку с сервера.
  const score = selectedScore ?? rating.data.score ?? 0

  async function saveRating(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    if (score < 1 || score > 5) return

    setPending(true)
    setError('')
    setSaved(false)
    try {
      const result = await request<{ score: number }>(path, json('POST', { score }))
      setSelectedScore(result.score)
      setSaved(true)
    } catch (problem) {
      setError(message(problem, 'Не удалось сохранить оценку.'))
    } finally {
      setPending(false)
    }
  }

  return (
    <form className="rating-form" onSubmit={saveRating}>
      <fieldset className="tag-picker" disabled={pending}>
        <legend>Ваша оценка</legend>
        <div className="rating-stars">
          {[1, 2, 3, 4, 5].map((value) => (
            <label key={value} className={value <= score ? 'selected-star' : ''}>
              <input
                type="radio"
                name="score"
                value={value}
                checked={value === score}
                aria-label={`Оценка ${value} из 5`}
                onChange={() => {
                  setSelectedScore(value)
                  setSaved(false)
                }}
              />
              <span aria-hidden="true">{value <= score ? '★' : '☆'}</span>
            </label>
          ))}
        </div>
      </fieldset>

      <button type="submit" className={styles.secondary} disabled={pending || score < 1}>
        {pending ? 'Сохраняем…' : 'Сохранить оценку'}
      </button>
      {error && <p role="alert">{error}</p>}
      {saved && <p role="status">Оценка сохранена.</p>}
    </form>
  )
}