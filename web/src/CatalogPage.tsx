import type { SubmitEvent } from 'react'
import { Link, useSearchParams } from 'react-router'
import { message } from './api'
import { useLoad } from './useLoad'
import type { Category, Resource, Tag } from './resourceTypes'
import styles from './AccountPages.module.css'

const PAGE_SIZE = 12

type CatalogResource = Resource & {
  cover_url: string | null
}

export default function CatalogPage() {
  const [params, setParams] = useSearchParams()
  const search = params.get('search') ?? ''
  const category = params.get('category_id') ?? ''
  const tag = params.get('tag_id') ?? ''
  const format = params.get('format') ?? ''
  const rawPage = Number(params.get('page') ?? 1)
  const page = Number.isSafeInteger(rawPage) && rawPage > 0 && rawPage <= 1_000_000 ? rawPage : 1

  // API возвращает массив без общего числа записей. Запрашиваем одну лишнюю карточку.
  const query = new URLSearchParams({
    limit: String(PAGE_SIZE + 1),
    offset: String((page - 1) * PAGE_SIZE),
  })
  if (search) query.set('search', search)
  if (category) query.set('category_id', category)
  if (tag) query.set('tag_id', tag)
  if (format) query.set('format', format)

  const categories = useLoad<Category[]>('/categories')
  const resources = useLoad<CatalogResource[]>(`/catalog/resources?${query}`)
  const tags = useLoad<Tag[]>('/tags')
  const tagList = tags.state === 'ready' ? tags.data : []
  const categoryList = categories.state === 'ready' ? categories.data : []

  function applyFilters(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    const fields = new FormData(event.currentTarget)
    const next = new URLSearchParams()
    const title = String(fields.get('search') ?? '').trim()
    const categoryID = String(fields.get('category_id') ?? '')
    if (title) next.set('search', title)
    if (categoryID) next.set('category_id', categoryID)
    const tagID = String(fields.get('tag_id') ?? '')
    const fileFormat = String(fields.get('format') ?? '')
    if (tagID) next.set('tag_id', tagID)
    if (fileFormat) next.set('format', fileFormat)
    // При новых фильтрах начинаем с первой страницы.
    setParams(next)
  }

  function pageURL(target: number) {
    const next = new URLSearchParams(params)
    if (target === 1) next.delete('page')
    else next.set('page', String(target))
    return next.size ? `/?${next}` : '/'
  }

  return (
    <main className={styles.page}>
      <h1>Каталог ресурсов</h1>
      <form key={JSON.stringify([search, category, tag, format])} className={`${styles.form} catalog-filters`} onSubmit={applyFilters}>
        <label>Название<input name="search" defaultValue={search} placeholder="Поиск по названию" /></label>
        <label>Категория
          <select name="category_id" defaultValue={category}>
            <option value="">Все категории</option>
            {category && !categoryList.some((item) => item.id === category) &&
              <option value={category}>Выбранная категория</option>}
            {categoryList.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
          </select>
        </label>
        <label>Тег
          <select name="tag_id" defaultValue={tag}>
            <option value="">Все теги</option>
            {tag && !tagList.some((item) => item.id === tag) && <option value={tag}>Выбранный тег</option>}
            {tagList.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
          </select>
        </label>
        <label>Формат
          <select name="format" defaultValue={format}>
            <option value="">Все форматы</option>
            <option value="png">PNG</option>
            <option value="jpeg">JPEG</option>
            <option value="glb">GLB</option>
          </select>
        </label>
        <div className="filter-actions">
          <button className={styles.primary} type="submit">Найти</button>
          {(search || category || tag || format) && <Link to="/">Сбросить</Link>}
        </div>
      </form>
      {tags.state === 'error' && <p role="alert">Не удалось загрузить список тегов.</p>}
      {categories.state === 'error' && <p role="alert">Не удалось загрузить категории для фильтра.</p>}
      {resources.state === 'loading' && <p role="status">Загружаем каталог…</p>}
      {resources.state === 'error' && <p role="alert">{message(resources.error, 'Не удалось загрузить каталог')}</p>}
      {resources.state === 'ready' && <>
        {resources.data.length === 0 &&
          <p className={styles.panel}>{search || category || tag || format || page > 1 ? 'На этой странице ничего не найдено.' : 'Опубликованных карточек пока нет.'}</p>}
        <ul className="catalog-grid">
          {resources.data.slice(0, PAGE_SIZE).map((resource) => {
            const categoryName = categoryList.find((item) => item.id === resource.category_id)?.name
            return <li className={styles.panel} key={resource.id}>
            <div className="catalog-card-cover">
              {resource.cover_url ? (
                <img src={resource.cover_url} alt="" loading="lazy" />
              ) : (
                <span>Нет обложки</span>
              )}
            </div>
              {categoryName && <span className={styles.status}>{categoryName}</span>}
              <h2><Link to={`/catalog/${resource.id}`} state={{ catalogQuery: params.toString() }}>{resource.title}</Link></h2>
              {resource.description && <p>{resource.description}</p>}
            </li>
          })}
        </ul>
        {(page > 1 || resources.data.length > PAGE_SIZE) && (
          <nav className="pagination" aria-label="Страницы каталога">
            {page > 1 && <Link className={styles.secondary} to={pageURL(page - 1)}>Назад</Link>}
            <span>Страница {page}</span>
            {resources.data.length > PAGE_SIZE && <Link className={styles.secondary} to={pageURL(page + 1)}>Далее</Link>}
          </nav>
        )}
      </>}
    </main>
  )
}
