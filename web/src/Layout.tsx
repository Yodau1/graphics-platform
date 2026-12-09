import { useEffect, useState } from 'react'
import BackNavigation from './BackNavigation'
import { Link, Navigate, NavLink, Outlet, useLocation } from 'react-router'
import { ApiError, request } from './api'
import type { User } from './resourceTypes'
import { SessionContext, useSession, type Session } from './session'
import styles from './AccountPages.module.css'

export default function Layout() {
  const [session, setSession] = useState<Session>({ state: 'loading' })
  const [revision, setRevision] = useState(0)

  useEffect(() => {
    const controller = new AbortController()

    // После обновления вкладки Go восстанавливает профиль по HttpOnly cookie.
    request<User>('/users/me', { signal: controller.signal }).then(
      (user) => {
        if (!controller.signal.aborted) setSession({ state: 'ready', user })
      },
      (error: unknown) => {
        if (controller.signal.aborted) return
        if (error instanceof ApiError && error.status === 401) {
          setSession({ state: 'ready', user: null })
          return
        }
        setSession({ state: 'error', message: 'Не удалось загрузить профиль.' })
      },
    )

    return () => controller.abort()
  }, [revision])

  const user = session.state === 'ready' ? session.user : null

  return (
    <SessionContext.Provider value={{
      session,
      setUser: (updated) => setSession({ state: 'ready', user: updated }),
      reloadSession: () => {
        setSession({ state: 'loading' })
        setRevision((current) => current + 1)
      },
    }}>
      <header className="site-header">
        <div className="site-header-inner">
          <Link className="site-brand" to="/">
            <span className="brand-mark" aria-hidden="true"><img src="/site-logo.svg" alt="" width="34" height="34" /></span>
            <span>Графическая<span className="brand-tail"> платформа</span></span>
          </Link>
          <nav className="site-nav" aria-label="Основная навигация">
            <NavLink to="/" end>Каталог</NavLink>
            {user?.role === 'author' && <NavLink to="/my-resources/list">Мои карточки</NavLink>}
            {user?.role === 'admin' && (
              <>
                <NavLink to="/moderation">Модерация</NavLink>
                <NavLink to="/admin/categories">Управление</NavLink>
              </>
            )}
          </nav>
          <div className="site-actions">
            {user ? (
              <NavLink to="/my-resources" end className="site-profile">Профиль</NavLink>
            ) : session.state === 'ready' ? (
              <>
                <NavLink to="/login" className="site-profile">Войти</NavLink>
                <Link className={styles.primary} to="/register">Регистрация</Link>
              </>
            ) : session.state === 'error' ? (
              <Link className="site-profile" to="/my-resources">Профиль</Link>
            ) : null}
          </div>
        </div>
      </header>
      <Outlet />
    </SessionContext.Provider>
  )
}

// Ограничиваем доступ к экранам. Права на операции по-прежнему проверяет Go.
export function RequireSession({ role }: { role?: User['role'] }) {
  const { session, reloadSession } = useSession()
  const location = useLocation()

  if (session.state === 'loading') return <main className={styles.page} role="status">Проверяем сессию…</main>
  if (session.state === 'error') return (
    <main className={styles.page}>
      <p role="alert">{session.message}</p>
      <button className={styles.secondary} onClick={reloadSession}>Повторить</button>
    </main>
  )
  if (!session.user) return <Navigate to="/login" replace state={{ from: location.pathname + location.search }} />
  if (role && session.user.role !== role) return (
    <main className={styles.page}>
      <h1>Доступ ограничен</h1>
      <BackNavigation fallback="/my-resources" />
    </main>
  )
  return <Outlet />
}
