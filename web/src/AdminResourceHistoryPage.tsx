import BackNavigation from './BackNavigation'
import { Link, useParams } from 'react-router'
import { message } from './api'
import { useLoad } from './useLoad'
import type { Resource } from './resourceTypes'
import styles from './AccountPages.module.css'

type HistoryEntry = {
  id: string
  action: string
  actor_id: string
  actor_name: string
  reviewed_version: number | null
  comment: string
  created_at: string
}

const actionNames: Record<string, string> = {
  approved: 'Одобрена',
  rejected: 'Отклонена',
  hidden: 'Снята с публикации',
}

export default function AdminResourceHistoryPage() {
  const { id = '' } = useParams()
  const resourceID = encodeURIComponent(id)
  const result = useLoad<HistoryEntry[]>(`/admin/resources/${resourceID}/history`)
  const resource = useLoad<Resource>(`/resources/${resourceID}`)

  return <main className={styles.page}>
    <BackNavigation fallback="/admin/statistics" />
    <h1>История модерации</h1>
    {resource.state === 'ready' && <p><Link to={`/moderation/${resourceID}`}>{resource.data.title}</Link></p>}
    {result.state === 'loading' && <p role="status">Загружаем историю…</p>}
    {result.state === 'error' && <p role="alert">{message(result.error, 'Не удалось загрузить историю')}</p>}
    {result.state === 'ready' && (result.data.length === 0
      ? <p className={styles.panel}>У карточки пока нет событий модерации.</p>
      : <ol className="history-list">
          {result.data.map((entry) => <li className={styles.panel} key={entry.id}>
            <div className={styles.resourceMeta}>
              <strong>{actionNames[entry.action] ?? entry.action}</strong>
              {entry.reviewed_version !== null && <span className={styles.status}>Редакция {entry.reviewed_version}</span>}
              <time dateTime={entry.created_at}>{new Date(entry.created_at).toLocaleString('ru-RU')}</time>
            </div>
            <p><Link to={`/admin/users/${entry.actor_id}`}>{entry.actor_name}</Link></p>
            {entry.comment && <p className={styles.resourceDescription}>{entry.comment}</p>}
          </li>)}
        </ol>)}
  </main>
}
