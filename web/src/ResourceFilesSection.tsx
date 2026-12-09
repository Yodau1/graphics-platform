import { lazy, Suspense, useState, type SubmitEvent } from 'react'
import { message, request } from './api'
import { useLoad } from './useLoad'
import type { FileKind, Resource, ResourceFile } from './resourceTypes'
import styles from './AccountPages.module.css'

const ModelPreview = lazy(() => import('./ModelPreview'))
const kinds: Record<FileKind, { label: string; accept: string; formats: string }> = {
  original: { label: 'Оригинал', accept: '.png,.jpg,.jpeg,.glb', formats: 'PNG, JPEG или GLB' },
  image: { label: 'Обложка', accept: '.png,.jpg,.jpeg', formats: 'PNG или JPEG' },
  preview_3d: { label: '3D-превью', accept: '.glb', formats: 'GLB' },
}
const fileLimits: Record<FileKind, number> = {
  original: 5,
  image: 1,
  preview_3d: 1,
}

export default function ResourceFilesSection({ resource, canEdit, canPreviewOriginal, onChanged }: {
  resource: Resource
  canEdit: boolean
  canPreviewOriginal: boolean
  onChanged: (notice: string) => void
}) {
  const base = `/resources/${encodeURIComponent(resource.id)}`
  const result = useLoad<ResourceFile[]>(`${base}/files`, resource.version)
  const [kind, setKind] = useState<FileKind>('original')
  const [replacing, setReplacing] = useState<string | null>(null)
  const [previewingOriginalID, setPreviewingOriginalID] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  async function changeFile(method: 'POST' | 'PUT' | 'DELETE', fileID?: string, body?: FormData) {
    const path = fileID ? `${base}/files/${encodeURIComponent(fileID)}` : `${base}/files`
    setBusy(true)
    setError('')
    try {
      // Fetch сам добавляет границу multipart. PUT передаёт только file, POST ещё и kind.
      await request<ResourceFile | void>(path, { method, body })
      setReplacing(null)
      const notice = {
        POST: 'Файл загружен.',
        PUT: 'Файл заменён.',
        DELETE: 'Файл удалён из карточки.',
      }[method]
      onChanged(notice)
    } catch (problem) {
      setError(message(problem, 'Не удалось сохранить изменения файла',
        'Файл уже существует или состояние карточки изменилось. Обновите страницу.'))
    } finally {
      setBusy(false)
    }
  }

  function sendFile(event: SubmitEvent<HTMLFormElement>, fileID?: string) {
    event.preventDefault()
    const body = new FormData(event.currentTarget)
    const file = body.get('file')
    if (!(file instanceof File) || file.size === 0 || file.size > 10 * 1024 * 1024) {
      setError('Выберите файл размером до 10 МиБ.')
      return
    }
    void changeFile(fileID ? 'PUT' : 'POST', fileID, body)
  }

  if (result.state === 'loading') return <p role="status">Загружаем файлы…</p>
  if (result.state === 'error') return <p role="alert">{message(result.error, 'Не удалось загрузить файлы')}</p>

  // Считаем файлы выбранного назначения из загруженного списка.
  const activeCount = result.data.filter((file) => file.kind === kind).length
  const limitReached = activeCount >= fileLimits[kind]

  return (
    <section className="stack">
      <h2>Файлы и предпросмотр</h2>
      {error && <p className={styles.panel} role="alert">{error}</p>}
      {result.data.length === 0 && <p className={styles.panel}>Файлы ещё не загружены.</p>}
      <ul className="file-grid">
        {result.data.map((file) => {
          // При замене ID сохраняется, а версия карточки меняется. URL превью тоже обновится.
          const preview = `/api/v1${base}/previews/${encodeURIComponent(file.id)}?v=${resource.version}`
          const showOriginal = canPreviewOriginal
            && file.kind === 'original'
            && previewingOriginalID === file.id
          const showImage = file.kind === 'image'
            || (showOriginal && (file.format === 'png' || file.format === 'jpeg'))
          const showModel = file.kind === 'preview_3d'
            || (showOriginal && file.format === 'glb')
          return (
            <li className={styles.panel} key={file.id}>
              <h3>{kinds[file.kind].label}</h3>
              <p>{file.original_name} · {file.format.toUpperCase()} · {Math.ceil(file.size_bytes / 1024)} КиБ</p>
              {file.kind === 'original' && (
                <div className={styles.accountActions}>
                  {canPreviewOriginal && (
                    <button
                      type="button"
                      className={styles.secondary}
                      aria-expanded={showOriginal}
                      onClick={() => setPreviewingOriginalID(showOriginal ? null : file.id)}
                    >
                      {showOriginal ? 'Закрыть просмотр' : 'Открыть оригинал'}
                    </button>
                  )}
                  <a
                    className={styles.secondary}
                    href={`/api/v1${base}/files/${encodeURIComponent(file.id)}/download`}
                  >
                    Скачать оригинал
                  </a>
                </div>
              )}
              {showImage && (
                <img className={styles.publicCover} src={preview} alt={file.original_name} />
              )}
              {showModel && (
                <Suspense fallback={<p role="status">Подключаем 3D-просмотр…</p>}>
                  <ModelPreview src={preview} alt={file.original_name} />
                </Suspense>
              )}
              {canEdit && <div className={styles.accountActions}>
                <button className={styles.secondary} type="button" disabled={busy}
                  onClick={() => setReplacing(replacing === file.id ? null : file.id)}>
                  {replacing === file.id ? 'Отмена' : 'Заменить'}
                </button>
                <button className={styles.danger} type="button" disabled={busy} onClick={() => {
                  if (window.confirm(`Удалить файл «${file.original_name}»?`)) void changeFile('DELETE', file.id)
                }}>Удалить</button>
              </div>}
              {canEdit && replacing === file.id && <form className={`${styles.form} inline-form`}
                onSubmit={(event) => sendFile(event, file.id)}>
                <label>Новый файл для «{kinds[file.kind].label}»
                  <input type="file" name="file" accept={kinds[file.kind].accept} required />
                </label>
                <button className={styles.primary} type="submit" disabled={busy}>Сохранить замену</button>
              </form>}
            </li>
          )
        })}
      </ul>

      {canEdit && <form className={styles.form} onSubmit={(event) => sendFile(event)}>
        <h3>Загрузить файл</h3>
        <label>Назначение
          <select name="kind" value={kind} onChange={(event) => setKind(event.target.value as FileKind)}>
            {Object.entries(kinds).map(([value, details]) => (
              <option key={value} value={value}>
                {details.label}
              </option>
            ))}
          </select>
        </label>
        <label>Файл<input key={kind} type="file" name="file" accept={kinds[kind].accept} required /></label>
        <p className={styles.message}>{kinds[kind].formats}, до 10 МиБ.</p>
        {limitReached && (
          <p className={styles.message}>
            Достигнут лимит для этого назначения. Можно заменить или удалить существующий файл.
          </p>
        )}
        <button className={styles.primary} type="submit" disabled={busy || limitReached}>
          Загрузить
        </button>
      </form>}
    </section>
  )
}
