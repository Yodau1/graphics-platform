import { useState, type SubmitEvent } from 'react'
import { useNavigate } from 'react-router'
import type { Resource } from './resourceTypes'
import styles from './AccountPages.module.css'

type Props = { resource: Resource }

export default function ResourceReviewForm({ resource }: Props) {
  const navigate = useNavigate()
  const [error, setError] = useState('')
  const [pending, setPending] = useState(false)

  async function submitReview(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    setError('')

    // Второй аргумент включает в FormData значение именно нажатой кнопки.
    const fields = new FormData(event.currentTarget, event.nativeEvent.submitter)
    const decision = fields.get('decision')
    const comment = String(fields.get('comment') ?? '').trim()

    if (decision !== 'approved' && decision !== 'rejected') return

    if (decision === 'rejected' && !comment) {
      setError('Укажи причину отклонения.')
      return
    }

    setPending(true)

    try {
      const response = await fetch(
        `/api/v1/moderation/resources/${encodeURIComponent(resource.id)}/review`,
        {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          // Go сверит версию с редакцией, которую открыл модератор.
          body: JSON.stringify({ version: resource.version, decision, comment }),
        },
      )

      if (response.status === 401) {
        navigate('/login', { replace: true })
        return
      }

      if (response.status === 403) {
        setError('Принимать решения может администратор.')
        return
      }

      if (response.status === 409) {
        setError('Карточка уже изменилась. Вернись в очередь и открой её снова.')
        return
      }

      if (!response.ok) {
        setError(`Не удалось сохранить решение (HTTP ${response.status}).`)
        return
      }

      // Очередь загрузится снова. Проверенная карточка из неё исчезнет.
      navigate('/moderation', { replace: true })
    } catch {
      setError('Не удалось связаться с сервером.')
    } finally {
      setPending(false)
    }
  }

  return (
    <section className={styles.filesSection} aria-labelledby="review-heading">
      <form className={styles.form} onSubmit={submitReview}>
        <h2 id="review-heading">Решение по версии {resource.version}</h2>

        <label>
          Комментарий (обязателен при отклонении)
          <textarea name="comment" rows={3} />
        </label>

        {error && <p role="alert">{error}</p>}

        <div className={styles.resourceMeta}>
          <button
            className={styles.primary}
            name="decision"
            value="approved"
            type="submit"
            disabled={pending}
          >
            Одобрить
          </button>

          <button
            className={styles.secondary}
            name="decision"
            value="rejected"
            type="submit"
            disabled={pending}
          >
            Отклонить
          </button>
        </div>

        {pending && <p role="status">Сохраняем решение…</p>}
      </form>
    </section>
  )
}