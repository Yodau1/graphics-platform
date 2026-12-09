import type { SubmitEvent } from 'react'
import { Link, useSearchParams } from 'react-router'
import { message } from './api'
import { useLoad } from './useLoad'
import type { Category, Resource, Tag } from './resourceTypes'
import { useSession } from './session'
import styles from './AccountPages.module.css'

const PAGE_SIZE = 12

type CatalogResource = Resource & {
  cover_url: string | null
}

export default function CatalogPage() {
  const [params, setParams] = useSearchParams()
  const { session } = useSession()
  const isAuthor = session.state === 'ready' && session.user?.role === 'author'
  const search = params.get('search') ?? ''
  const category = params.get('category_id') ?? ''
  const tag = params.get('tag_id') ?? ''
  const format = params.get('format') ?? ''
  const rawPage = Number(params.get('page') ?? 1)
  const page = Number.isSafeInteger(rawPage) && rawPage > 0 && rawPage <= 1_000_000 ? rawPage : 1
  const hasFilters = Boolean(search || category || tag || format)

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
    setParams(next, { preventScrollReset: true })
  }

  function pageURL(target: number) {
    const next = new URLSearchParams(params)
    if (target === 1) next.delete('page')
    else next.set('page', String(target))
    return next.size ? `/?${next}#catalog-results` : '/#catalog-results'
  }

  return (
    <main className={`${styles.page} catalog-page`}>
      <section className="catalog-hero" aria-labelledby="catalog-title">
        <div className="catalog-hero-content">
          <h1 id="catalog-title">Каталог графических <span>ресурсов</span></h1>
          <p>Изображения и 3D-модели с интерактивным предпросмотром.</p>
          <div className="catalog-hero-actions">
            <a className={styles.primary} href="#catalog-results">Смотреть каталог <span aria-hidden="true">↓</span></a>
            {isAuthor && <Link className={styles.secondary} to="/my-resources/new">Создать карточку</Link>}
          </div>
        </div>
        <div className="catalog-hero-art" aria-hidden="true">
          <div className="catalog-hero-emblem">
            <img src="/site-logo.svg" alt="" width="280" height="280" />
          </div>
        </div>
      </section>

      <section className="catalog-results" id="catalog-results" aria-labelledby="catalog-results-title">
        <h2 id="catalog-results-title">{hasFilters ? 'Результаты поиска' : 'Все ресурсы'}</h2>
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
            {hasFilters && <Link to="/#catalog-results">Сбросить</Link>}
          </div>
        </form>
        {tags.state === 'error' && <p role="alert">Не удалось загрузить список тегов.</p>}
        {categories.state === 'error' && <p role="alert">Не удалось загрузить категории для фильтра.</p>}
        {resources.state === 'loading' && <p role="status">Загружаем каталог…</p>}
        {resources.state === 'error' && <p role="alert">{message(resources.error, 'Не удалось загрузить каталог')}</p>}
        {resources.state === 'ready' && <>
          {resources.data.length === 0 ? (
            <div className="catalog-empty">
              <h3>{hasFilters || page > 1 ? 'Ничего не найдено' : 'Пока нет опубликованных карточек'}</h3>
              {hasFilters && <Link className={styles.secondary} to="/#catalog-results">Сбросить фильтры</Link>}
              {!hasFilters && isAuthor && <Link className={styles.primary} to="/my-resources/new">Создать карточку</Link>}
            </div>
          ) : (
            <ul className="catalog-grid">
              {resources.data.slice(0, PAGE_SIZE).map((resource) => {
                const categoryName = categoryList.find((item) => item.id === resource.category_id)?.name
                return (
                  <li key={resource.id}>
                    <Link className="catalog-card" to={`/catalog/${resource.id}`} state={{ catalogQuery: params.toString() }}>
                      <div className="catalog-card-cover">
                        {resource.cover_url ? (
                          <img src={resource.cover_url} alt="" loading="lazy" decoding="async" />
                        ) : (
                          <span className="catalog-no-cover">Нет обложки</span>
                        )}
                      </div>
                      <div className="catalog-card-info">
                        {categoryName && <span className={styles.status}>{categoryName}</span>}
                        <h3>{resource.title}</h3>
                        {resource.description && <p>{resource.description}</p>}
                      </div>
                      <span className="catalog-card-arrow" aria-hidden="true">↗</span>
                    </Link>
                  </li>
                )
              })}
            </ul>
          )}
          {(page > 1 || resources.data.length > PAGE_SIZE) && (
            <nav className="pagination" aria-label="Страницы каталога">
              {page > 1 && <Link className={styles.secondary} to={pageURL(page - 1)}>Назад</Link>}
              <span>Страница {page}</span>
              {resources.data.length > PAGE_SIZE && <Link className={styles.secondary} to={pageURL(page + 1)}>Далее</Link>}
            </nav>
          )}
        </>}
      </section>
    </main>
  )
}
