import BackNavigation from './BackNavigation'
import { useEffect, useState, type SubmitEvent } from 'react'
import { useNavigate } from 'react-router'
import TagPicker from './TagPicker'
import type { Resource } from './resourceTypes'
import styles from './CreateResourcePage.module.css'

// Для выпадающего списка из ответа Go нужны ID и название категории.
type Category = { id: string; name: string }

export default function CreateResourcePage() {
  const navigate = useNavigate()
  const [categories, setCategories] = useState<Category[] | null>(null)
  const [categoriesFailed, setCategoriesFailed] = useState(false)
  const [error, setError] = useState('')
  const [pending, setPending] = useState(false)

  // Загружаем категории при открытии страницы.
  useEffect(() => {
    const controller = new AbortController()

    fetch('/api/v1/categories', { signal: controller.signal })
      .then((response) => {
        if (!response.ok) throw new Error(`HTTP ${response.status}`)
        return response.json()
      })
      .then(setCategories)
      .catch(() => {
        if (!controller.signal.aborted) setCategoriesFailed(true)
      })

    return () => controller.abort() // Отменяем запрос, если пользователь ушёл.
  }, [])

  async function createResource(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault() // Форма отправляется через fetch без перезагрузки страницы.

    // FormData читает поля по атрибутам name. Получаем title, category_id и description.
    const data = new FormData(event.currentTarget)
    const fields = {
      title: String(data.get('title') ?? ''),
      category_id: String(data.get('category_id') ?? ''),
      description: String(data.get('description') ?? ''),
      tag_ids: data.getAll('tag_ids').map(String),
    }
    setError('')
    setPending(true)

    try {
      // Vite передаст запрос в Go, а браузер приложит cookie сессии.
      const response = await fetch('/api/v1/resources', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(fields),
      })

      if (response.status === 401) {
        navigate('/login', { replace: true }) // Сессии нет или она истекла.
        return
      }

      if (response.status === 403) {
        setError('Создавать карточки может только автор.')
        return
      }

      if (!response.ok) {
        setError('Не удалось создать карточку.')
        return
      }

      // Сервер возвращает ID созданного черновика. Открываем его карточку.
      const resource: Resource = await response.json()
      navigate(`/my-resources/${resource.id}/edit`, { replace: true })
    } catch {
      setError('Не удалось связаться с сервером.')
    } finally {
      setPending(false)
    }
  }

  const hasCategories = (categories?.length ?? 0) > 0

  return (
    <main className={styles.page}>
      <BackNavigation fallback="/my-resources/list" />
      <h1>Новая карточка</h1>
      <p className="page-intro">Сначала сохраните черновик. Затем добавьте файлы и отправьте карточку на модерацию.</p>

      <form className={styles.form} onSubmit={createResource}>
        <label>
          Название
          <input name="title" required maxLength={100} />
        </label>

        <label>
          Категория
          <select name="category_id" defaultValue="" required disabled={!hasCategories}>
            <option value="" disabled>Выбери категорию</option>
            {categories?.map((category) => (
              <option key={category.id} value={category.id}>{category.name}</option>
            ))}
          </select>
        </label>

        {categoriesFailed && <p role="alert">Не удалось загрузить категории.</p>}
        {!categoriesFailed && categories === null && <p role="status">Загружаем категории…</p>}
        {categories?.length === 0 && <p>Добавить категорию может администратор.</p>}

        <label>
          Описание
          <textarea name="description" rows={4} />
        </label>

        <TagPicker />

        {error && <p className={styles.error} role="alert">{error}</p>}

        <button type="submit" disabled={!hasCategories || pending}>
          {pending ? 'Сохраняем…' : 'Создать черновик'}
        </button>
      </form>
    </main>
  )
}