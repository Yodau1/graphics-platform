import { lazy, Suspense } from 'react'
import { Link, useLocation, useParams } from 'react-router'
import { ApiError, message } from './api'
import type { Resource } from './resourceTypes'
import { useSession } from './session'
import { useLoad } from './useLoad'
import styles from './AccountPages.module.css'

const ModelPreview = lazy(() => import('./ModelPreview'))

type PublishedResource = Resource & {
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
    <main className={styles.page}>
      <Link to={catalogURL}>← В каталог</Link>
      <h1>{resource?.title ?? 'Карточка ресурса'}</h1>
      {result.state === 'loading' && <p role="status">Загружаем карточку…</p>}
      {result.state === 'error' && <p role="alert">
        {result.error instanceof ApiError && result.error.status === 404
          ? 'Опубликованная карточка не найдена.'
          : message(result.error, 'Не удалось загрузить карточку')}
      </p>}
      {resource && <div className="stack">
        {session.state === 'ready' && session.user?.role === 'admin' && (
          <div><Link className={styles.secondary} to={`/moderation/${resource.id}/hide`}>Снять с публикации</Link></div>
        )}
        <section className={styles.panel}>
          <h2>Описание</h2>
          <p className={styles.resourceDescription}>{resource.description || 'Описание не добавлено.'}</p>
        </section>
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
      </div>}
    </main>
  )
}
