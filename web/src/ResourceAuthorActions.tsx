import { useEffect, useState, type ReactNode, type SubmitEvent } from 'react'
import { useNavigate } from 'react-router'
import TagPicker from './TagPicker'
import type { Resource } from './resourceTypes'
import styles from './AccountPages.module.css'

type Category = { id: string; name: string }

// Pick оставляет редактируемые поля, Partial делает каждое из них необязательным.
type ResourcePatch = Partial<Pick<Resource, 'title' | 'description' | 'category_id' | 'tag_ids'>>

type Props = {
  resource: Resource
  onUpdated: (resource: Resource) => void
  children?: ReactNode
}

export default function ResourceAuthorActions({ resource, onUpdated, children }: Props) {
  const navigate = useNavigate()
  const canEdit = ['draft', 'rejected', 'published', 'hidden'].includes(resource.status)

  const [categories, setCategories] = useState<Category[] | null>(null)
  const [categoriesError, setCategoriesError] = useState(false)
  const [pending, setPending] = useState<'PATCH' | 'DELETE' | null>(null)
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')

  // Категории нужны только тогда, когда карточку можно редактировать.
  useEffect(() => {
    if (!canEdit) return
    const controller = new AbortController()

    fetch('/api/v1/categories', { signal: controller.signal })
      .then((response) => {
        if (!response.ok) throw new Error(`HTTP ${response.status}`)
        return response.json()
      })
      .then(setCategories)
      .catch(() => {
        if (!controller.signal.aborted) setCategoriesError(true)
      })

    return () => controller.abort()
  }, [canEdit])

  async function changeResource(method: 'PATCH' | 'DELETE', patch?: ResourcePatch) {
    setError('')
    setMessage('')
    setPending(method)

    try {
      const response = await fetch(`/api/v1/resources/${encodeURIComponent(resource.id)}`, {
        method,
        // PATCH отправляет JSON с правками. Для DELETE достаточно ID в адресе.
        ...(patch && {
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(patch),
        }),
      })

      if (response.status === 401) {
        navigate('/login', { replace: true })
        return
      }

      if (response.status === 409) {
        setError('Обнови страницу и проверь статус карточки и выбранную категорию.')
        return
      }

      if (!response.ok) {
        setError(`Не удалось выполнить действие.`)
        return
      }

      if (method === 'DELETE') {
        // Архивирование возвращает 204 с пустым телом.
        navigate('/my-resources/archive', { replace: true })
        return
      }

      // PATCH возвращает карточку с актуальными версией и статусом.
      const updated: Resource = await response.json()
      onUpdated(updated)
      setMessage('Карточка сохранена.')
    } catch {
      setError('Не удалось связаться с сервером.')
    } finally {
      setPending(null)
    }
  }

  function saveResource(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()

    const fields = new FormData(event.currentTarget)
    const title = String(fields.get('title') ?? '').trim()
    const description = String(fields.get('description') ?? '')
    const categoryId = String(fields.get('category_id') ?? '')

    // Сравниваем значения формы с карточкой, которую показали автору.
    const patch: ResourcePatch = {}
    if (title !== resource.title) patch.title = title
    if (description !== resource.description) patch.description = description
    if (categoryId !== resource.category_id) patch.category_id = categoryId
    if (fields.has('tags_ready')) {
      const tagIDs = fields.getAll('tag_ids').map(String).sort()
      const currentTagIDs = [...(resource.tag_ids ?? [])].sort()
      if (tagIDs.join(',') !== currentTagIDs.join(',')) patch.tag_ids = tagIDs
    }

    if (Object.keys(patch).length === 0) {
      setError('')
      setMessage('Изменений нет.')
      return
    }

    void changeResource('PATCH', patch)
  }

  return (
    <section className={styles.filesSection} aria-labelledby="author-actions-heading">
      <h2 id="author-actions-heading">Управление карточкой</h2>
      {!canEdit && <p className={styles.panel}>Изменить сведения можно после завершения проверки.</p>}

      {canEdit && categoriesError && <p role="alert">Не удалось загрузить категории.</p>}
      {canEdit && !categoriesError && categories === null && (
        <p role="status">Загружаем категории…</p>
      )}
      {canEdit && categories?.length === 0 && <p>Категорий пока нет.</p>}

      {canEdit && categories && categories.length > 0 && (
        <form className={styles.form} onSubmit={saveResource} key={resource.version}>
          <label>
            Название
            <input name="title" defaultValue={resource.title} required maxLength={100} />
          </label>

          <label>
            Категория
            <select name="category_id" defaultValue={resource.category_id} required>
              {categories.map((category) => (
                <option key={category.id} value={category.id}>{category.name}</option>
              ))}
            </select>
          </label>

          <label>
            Описание
            <textarea name="description" defaultValue={resource.description} rows={4} />
          </label>

          <TagPicker selected={resource.tag_ids} />

          <button className={styles.primary} type="submit" disabled={pending !== null}>
            {pending === 'PATCH' ? 'Сохраняем…' : 'Сохранить изменения'}
          </button>
        </form>
      )}

      {error && <p role="alert">{error}</p>}
      {message && <p role="status">{message}</p>}

      {children}

      <div>
        <button
          className={styles.danger}
          type="button"
          disabled={pending !== null}
          onClick={() => {
            if (window.confirm('Отправить карточку в архив?')) void changeResource('DELETE')
          }}
        >
          {pending === 'DELETE' ? 'Архивируем…' : 'Архивировать'}
        </button>
      </div>
    </section>
  )
}