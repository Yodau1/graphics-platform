import { useEffect, useState } from 'react'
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
          <Link className="site-brand" to="/">Графическая платформа</Link>
          <nav className="site-nav" aria-label="Основная навигация">
            <NavLink to="/" end>Каталог</NavLink>
            {user && <NavLink to="/my-resources">Профиль</NavLink>}
            {user?.role === 'admin' && <>
              <NavLink to="/moderation">Модерация</NavLink>
              <NavLink to="/admin/categories">Управление</NavLink>
            </>}
            {session.state === 'ready' && !user && <>
              <NavLink to="/login">Вход</NavLink>
              <NavLink to="/register">Регистрация</NavLink>
            </>}
            {session.state === 'error' && <Link to="/my-resources">Профиль</Link>}
          </nav>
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
      <Link to="/my-resources">Вернуться в профиль</Link>
    </main>
  )
  return <Outlet />
}
