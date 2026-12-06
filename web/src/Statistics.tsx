import type { ReactNode } from 'react'
import { message } from './api'
import { useLoad } from './useLoad'
import styles from './AccountPages.module.css'

type Counters = { views: number; downloads: number; favorites: number }

export type PlatformStatistics = Counters & {
  resources_total: number
  resources_published: number
}

type ResourceStatistics = Counters & {
  rating_average: number | null
  rating_count: number
}

const numberFormat = new Intl.NumberFormat('ru-RU', { maximumFractionDigits: 2 })

export function ratingLabel(average: number | null): string {
  return average === null ? 'Нет оценок' : `★ ${numberFormat.format(average)} из 5`
}

function counters(statistics: Counters): [string, number][] {
  return [
    ['Просмотры', statistics.views],
    ['Скачивания', statistics.downloads],
    ['В избранном', statistics.favorites],
  ]
}

export function StatisticsTiles({ entries }: { entries: [string, ReactNode][] }) {
  return <dl className="stat-grid">
    {entries.map(([label, value]) => <div key={label}>
      <dt>{label}</dt>
      <dd>{typeof value === 'number' ? numberFormat.format(value) : value}</dd>
    </div>)}
  </dl>
}

export function AuthorStatistics({ apiPath }: { apiPath: string }) {
  const result = useLoad<ResourceStatistics>(`${apiPath}/statistics`)
  return <section className={styles.panel}>
    <h2>Статистика карточки</h2>
    {result.state === 'loading' && <p role="status">Загружаем статистику…</p>}
    {result.state === 'error' && <p role="alert">{message(result.error, 'Не удалось загрузить статистику')}</p>}
    {result.state === 'ready' && <StatisticsTiles entries={[
      ...counters(result.data),
      ['Рейтинг', ratingLabel(result.data.rating_average)],
      ['Оценки', result.data.rating_count],
    ]} />}
  </section>
}

export function PlatformStatisticsPanel() {
  const result = useLoad<PlatformStatistics>('/admin/statistics')
  return <section className={styles.panel}>
    <h2>Статистика платформы</h2>
    {result.state === 'loading' && <p role="status">Загружаем статистику…</p>}
    {result.state === 'error' && <p role="alert">{message(result.error, 'Не удалось загрузить статистику')}</p>}
    {result.state === 'ready' && <StatisticsTiles entries={[
      ['Карточек всего', result.data.resources_total],
      ['Опубликовано', result.data.resources_published],
      ...counters(result.data),
    ]} />}
  </section>
}
