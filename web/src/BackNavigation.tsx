import { Link, useNavigate } from 'react-router'

export default function BackNavigation({ fallback = '/' }: { fallback?: string }) {
  const navigate = useNavigate()

  // BrowserRouter записывает индекс 0 при прямом входе и увеличивает его при переходе.
  const index: unknown = window.history.state?.idx
  if (typeof index !== 'number' || index <= 0) {
    return <Link className="back-link" to={fallback} replace>← Назад</Link>
  }

  return <button className="back-link" type="button" onClick={() => void navigate(-1)}>← Назад</button>
}
