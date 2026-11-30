import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router'
import type { Resource } from './resourceTypes'
import styles from './AccountPages.module.css'

export default function ResourceArchivePage() {
  const navigate = useNavigate()
  const [resources, setResources] = useState<Resource[] | null>(null)
  const [error, setError] = useState(false)

  useEffect(() => {
    const controller = new AbortController()

    async function loadArchive() {
      try {
        // По cookie Go определит, какие карточки доступны пользователю.
        const response = await fetch('/api/v1/resources/archive', {
          signal: controller.signal,
        })

        if (response.status === 401) {
          navigate('/login', { replace: true })
          return
        }

        if (!response.ok) throw new Error(`HTTP ${response.status}`)

        const archive: Resource[] = await response.json()
        if (!controller.signal.aborted) setResources(archive)
      } catch {
        if (!controller.signal.aborted) setError(true)
      }
    }

    void loadArchive()
    return () => controller.abort()
  }, [navigate])

  return (
    <main className={styles.page}>
      <Link to="/my-resources">← Профиль</Link>
      <h1>Архив карточек</h1>

      {error && <p className={styles.panel} role="alert">Не удалось загрузить архив.</p>}

      {!error && resources === null && (
        <p className={styles.panel} role="status">Загружаем архив…</p>
      )}

      {resources?.length === 0 && <p className={styles.panel}>Архив пока пуст.</p>}

      {resources && resources.length > 0 && (
        <ul className={styles.list}>
          {resources.map((resource) => (
            <li key={resource.id}>
              <h3>
                <Link to={`/my-resources/${resource.id}`}>{resource.title}</Link>
              </h3>
              <span className={styles.status}>Версия {resource.version}</span>
            </li>
          ))}
        </ul>
      )}
    </main>
  )
}