import BackNavigation from './BackNavigation'
import { useState, type SubmitEvent } from 'react'
import { Link } from 'react-router'
import styles from './AccountPages.module.css'

export default function RegisterPage() {
  const [message, setMessage] = useState('')
  const [pending, setPending] = useState(false)

  async function register(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = event.currentTarget
    const fields = Object.fromEntries(new FormData(form))
    setMessage('')
    setPending(true)

    try {
      const response = await fetch('/api/v1/users', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(fields),
      })

      if (!response.ok) {
        if (response.status === 400 || response.status === 409) {
          const body = await response.json().catch(() => null)
          setMessage(
            typeof body?.message === 'string'
              ? body.message
              : 'Проверьте данные формы регистрации.',
          )
        } else {
          setMessage('Не удалось создать аккаунт. Попробуйте позже.')
        }
      
        return
      }

      form.reset() // Очищаем поля после успешной регистрации.
      setMessage('Аккаунт создан.')
    } catch {
      setMessage('Не удалось связаться с сервером.')
    } finally {
      setPending(false)
    }
  }

  return (
    <main className={`${styles.page} ${styles.compact}`}>
      <BackNavigation />
      <h1>Регистрация</h1>

      <form className={styles.form} onSubmit={register}>
        <label>
          Имя
          <input name="name" required minLength={3} maxLength={100} autoComplete="name" />
        </label>

        <label>
          Электронная почта
          <input name="email" type="email" required maxLength={254} autoComplete="email" />
        </label>

        <label>
          Пароль
          <input name="password" type="password" required minLength={8} autoComplete="new-password" />
        </label>

        {message && <p role="status">{message}</p>}

        <button className={styles.primary} type="submit" disabled={pending}>
          {pending ? 'Регистрируем…' : 'Зарегистрироваться'}
        </button>
      </form>

      <p className={styles.message}>
        Уже есть аккаунт? <Link to="/login">Войти</Link>
      </p>
    </main>
  )
}