import { useState, type SubmitEvent } from 'react'
import { Link, useNavigate } from 'react-router'
import { json, message, request } from './api'
import { useLoad } from './useLoad'
import { useSession } from './session'
import { roleLabels, type Resource, type User } from './resourceTypes'
import { resourceStatusLabel } from './resourceStatus'
import styles from './AccountPages.module.css'

export default function MyResourcesPage() {
  const { session } = useSession()
  if (session.state !== 'ready' || !session.user) return null
  return <Profile key={session.user.id} user={session.user} />
}

function Profile({ user }: { user: User }) {
  const navigate = useNavigate()
  const { setUser } = useSession()
  const [editing, setEditing] = useState(false)
  const [pending, setPending] = useState(false)
  const [error, setError] = useState('')

  async function saveProfile(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    const fields = new FormData(event.currentTarget)
    const values = {
      name: String(fields.get('name') ?? '').trim(),
      email: String(fields.get('email') ?? '').trim(),
    }
    const patch: Partial<typeof values> = {}
    if (values.name !== user.name) patch.name = values.name
    if (values.email !== user.email) patch.email = values.email
    if (Object.keys(patch).length === 0) {
      setError('')
      setEditing(false)
      return
    }
    setPending(true)
    setError('')
    try {
      const updated = await request<User>(`/users/${encodeURIComponent(user.id)}`, json('PATCH', patch))
      setUser(updated)
      setEditing(false)
    } catch (problem) {
      setError(message(problem, 'Не удалось сохранить профиль', 'Email уже используется или профиль изменился.'))
    } finally {
      setPending(false)
    }
  }

  async function becomeAuthor() {
    setPending(true)
    setError('')
    try {
      setUser(await request<User>('/users/me/author', { method: 'POST' }))
    } catch (problem) {
      setError(message(problem, 'Не удалось стать автором'))
    } finally {
      setPending(false)
    }
  }

  async function logout() {
    setPending(true)
    setError('')
    try {
      await request<void>('/auth/logout', { method: 'POST' })
      setUser(null)
      navigate('/', { replace: true })
    } catch (problem) {
      setError(message(problem, 'Не удалось выйти из аккаунта'))
    } finally {
      setPending(false)
    }
  }

  return (
    <main className={styles.page}>
      <div className={styles.profileHeader}>
        <h1>Профиль</h1>
        <button className={styles.secondary} type="button" disabled={pending} onClick={() => void logout()}>Выйти</button>
      </div>
      <div className="profile-grid">
        <section className={styles.panel}>
          <h2>Учётная запись</h2>
          <dl className="profile-fields">
            <dt>Имя</dt><dd>{user.name}</dd>
            <dt>Email</dt><dd>{user.email}</dd>
            <dt>Роль</dt><dd>{roleLabels[user.role]}</dd>
          </dl>
          <button type="button" className={styles.secondary} disabled={pending} onClick={() => {
            setError('')
            setEditing(!editing)
          }}>{editing ? 'Отменить редактирование' : 'Редактировать профиль'}</button>

          {editing && <form className={`${styles.form} inline-form`} onSubmit={saveProfile}>
            <label>Имя<input name="name" defaultValue={user.name} required minLength={3} maxLength={100} autoComplete="name" /></label>
            <label>Email<input name="email" type="email" defaultValue={user.email} required maxLength={254} autoComplete="email" /></label>
            <button className={styles.primary} type="submit" disabled={pending}>Сохранить</button>
          </form>}
          {error && <p role="alert">{error}</p>}
        </section>

        {user.role === 'user' && <section className={styles.panel}>
          <h2>Публикация ресурсов</h2>
          <p>Авторы создают карточки, загружают файлы и отправляют работы на модерацию.</p>
          <button className={styles.primary} type="button" disabled={pending} onClick={() => void becomeAuthor()}>Стать автором</button>
        </section>}
        {user.role === 'author' && <AuthorResources />}
        {user.role === 'admin' && <section className={styles.panel}>
          <h2>Управление платформой</h2>
          <nav className="stack" aria-label="Операции администратора">
            <Link to="/moderation">Очередь модерации</Link>
            <Link to="/my-resources/archive">Архив карточек</Link>
            <Link to="/admin/categories">Категории</Link>
            <Link to="/admin/users">Пользователи</Link>
          </nav>
        </section>}
      </div>
    </main>
  )
}

function AuthorResources() {
  const result = useLoad<Resource[]>('/resources')
  return (
    <section className={styles.panel}>
      <h2>Мои ресурсы</h2>
      <div className={styles.accountActions}>
        <Link className={styles.primary} to="/my-resources/new">Новая карточка</Link>
        <Link className={styles.secondary} to="/my-resources/archive">Архив</Link>
      </div>
      {result.state === 'loading' && <p role="status">Загружаем карточки…</p>}
      {result.state === 'error' && <p role="alert">{message(result.error, 'Не удалось загрузить карточки')}</p>}
      {result.state === 'ready' && (result.data.length === 0
        ? <p>Карточек пока нет.</p>
        : <ul className={`${styles.list} profile-list`}>
            {result.data.map((resource) => <li key={resource.id}>
              <Link to={`/my-resources/${resource.id}`}>{resource.title}</Link>
              <span className={styles.status}>{resourceStatusLabel(resource.status)}</span>
            </li>)}
          </ul>
      )}
    </section>
  )
}
