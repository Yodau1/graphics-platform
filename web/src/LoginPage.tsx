import BackNavigation from './BackNavigation'
import { useState, type SubmitEvent } from 'react'
import { Link, useLocation, useNavigate } from 'react-router'
import { request } from './api'
import { useSession } from './session'
import type { User } from './resourceTypes'
import styles from './AccountPages.module.css'

export default function LoginPage() {
  const navigate = useNavigate()
  const location = useLocation()
  const { setUser, reloadSession } = useSession()
  const [message, setMessage] = useState('')
  const [pending, setPending] = useState(false)

  async function login(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault() // Отправляем форму через fetch без перезагрузки.
    const fields = Object.fromEntries(new FormData(event.currentTarget))
    setMessage('')
    setPending(true)

    try {
      const response = await fetch('/api/v1/auth/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(fields),
      })

      if (!response.ok) {
        if (response.status === 403) {
          // У ответа 403 могут быть разные причины. Проверяем код из JSON.
          const body = await response.json().catch(() => null)

          if (body?.error === 'account_blocked') {
            setMessage('Учётная запись заблокирована.')
            return
          }
        }

        setMessage(response.status === 401 ? 'Неверный email или пароль.' : 'Не удалось войти.')
        return
      }

      // Логин установил cookie. Читаем профиль отдельным запросом.
      try {
        setUser(await request<User>('/users/me'))
      } catch {
        reloadSession()
      }
      const from: unknown = location.state?.from
      const target = typeof from === 'string' && from.startsWith('/') && !from.startsWith('//') ? from : '/'
      navigate(target, { replace: true })
    } catch {
      setMessage('Не удалось связаться с сервером.')
    } finally {
      setPending(false)
    }
  }

  return (
    <main className={`${styles.page} ${styles.compact}`}>
      <BackNavigation />
      <h1>Вход</h1>

      <form className={styles.form} onSubmit={login}>
        <label>
          Электронная почта
          <input name="email" type="email" required autoComplete="username" />
        </label>

        <label>
          Пароль
          <input name="password" type="password" required autoComplete="current-password" />
        </label>

        {message && <p role="alert">{message}</p>}

        <button className={styles.primary} type="submit" disabled={pending}>
          {pending ? 'Входим…' : 'Войти'}
        </button>
      </form>

      <p className={styles.message}>
        Нет аккаунта? <Link to="/register">Зарегистрироваться</Link>
      </p>
    </main>
  )
}