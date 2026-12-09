import BackNavigation from './BackNavigation'
import { useState } from 'react'
import { useNavigate, useParams, useSearchParams } from 'react-router'
import { ApiError, json, message, request } from './api'
import { roleLabels, type User } from './resourceTypes'
import { useSession } from './session'
import { useLoad } from './useLoad'
import styles from './AccountPages.module.css'

export default function AdminUserPage() {
  const { id = '' } = useParams()
  const [params] = useSearchParams()
  const page = params.get('page')
  const listURL = page ? `/admin/users?${new URLSearchParams({ page })}` : '/admin/users'
  const path = `/users/${encodeURIComponent(id)}`
  const [revision, setRevision] = useState(0)

  // При прямом открытии страницы читаем пользователя по ID из URL.
  const result = useLoad<User>(path, revision)

  return (
    <main className={styles.page}>
      <BackNavigation fallback={listURL} />
      <h1>{result.state === 'ready' ? result.data.name : 'Учётная запись'}</h1>
      {result.state === 'loading' && <p role="status">Загружаем учётную запись…</p>}
      {result.state === 'error' && <p className={styles.panel} role="alert">
        {result.error instanceof ApiError && result.error.status === 404
          ? 'Пользователь не найден.'
          : message(result.error, 'Не удалось загрузить учётную запись')}
      </p>}
      {result.state === 'ready' && (
        <UserAccount key={result.data.id} user={result.data} path={path} listURL={listURL}
          onStatusChanged={() => setRevision((previous) => previous + 1)} />
      )}
    </main>
  )
}

function UserAccount({ user, path, listURL, onStatusChanged }: {
  user: User
  path: string
  listURL: string
  onStatusChanged: () => void
}) {
  const navigate = useNavigate()
  const { session, setUser } = useSession()
  const isOwnAccount = session.state === 'ready' && session.user?.id === user.id
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  async function changeAccount(action: 'status' | 'delete') {
    const verb = action === 'delete' ? 'Удалить' : user.is_active ? 'Заблокировать' : 'Разблокировать'
    if (!window.confirm(`${verb} пользователя «${user.name}»?`)) return
    setBusy(true)
    setError('')
    try {
      if (action === 'delete') {
        await request<void>(path, { method: 'DELETE' })
      } else {
        await request<User>(`${path}/status`, json('PATCH', { is_active: !user.is_active }))
      }
      if (session.state === 'ready' && session.user?.id === user.id) {
        setUser(null)
        navigate('/login', { replace: true })
      } else if (action === 'delete') {
        navigate(listURL, { replace: true })
      } else {
        onStatusChanged()
      }
    } catch (problem) {
      setError(message(problem, 'Не удалось выполнить действие', action === 'delete'
        ? 'Аккаунт связан с другими записями. Его можно заблокировать.'
        : 'Статус пользователя изменился. Обновите страницу.'))
    } finally {
      setBusy(false)
    }
  }

  return (
    <section className={styles.panel}>
      <dl className="profile-fields">
        <dt>Email</dt><dd>{user.email}</dd>
        <dt>Роль</dt><dd>{roleLabels[user.role]}</dd>
        <dt>Статус</dt><dd>{user.is_active ? 'Активен' : 'Заблокирован'}</dd>
      </dl>
      {error && <p role="alert">{error}</p>}
      <div className={styles.accountActions}>
        {!isOwnAccount && (
          <button
            type="button"
            className={styles.secondary}
            disabled={busy}
            onClick={() => void changeAccount('status')}
          >
            {user.is_active ? 'Заблокировать' : 'Разблокировать'}
          </button>
        )}
      
        <button className={styles.danger} disabled={busy} onClick={() => void changeAccount('delete')}>
          Удалить учётную запись
        </button>
      </div>
    </section>
  )
}
