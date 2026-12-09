import { useState, type SubmitEvent } from 'react'
import { Link, NavLink, useNavigate } from 'react-router'
import { json, message, request } from './api'
import { useLoad } from './useLoad'
import { useSession } from './session'
import { roleLabels, type Resource, type User } from './resourceTypes'
import { Downloads, Favorites } from './ProfileActivity'
import { resourceStatusLabel } from './resourceStatus'
import styles from './AccountPages.module.css'
import ChangePasswordForm from './ChangePasswordForm'

type Section = 'profile' | 'favorites' | 'downloads' | 'resources' | 'moderation'

export default function MyResourcesPage({ section = 'profile' }: { section?: Section }) {
  const { session } = useSession()
  if (session.state !== 'ready' || !session.user) return null
  return <Profile key={session.user.id} user={session.user} section={section} />
}

function Profile({ user, section }: { user: User; section: Section }) {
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
        <h1>Личный кабинет</h1>
        <button className={styles.secondary} type="button" disabled={pending} onClick={() => void logout()}>Выйти</button>
      </div>
      <nav className="section-tabs account-tabs" aria-label="Разделы личного кабинета">
        <NavLink to="/my-resources" end>Профиль</NavLink>
        {user.role === 'author' && <>
          <NavLink to="/my-resources/list">Мои карточки</NavLink>
          <NavLink to="/my-resources/moderation">Модерация</NavLink>
        </>}
        <NavLink to="/my-resources/favorites">Избранное</NavLink>
        <NavLink to="/my-resources/downloads">История скачиваний</NavLink>
      </nav>
      {section === 'resources' && <AuthorResources moderation={false} />}
      {section === 'moderation' && <AuthorResources moderation />}
      {section === 'favorites' && <Favorites />}
      {section === 'downloads' && <Downloads />}
      {section === 'profile' && <div className="profile-grid">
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
        <ChangePasswordForm />
        {user.role === 'user' && <section className={styles.panel}>
          <h2>Публикация ресурсов</h2>
          <p>Авторы создают карточки, загружают файлы и отправляют работы на модерацию.</p>
          <button className={styles.primary} type="button" disabled={pending} onClick={() => void becomeAuthor()}>Стать автором</button>
        </section>}
        {user.role === 'author' && <section className={styles.panel}>
          <h2>Кабинет автора</h2>
          <div className={styles.accountActions}>
            <Link className={styles.primary} to="/my-resources/new">Создать карточку</Link>
            <Link className={styles.secondary} to="/my-resources/list">Мои карточки</Link>
          </div>
        </section>}
        {user.role === 'admin' && <section className={styles.panel}>
          <h2>Управление платформой</h2>
          <nav className="stack" aria-label="Операции администратора">
            <Link to="/moderation">Очередь модерации</Link>
            <Link to="/my-resources/archive">Архив карточек</Link>
            <Link to="/admin/categories">Категории</Link>
            <Link to="/admin/users">Пользователи</Link>
            <Link to="/admin/tags">Теги</Link>
            <Link to="/admin/statistics">Статистика</Link>
          </nav>
        </section>}
      </div>}
      {section !== 'profile' && error && <p role="alert">{error}</p>}
    </main>
  )
}

function AuthorResources({ moderation }: { moderation: boolean }) {
  const result = useLoad<Resource[]>('/resources')
  return (
    <section className="stack">
      <div className={styles.toolbar}>
        <h2>{moderation ? 'Модерация моих карточек' : 'Мои карточки'}</h2>
        {!moderation && <div className={styles.resourceMeta}>
          <Link className={styles.secondary} to="/my-resources/archive">Архив</Link>
          <Link className={styles.primary} to="/my-resources/new">Создать карточку</Link>
        </div>}
      </div>
      {result.state === 'loading' && <p role="status">Загружаем карточки…</p>}
      {result.state === 'error' && <p role="alert">{message(result.error, 'Не удалось загрузить карточки')}</p>}
      {result.state === 'ready' && (moderation ? (
        <div className="moderation-grid">
          <section className={styles.panel}>
            <h3>На модерации</h3>
            <ResourceList resources={result.data.filter((resource) => resource.status === 'pending')}
              empty="Карточек на проверке нет." review />
          </section>
          <section className={styles.panel}>
            <h3>Отклонённые</h3>
            <ResourceList resources={result.data.filter((resource) => resource.status === 'rejected')}
              empty="Отклонённых карточек нет." review />
          </section>
        </div>
      ) : <ResourceList resources={result.data} empty="Карточек пока нет." />)}
    </section>
  )
}

function ResourceList({ resources, empty, review = false }: {
  resources: Resource[]
  empty: string
  review?: boolean
}) {
  if (!resources.length) return <p className={styles.message}>{empty}</p>
  return (
    <ul className={styles.list}>
      {resources.map((resource) => {
        const path = `/my-resources/${resource.id}`
        return <li key={resource.id}>
          <div className="resource-list-title">
            <Link to={review ? `${path}/review` : path}>{resource.title}</Link>
            {review && resource.status === 'rejected' && <Link to={`${path}/edit`}>Исправить</Link>}
          </div>
          <span className={styles.status}>{resourceStatusLabel(resource.status)}</span>
        </li>
      })}
    </ul>
  )
}
