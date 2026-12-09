import BackNavigation from './BackNavigation'
import type { SubmitEvent } from 'react'
import { useNavigate } from 'react-router'
import { AdminNavigation } from './AdminCategoriesPage'
import { PlatformStatisticsPanel } from './Statistics'
import styles from './AccountPages.module.css'

export default function AdminStatisticsPage() {
  const navigate = useNavigate()

  function openHistory(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    const id = String(new FormData(event.currentTarget).get('resource_id') ?? '').trim()
    if (id) navigate(`/admin/resources/${encodeURIComponent(id)}/history`)
  }

  return <main className={styles.page}>
    <BackNavigation fallback="/my-resources" />
    <h1>Статистика</h1>
    <AdminNavigation />
    <div className="stack">
      <PlatformStatisticsPanel />
      <form className={styles.form} onSubmit={openHistory}>
        <h2>История модерации карточки</h2>
        <label>ID карточки<input name="resource_id" required /></label>
        <button type="submit" className={styles.primary}>Открыть историю</button>
      </form>
    </div>
  </main>
}
