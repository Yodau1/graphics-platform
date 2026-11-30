export class ApiError extends Error {
  readonly status: number

  constructor(status: number) {
    super(`HTTP ${status}`)
    this.status = status
  }
}

// Относительный URL сохраняет один origin. Браузер сам отправляет cookie сессии.
export async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const response = await fetch(`/api/v1${path}`, options)
  if (!response.ok) throw new ApiError(response.status)

  // Ответы DELETE и logout могут иметь статус 204 и пустое тело.
  if (response.status === 204) return undefined as T
  return response.json()
}

export function json(method: string, body: object): RequestInit {
  return {
    method,
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  }
}

export function message(error: unknown, fallback: string, conflict?: string): string {
  if (error instanceof ApiError) {
    if (error.status === 401) return 'Сессия закончилась. Войдите снова.'
    if (error.status === 403) return 'Для этого действия недостаточно прав.'
    if (error.status === 409 && conflict) return conflict
    return `${fallback} (${error.message}).`
  }
  return fallback
}
