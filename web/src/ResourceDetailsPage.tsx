import { useState } from 'react'
import BackNavigation from './BackNavigation'
import { Link, NavLink, useNavigate, useParams } from 'react-router'
import { ApiError, message, request } from './api'
import { useLoad } from './useLoad'
import { useSession } from './session'
import { resourceStatusLabel } from './resourceStatus'
import ResourceFilesSection from './ResourceFilesSection'
import ResourceReviewForm from './ResourceReviewForm'
import ResourceReviewResult from './ResourceReviewResult'
import ResourceAuthorActions from './ResourceAuthorActions'
import HideResourceForm from './HideResourceForm'
import { AuthorStatistics } from './Statistics'
import type { Resource, ResourceFile } from './resourceTypes'
import styles from './AccountPages.module.css'

type Section = 'overview' | 'files' | 'edit' | 'review' | 'hide'
type ResourceDetails = Resource & {
  published_version: number | null
}

export default function ResourceDetailsPage({ section, moderation = false }: {
  section: Section
  moderation?: boolean
}) {
  const { id = '' } = useParams()
  const navigate = useNavigate()
  const { session } = useSession()
  const [revision, setRevision] = useState(0)
  const [notice, setNotice] = useState<{ resourceID: string; text: string }>()
  const apiPath = `/resources/${encodeURIComponent(id)}`
  const result = useLoad<ResourceDetails>(apiPath, revision)
  const resource = result.state === 'ready' ? result.data : null
  const base = `${moderation ? '/moderation' : '/my-resources'}/${encodeURIComponent(id)}`
  const user = session.state === 'ready' ? session.user : null
  const isAuthor = user?.role === 'author' && user.id === resource?.author_id
  const canEdit = isAuthor && !!resource && ['draft', 'rejected', 'published', 'hidden'].includes(resource.status)
  const canManage = isAuthor && resource?.status !== 'archived'
  const readOnly = section === 'edit' && !canManage

  function reload(text?: string) {
    if (text) setNotice({ resourceID: id, text })
    setRevision((previous) => previous + 1)
  }

  return (
    <main className={styles.page}>
      <BackNavigation fallback={moderation
        ? '/moderation'
        : section === 'review' && user?.role === 'author'
          ? '/my-resources/moderation'
          : user?.role === 'author' && resource?.status !== 'archived' ? '/my-resources/list' : '/my-resources/archive'} />
      <h1>{resource?.title ?? 'Карточка ресурса'}</h1>
      {notice?.resourceID === id && <p className="success-message" role="status">{notice.text}</p>}

      {result.state === 'loading' && <p role="status">Загрузка…</p>}
      {result.state === 'error' && <p className={styles.panel} role="alert">
        {result.error instanceof ApiError && result.error.status === 404
          ? 'Карточка не найдена или недоступна.'
          : message(result.error, 'Не удалось загрузить карточку')}
      </p>}

      {resource && <>
        <p className={styles.resourceMeta}>
          <span className={styles.status}>{resourceStatusLabel(resource.status)}</span>
          <span>Редакция {resource.version}</span>
        </p>

        {/* У каждого раздела свой URL. Обратный переход браузера возвращает предыдущий раздел. */}
        <nav className="section-tabs" aria-label="Разделы карточки">
          <NavLink to={base} end>Сведения</NavLink>
          <NavLink to={`${base}/files`}>Файлы и превью</NavLink>
          {canManage && <NavLink to={`${base}/edit`}>Управление</NavLink>}
          {(!moderation || resource.status === 'pending') &&
            <NavLink to={`${base}/review`}>{moderation ? 'Принять решение' : 'Решение модерации'}</NavLink>}
          {user?.role === 'admin' && <Link to={`/admin/resources/${resource.id}/history`}>История модерации</Link>}
          {moderation && resource.published_version !== null && (
            <NavLink to={`${base}/hide`}>Снять с публикации</NavLink>)}
        </nav>

        {section === 'overview' && <div className="stack"><section className={styles.panel}>
          <h2>Описание</h2>
          <p className={styles.resourceDescription}>{resource.description || 'Описание не добавлено.'}</p>
        </section>
          {isAuthor && <AuthorStatistics apiPath={apiPath} />}
        </div>}

        {section === 'files' && (
          <ResourceFilesSection
            key={resource.id}
            resource={resource}
            canEdit={canEdit}
            canPreviewOriginal={user?.role === 'admin'}
            onChanged={reload}
          />
        )}


        {section === 'edit' && (readOnly
          ? <p className={styles.panel}>Карточка доступна для просмотра.</p>
          : <ResourceAuthorActions key={resource.id} resource={resource} onUpdated={() => reload('Карточка сохранена.')}>
              {resource.status === 'draft' && <SubmitResource resourcePath={apiPath} base={base}
                onSubmitted={() => navigate('/my-resources/moderation', { replace: true, state: { submitted: true } })} />}
            </ResourceAuthorActions>)}

        {section === 'review' && (moderation
          ? resource.status === 'pending'
            ? <ResourceReviewForm key={`${id}:${resource.version}`} resource={resource} />
            : <p className={styles.panel}>Карточка сейчас вне очереди модерации.</p>
          : <div className="stack">
              <ResourceReviewResult key={resource.id} resourceId={resource.id} />
              {isAuthor && resource.status === 'rejected' && (
                <p className={styles.panel}>Чтобы отправить новую редакцию, <Link to={`${base}/edit`}>сохрани правки</Link> или <Link to={`${base}/files`}>обнови файлы</Link>.</p>
              )}
            </div>
        )}

        {section === 'hide' && (moderation && resource.published_version !== null
          ? <HideResourceForm
              key={`${id}:${resource.published_version}`}
              resource={resource}
              publishedVersion={resource.published_version}
              onHidden={reload}
            />
          : <p className={styles.panel}>Снять с публикации можно опубликованную карточку.</p>)}
      </>}
    </main>
  )
}

function SubmitResource({ resourcePath, base, onSubmitted }: {
  resourcePath: string
  base: string
  onSubmitted: () => void
}) {
  const files = useLoad<ResourceFile[]>(`${resourcePath}/files`)
  const [sending, setSending] = useState(false)
  const [error, setError] = useState('')
  const activeFiles = files.state === 'ready' ? files.data : []

  // some возвращает true, как только находит подходящий файл.
  const hasOriginal = activeFiles.some((file) => file.kind === 'original')
  const hasCover = activeFiles.some((file) => file.kind === 'image')
  const hasGLBOriginal = activeFiles.some(
    (file) => file.kind === 'original' && file.format === 'glb',
  )
  const hasGLBPreview = activeFiles.some(
    (file) => file.kind === 'preview_3d' && file.format === 'glb',
  )

const canSubmit = files.state === 'ready'
  && hasOriginal
  && hasCover
  && (!hasGLBOriginal || hasGLBPreview)

  async function submit() {
    setSending(true)
    setError('')
    try {
      await request<Resource>(`${resourcePath}/submit`, { method: 'POST' })
      onSubmitted()
    } catch (problem) {
      setError(message(problem, 'Не удалось отправить карточку', 'Карточка изменилась или в ней не хватает файлов. Обновите страницу.'))
    } finally {
      setSending(false)
    }
  }

  return (
    <section className={styles.panel}>
      <h2>Отправка на проверку</h2>
      {canSubmit && <p>Все необходимые файлы загружены. Сохраните изменения и отправьте карточку.</p>}
      {files.state === 'loading' && <p role="status">Проверяем файлы карточки…</p>}
      {files.state === 'error' && (
        <p role="alert">{message(files.error, 'Не удалось проверить файлы карточки.')}</p>
      )}
      {files.state === 'ready' && !canSubmit && (
        <>
          <p>Для отправки на модерацию загрузите недостающие файлы.</p>
          <ul>
            {!hasOriginal && <li>Оригинал</li>}
            {!hasCover && <li>Обложка PNG или JPEG</li>}
            {hasGLBOriginal && !hasGLBPreview && <li>3D-превью GLB</li>}
          </ul>
          <Link to={`${base}/files`}>Перейти к файлам</Link>
        </>
      )}
      {error && <p role="alert">{error}</p>}
      <button className={styles.primary} disabled={!canSubmit || sending} onClick={() => void submit()}>
        {sending ? 'Отправляем…' : 'Отправить на модерацию'}
      </button>
    </section>
  )
}
