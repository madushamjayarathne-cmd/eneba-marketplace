import type { ReactNode } from 'react'
import { Navigate, useLocation } from 'react-router'
import { useCurrentUser } from '../../api/queries'
import { StatePanel } from '../ui/StatePanel'

// Unauthenticated users are sent to login and returned to this exact path afterwards.
export function RequireAuth({ children }: { children: ReactNode }) {
  const location = useLocation()
  const me = useCurrentUser()

  if (me.isPending) {
    return <StatePanel variant="loading" title="Checking your session…" />
  }

  if (me.isError) {
    return (
      <StatePanel variant="error" title="We could not check your session." onRetry={() => void me.refetch()} />
    )
  }

  if (!me.data) {
    const next = `${location.pathname}${location.search}`
    return <Navigate to={`/login?${new URLSearchParams({ next })}`} replace />
  }

  return <>{children}</>
}
