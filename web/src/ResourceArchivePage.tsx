import BackNavigation from './BackNavigation'
import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router'
import type { Resource } from './resourceTypes'
import styles from './AccountPages.module.css'
import { message, request } from './api'
import { useSession } from './session'

export default function ResourceArchivePage() {
  const navigate = useNavigate()
  const [resources, setResources] = useState<Resource[] | null>(null)
  const [error, setError] = useState(false)
  const { session } = useSession()
  const user = session.state === 'ready' ? session.user : null
  const [restoringID, setRestoringID] = useState<string | null>(null)
  const [restoredID, setRestoredID] = useState<string | null>(null)
  const [restoreError, setRestoreError] = useState('')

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

  async function restoreResource(id: string) {
    setRestoringID(id)
    setRestoredID(null)
    setRestoreError('')

    try {
      await request<void>(`/resources/${encodeURIComponent(id)}/restore`, {
        method: 'POST',
      })

      // После ответа 204 карточка больше не входит в список архивных.
      setResources((current) => current?.filter((resource) => resource.id !== id) ?? null)
      setRestoredID(id)
    } catch (problem) {
      setRestoreError(message(
        problem,
        'Не удалось восстановить карточку.',
        'Карточка уже изменилась. Обновите страницу.',
      ))
    } finally {
      setRestoringID(null)
    }
  }

  return (
    <main className={styles.page}>
      <BackNavigation fallback="/my-resources" />
      <h1>Архив карточек</h1>
      {restoreError && <p role="alert">{restoreError}</p>}
      {restoredID && (
        <p role="status">
          Карточка восстановлена как черновик.{' '}
          <Link to={`/my-resources/${restoredID}/edit`}>Перейти к редактированию</Link>.
          {' '}Если эту редакцию уже проверяли, внесите изменения перед повторной отправкой.
        </p>
      )}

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
              {user?.role === 'author' && user.id === resource.author_id && (
                <button
                  type="button"
                  className={styles.secondary}
                  disabled={restoringID !== null}
                  onClick={() => void restoreResource(resource.id)}>
                  {restoringID === resource.id ? 'Восстанавливаем…' : 'Восстановить из архива'}
                </button>
              )}
            </li>
          ))}
        </ul>
      )}
    </main>
  )
}