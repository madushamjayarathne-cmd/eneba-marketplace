import type { ReactNode } from 'react'
import { IconAlertTriangle, IconInbox } from '@tabler/icons-react'
import { Button } from './Button'

interface StatePanelProps {
  variant: 'loading' | 'empty' | 'error'
  title: string
  description?: string
  onRetry?: () => void
  action?: ReactNode
}

// Error panels use role="alert" so screen readers announce the failure; loading panels use role="status".
export function StatePanel({ variant, title, description, onRetry, action }: StatePanelProps) {
  const role = variant === 'error' ? 'alert' : variant === 'loading' ? 'status' : undefined

  return (
    <div role={role} className="rounded-xl bg-white/10 p-6 text-center text-brand-100">
      {variant === 'error' && (
        <IconAlertTriangle size={24} stroke={1.5} aria-hidden="true" className="mx-auto mb-2 text-accent-300" />
      )}
      {variant === 'empty' && <IconInbox size={24} stroke={1.5} aria-hidden="true" className="mx-auto mb-2" />}
      <p className="text-lg font-semibold text-white">{title}</p>
      {description && <p className="mt-2 text-sm">{description}</p>}
      {(onRetry || action) && (
        <div className="mt-4 flex flex-wrap justify-center gap-3">
          {onRetry && (
            <Button variant="secondary" onClick={onRetry}>
              Try again
            </Button>
          )}
          {action}
        </div>
      )}
    </div>
  )
}
