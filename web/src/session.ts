import { createContext, useContext } from 'react'
import type { User } from './resourceTypes'

export type Session =
  | { state: 'loading' }
  | { state: 'ready'; user: User | null }
  | { state: 'error'; message: string }

type SessionContextValue = {
  session: Session
  setUser: (user: User | null) => void
  reloadSession: () => void
}

export const SessionContext = createContext<SessionContextValue | null>(null)

export function useSession(): SessionContextValue {
  const value = useContext(SessionContext)
  if (!value) throw new Error('SessionContext отсутствует')
  return value
}
