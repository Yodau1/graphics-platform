import BackNavigation from './BackNavigation'
import { useEffect, useState } from 'react'
import { Link, useLocation, useNavigate } from 'react-router'
import type { Resource } from './resourceTypes'
import styles from './AccountPages.module.css'

export default function ModerationQueuePage() {
  const navigate = useNavigate()
  const { state } = useLocation()
  const [resources, setResources] = useState<Resource[] | null>(null)
  const [error, setError] = useState('')

  useEffect(() => {
    const controller = new AbortController()

    async function loadQueue() {
      try {
        const response = await fetch('/api/v1/moderation/resources', {
          signal: controller.signal,
        })

        if (response.status === 401) {
          navigate('/login', { replace: true }) // Сессии нет или она истекла.
          return
        }

        if (response.status === 403) {
          setError('Очередь модерации доступна администратору.')
          return
        }

        if (!response.ok) throw new Error(`HTTP ${response.status}`)

        const queue: Resource[] = await response.json()
        setResources(queue)
      } catch {
        if (!controller.signal.aborted) setError('Не удалось загрузить очередь.')
      }
    }

    void loadQueue()
    return () => controller.abort() // Отменяем запрос при уходе со страницы.
  }, [navigate])

  return (
    <main className={styles.page}>
      <BackNavigation fallback="/my-resources" />
      <h1>Очередь модерации</h1>
      {(state?.decision === 'approved' || state?.decision === 'rejected') && (
        <p className="success-message" role="status">
          {state.decision === 'approved' ? 'Карточка одобрена.' : 'Карточка отклонена.'}
        </p>
      )}
      <p>Чтобы снять карточку с публикации, откройте её в <Link to="/">каталоге</Link>.</p>

      {error && <p className={styles.panel} role="alert">{error}</p>}

      {!error && resources === null && (
        <p className={styles.panel} role="status">Загружаем очередь…</p>
      )}

      {resources?.length === 0 && (
        <p className={styles.panel}>Карточек на проверке пока нет.</p>
      )}

      {resources && resources.length > 0 && (
        <ul className={styles.list}>
          {resources.map((resource) => (
            <li key={resource.id}>
              <h3>
                <Link to={`/moderation/${resource.id}`}>{resource.title}</Link>
              </h3>
              <span className={styles.status}>Версия {resource.version}</span>
            </li>
          ))}
        </ul>
      )}
    </main>
  )
}