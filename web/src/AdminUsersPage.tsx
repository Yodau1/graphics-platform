import BackNavigation from './BackNavigation'
import { Link, useSearchParams } from 'react-router'
import { message } from './api'
import { useLoad } from './useLoad'
import { roleLabels, type User } from './resourceTypes'
import { AdminNavigation } from './AdminCategoriesPage'
import styles from './AccountPages.module.css'

const PAGE_SIZE = 20

export default function AdminUsersPage() {
  const [params, setParams] = useSearchParams()
  const requestedPage = Number(params.get('page') ?? 1)
  const page = Number.isSafeInteger(requestedPage) && requestedPage > 0 && requestedPage <= 1_000_000
    ? requestedPage
    : 1
  const result = useLoad<User[]>(`/users?limit=${PAGE_SIZE + 1}&offset=${(page - 1) * PAGE_SIZE}`)

  function goToPage(nextPage: number) {
    setParams(nextPage > 1 ? { page: String(nextPage) } : {})
  }

  return (
    <main className={styles.page}>
      <BackNavigation fallback="/my-resources" />
      <h1>Пользователи</h1>
      <AdminNavigation />
      {result.state === 'loading' && <p role="status">Загружаем пользователей…</p>}
      {result.state === 'error' && <p role="alert">{message(result.error, 'Не удалось загрузить пользователей')}</p>}
      {result.state === 'ready' && <>
        {result.data.length === 0 && <p className={styles.panel}>На этой странице нет пользователей.</p>}
        <ul className="stack users-list">
          {result.data.slice(0, PAGE_SIZE).map((user) => (
            <li key={user.id} className={`${styles.panel} user-row`}>
              <div>
                <strong>
                  <Link to={`/admin/users/${user.id}${page > 1 ? `?page=${page}` : ''}`}>{user.name}</Link>
                </strong>
                <p>{user.email}</p>
                <div className={styles.resourceMeta}>
                  <span className={styles.status}>{roleLabels[user.role]}</span>
                  <span>{user.is_active ? 'Активен' : 'Заблокирован'}</span>
                </div>
              </div>
            </li>
          ))}
        </ul>
        {(page > 1 || result.data.length > PAGE_SIZE) && (
          <nav className="pagination" aria-label="Страницы списка пользователей">
            {page > 1 && <button className={styles.secondary} onClick={() => goToPage(page - 1)}>Назад</button>}
            <span>Страница {page}</span>
            {result.data.length > PAGE_SIZE &&
              <button className={styles.secondary} onClick={() => goToPage(page + 1)}>Далее</button>}
          </nav>
        )}
      </>}
    </main>
  )
}
