import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router'
import type { Review } from './resourceTypes'
import styles from './AccountPages.module.css'

export default function ResourceReviewResult({ resourceId }: { resourceId: string }) {
  const navigate = useNavigate()
  const [review, setReview] = useState<Review | null>(null)
  const [loaded, setLoaded] = useState(false)
  const [error, setError] = useState(false)

  useEffect(() => {
    const controller = new AbortController()

    async function loadReview() {
      try {
        const response = await fetch(
          `/api/v1/resources/${encodeURIComponent(resourceId)}/review`,
          { signal: controller.signal },
        )

        if (response.status === 401) {
          navigate('/login', { replace: true })
          return
        }

        // Для карточки без решения Go возвращает 404.
        if (response.status === 404) {
          if (!controller.signal.aborted) setLoaded(true)
          return
        }
        if (!response.ok) throw new Error(`HTTP ${response.status}`)

        const result: Review = await response.json()
        if (!controller.signal.aborted) {
          setReview(result)
          setLoaded(true)
        }
      } catch {
        if (!controller.signal.aborted) setError(true)
      }
    }

    void loadReview()
    return () => controller.abort()
  }, [resourceId, navigate])

  if (error) {
    return <p className={styles.panel} role="alert">Не удалось загрузить решение модератора.</p>
  }

  if (!loaded) return <p role="status">Загружаем решение…</p>
  if (!review) return <p className={styles.panel}>Решения модератора пока нет.</p>

  return (
    <section
      className={`${styles.panel} ${styles.filesSection}`}
      aria-labelledby="review-result-heading"
    >
      <h2 id="review-result-heading">Последнее решение модератора</h2>

      <div className={styles.resourceMeta}>
        <span className={styles.status}>
          {review.decision === 'approved' ? 'Одобрена' : 'Отклонена'}
        </span>
        <span>Редакция {review.reviewed_version}</span>
      </div>

      {review.comment && <p className={styles.resourceDescription}>{review.comment}</p>}
    </section>
  )
}