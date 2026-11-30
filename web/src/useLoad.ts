import { useEffect, useState } from 'react'
import { request } from './api'

type Result<T> =
  | { state: 'loading' }
  | { state: 'ready'; data: T }
  | { state: 'error'; error: unknown }

// При смене URL или номера загрузки сразу скрываем результат предыдущего запроса.
export function useLoad<T>(path: string, revision = 0): Result<T> {
  const [result, setResult] = useState<{ path: string; revision: number; result: Result<T> }>()

  useEffect(() => {
    const controller = new AbortController()
    request<T>(path, { signal: controller.signal }).then(
      (data) => {
        if (!controller.signal.aborted) setResult({ path, revision, result: { state: 'ready', data } })
      },
      (error: unknown) => {
        if (!controller.signal.aborted) setResult({ path, revision, result: { state: 'error', error } })
      },
    )
    return () => controller.abort()
  }, [path, revision])

  return result?.path === path && result.revision === revision
    ? result.result
    : { state: 'loading' }
}
