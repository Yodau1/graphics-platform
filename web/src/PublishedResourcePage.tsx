import BackNavigation from './BackNavigation'
import { lazy, Suspense, useState} from 'react'
import { Link, useLocation, useParams } from 'react-router'
import { ApiError, message, request } from './api'
import type { FavoriteResource, Resource } from './resourceTypes'
import { useSession } from './session'
import { useLoad } from './useLoad'
import { ratingLabel } from './Statistics'
import styles from './AccountPages.module.css'
import ResourceRatingForm from './ResourceRatingForm'

const ModelPreview = lazy(() => import('./ModelPreview'))

type Original = { id: string; original_name: string; format: string; size_bytes: number }

type PublishedResource = Resource & {
  author_name: string
  category_name: string
  tags: string[]
  rating_average: number | null
  rating_count: number
  originals: Original[]
  previews: { id: string; kind: 'image' | 'preview_3d'; url: string }[]
}

export default function PublishedResourcePage() {
  const { id = '' } = useParams()
  const location = useLocation()
  const { session } = useSession()
  const result = useLoad<PublishedResource>(`/catalog/resources/${encodeURIComponent(id)}`)
  const resource = result.state === 'ready' ? result.data : null
  const query: unknown = location.state?.catalogQuery
  const catalogURL = typeof query === 'string' && query ? `/?${query}` : '/'

  return (
    <main className={`${styles.page} published-page`}>
      <BackNavigation fallback={catalogURL} />
      <div className="published-heading">
        {resource && <span className={styles.status}>{resource.category_name}</span>}
        <h1>{resource?.title ?? 'Карточка ресурса'}</h1>
      </div>
      {result.state === 'loading' && <p role="status">Загружаем карточку…</p>}
      {result.state === 'error' && <p role="alert">
        {result.error instanceof ApiError && result.error.status === 404
          ? 'Опубликованная карточка не найдена.'
          : message(result.error, 'Не удалось загрузить карточку')}
      </p>}
      {resource && <div className="published-grid">
        <div className="stack">
          <section className={styles.panel}>
            <h2>Предпросмотр</h2>
            {resource.previews.length === 0 && <p>Для этой карточки ещё нет превью.</p>}
            <div className="preview-grid">
              {resource.previews.map((preview) => preview.kind === 'preview_3d'
                ? <Suspense key={preview.id} fallback={<p role="status">Подключаем 3D-просмотр…</p>}>
                    <ModelPreview src={preview.url} alt={`3D-модель «${resource.title}»`} />
                  </Suspense>
                : <img key={preview.id} className={styles.publicCover} src={preview.url}
                    alt={`Обложка «${resource.title}»`} loading="lazy" />)}
            </div>
          </section>
          <section className={styles.panel}>
            <h2>Описание</h2>
            <p className={styles.resourceDescription}>{resource.description || 'Описание не добавлено.'}</p>
          </section>
        </div>

        <aside className="stack" aria-label="Информация о ресурсе">
          <section className={styles.panel}>
            <h2>О ресурсе</h2>
            <dl className="profile-fields">
              <dt>Автор</dt><dd>{resource.author_name}</dd>
              <dt>Категория</dt><dd>{resource.category_name}</dd>
              <dt>Рейтинг</dt><dd>{ratingLabel(resource.rating_average)} · {resource.rating_count} оценок</dd>
            </dl>
            {resource.tags.length > 0 && <ul className="tag-list" aria-label="Теги">
              {resource.tags.map((tag) => <li className={styles.status} key={tag}>{tag}</li>)}
            </ul>}
            {session.state === 'ready' && session.user?.role === 'admin' && (
              <div className={styles.accountActions}>
                <Link to={`/admin/resources/${resource.id}/history`}>История модерации</Link>
                <Link to={`/moderation/${resource.id}/hide`}>Снять с публикации</Link>
              </div>
            )}
          </section>
          {session.state === 'ready' && (session.user
            ? <ResourceActions key={`${session.user.id}:${resource.id}`} resource={resource} canRate={session.user.id !== resource.author_id}/>
            : <GuestActions resource={resource} />)}
        </aside>
      </div>}
    </main>
  )
}

function GuestActions({ resource }: { resource: PublishedResource }) {
  const location = useLocation()
  return <section className={styles.panel}>
    <h2>Оригиналы</h2>
    <ul className="original-list">
      {resource.originals.map((file) => <li key={file.id}>{file.original_name} · {file.format.toUpperCase()}</li>)}
    </ul>
    <Link to="/login" state={{ from: location.pathname + location.search }}>
      Войти, чтобы скачать, оценить или добавить в избранное
    </Link>
  </section>
}

function ResourceActions({ resource, canRate }: {
  resource: PublishedResource
  canRate: boolean}) {
  const [favoriteRevision, setFavoriteRevision] = useState(0)
  const favorites = useLoad<FavoriteResource[]>('/users/me/favorites', favoriteRevision)
  const [favoriteBusy, setFavoriteBusy] = useState(false)
  const [favoriteError, setFavoriteError] = useState('')
  const [downloadBusy, setDownloadBusy] = useState<string | null>(null)
  const [downloadError, setDownloadError] = useState('')
  const base = `/catalog/resources/${encodeURIComponent(resource.id)}`
  const favorite = favorites.state === 'ready' && favorites.data.some((item) => item.id === resource.id)

  async function toggleFavorite() {
    setFavoriteBusy(true)
    setFavoriteError('')
    try {
      await request<Resource | void>(`/users/me/favorites/${encodeURIComponent(resource.id)}`, {
        method: favorite ? 'DELETE' : 'POST',
      })
      setFavoriteRevision((revision) => revision + 1)
    } catch (problem) {
      setFavoriteError(message(problem, 'Не удалось обновить избранное'))
    } finally {
      setFavoriteBusy(false)
    }
  }

  async function download(file: Original) {
    setDownloadBusy(file.id)
    setDownloadError('')
    try {
      // Для бинарного ответа читаем blob. Обычный request ожидает JSON.
      const response = await fetch(`/api/v1${base}/files/${encodeURIComponent(file.id)}/download`)
      if (!response.ok) throw new ApiError(response.status)
      const url = URL.createObjectURL(await response.blob())
      const link = document.createElement('a')
      link.href = url
      // Сервер мог выдать файл с новым именем после замены оригинала.
      link.download = attachmentName(response.headers.get('Content-Disposition'), file.original_name)
      document.body.append(link)
      link.click()
      link.remove()
      window.setTimeout(() => URL.revokeObjectURL(url), 1000)
    } catch (problem) {
      setDownloadError(message(problem, 'Не удалось скачать оригинал'))
    } finally {
      setDownloadBusy(null)
    }
  }

  return <>
    <section className={styles.panel}>
      <h2>Оригиналы</h2>
      {resource.originals.length === 0 && <p>Доступных оригиналов нет.</p>}
      <ul className="original-list">
        {resource.originals.map((file) => <li key={file.id}>
          <div className="resource-list-title">
            <strong>{file.original_name}</strong>
            <span>{file.format.toUpperCase()} · {Math.ceil(file.size_bytes / 1024)} КиБ</span>
          </div>
          <button type="button" className={styles.primary} disabled={downloadBusy !== null}
            onClick={() => void download(file)}>
            {downloadBusy === file.id ? 'Загрузка…' : 'Скачать'}
          </button>
        </li>)}
      </ul>
      {downloadError && <p role="alert">{downloadError}</p>}
      <Link to="/my-resources/downloads">История скачиваний</Link>
    </section>
    <section className={styles.panel}>
      <h2>{canRate ? 'Избранное и оценка' : 'Избранное'}</h2>
      {favorites.state === 'error' && <p role="alert">{message(favorites.error, 'Не удалось загрузить избранное')}</p>}
      {favoriteError && <p role="alert">{favoriteError}</p>}
      <button type="button" className={styles.secondary} disabled={favoriteBusy || favorites.state !== 'ready'}
        onClick={() => void toggleFavorite()}>
        {favorites.state === 'loading' ? 'Проверяем избранное…' : favorite ? 'Убрать из избранного' : 'Добавить в избранное'}
      </button>
      {canRate && <ResourceRatingForm path={`${base}/rating`} />}
    </section>
  </>
}

function attachmentName(disposition: string | null, fallback: string): string {
  const encoded = disposition?.match(/filename\*=utf-8''([^;]+)/i)?.[1]
  if (encoded) {
    try {
      return decodeURIComponent(encoded)
    } catch {
      return fallback
    }
  }

  const quoted = disposition?.match(/filename="((?:\\.|[^"\\])*)"/i)?.[1]
  const token = disposition?.match(/filename=([^;\s]+)/i)?.[1]
  return quoted?.replace(/\\(.)/g, '$1') || token || fallback
}
