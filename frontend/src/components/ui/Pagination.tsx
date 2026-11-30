import { Link } from 'react-router'
import { cn } from '../../lib/cn'
import { buttonStyles } from './buttonStyles'

interface PaginationProps {
  page: number
  totalPages: number
  buildHref: (page: number) => string
}

export function Pagination({ page, totalPages, buildHref }: PaginationProps) {
  if (totalPages <= 1) return null

  const disabledClass = 'pointer-events-none opacity-40'

  return (
    <nav aria-label="Pagination" className="mt-8 flex items-center justify-between gap-4">
      {page > 1 ? (
        <Link to={buildHref(page - 1)} className={buttonStyles('secondary')} rel="prev">
          Previous
        </Link>
      ) : (
        <span aria-disabled="true" className={cn(buttonStyles('secondary'), disabledClass)}>
          Previous
        </span>
      )}
      <p className="text-sm text-brand-100">
        Page {page} of {totalPages}
      </p>
      {page < totalPages ? (
        <Link to={buildHref(page + 1)} className={buttonStyles('secondary')} rel="next">
          Next
        </Link>
      ) : (
        <span aria-disabled="true" className={cn(buttonStyles('secondary'), disabledClass)}>
          Next
        </span>
      )}
    </nav>
  )
}
