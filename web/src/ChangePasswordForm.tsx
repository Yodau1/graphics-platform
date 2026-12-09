import { useState, type SubmitEvent } from 'react'
import { ApiError, json, message, request } from './api'
import styles from './AccountPages.module.css'

export default function ChangePasswordForm() {
  const [pending, setPending] = useState(false)
  const [error, setError] = useState('')
  const [success, setSuccess] = useState(false)

  async function changePassword(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()

    // Сохраняем ссылку на форму, чтобы очистить её после успешного запроса.
    const form = event.currentTarget
    const fields = new FormData(form)
    const currentPassword = String(fields.get('current_password') ?? '')
    const newPassword = String(fields.get('new_password') ?? '')
    const confirmation = String(fields.get('confirm_password') ?? '')

    setError('')
    setSuccess(false)

    // Повтор пароля нужен только для проверки опечатки перед отправкой.
    if (newPassword !== confirmation) {
      setError('Новый пароль и его подтверждение не совпадают.')
      return
    }

    setPending(true)
    try {
      // request<void> обрабатывает успешный ответ 204 без тела.
      await request<void>('/users/me/password', json('PATCH', {
        current_password: currentPassword,
        new_password: newPassword,
      }))

      form.reset()
      setSuccess(true)
    } catch (problem) {
      if (problem instanceof ApiError && problem.status === 400) {
        setError('Проверьте текущий пароль и требования к новому паролю.')
        return
      }

      setError(message(
        problem,
        'Не удалось изменить пароль.',
        'Данные аккаунта изменились. Повторите попытку.',
      ))
    } finally {
      setPending(false)
    }
  }

  return (
    <section className={styles.panel}>
      <h2>Смена пароля</h2>

      <form className={styles.form} onSubmit={changePassword}>
        <label>
          Текущий пароль
          <input name="current_password" type="password" autoComplete="current-password" required />
        </label>

        <label>
          Новый пароль
          <input name="new_password" type="password" autoComplete="new-password" required />
        </label>

        <p className={styles.message}>Минимум 8 символов, максимум 72 байта.</p>

        <label>
          Повторите новый пароль
          <input name="confirm_password" type="password" autoComplete="new-password" required />
        </label>

        {error && <p role="alert">{error}</p>}
        {success && <p role="status">Пароль изменён.</p>}

        <button className={styles.primary} type="submit" disabled={pending}>
          {pending ? 'Сохраняем…' : 'Изменить пароль'}
        </button>
      </form>
    </section>
  )
}