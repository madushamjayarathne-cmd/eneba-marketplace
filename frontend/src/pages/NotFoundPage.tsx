import { IconArrowLeft } from '@tabler/icons-react'
import { Link } from 'react-router'
import { StatePanel } from '../components/ui/StatePanel'
import { buttonStyles } from '../components/ui/buttonStyles'
import { useDocumentTitle } from '../lib/useDocumentTitle'

export function NotFoundPage() {
  useDocumentTitle('Page not found')

  return (
    <StatePanel
      variant="empty"
      title="We could not find that page."
      description="The link may be out of date, or the page may have moved."
      action={
        <Link to="/" className={buttonStyles()}>
          <IconArrowLeft size={18} stroke={1.5} aria-hidden="true" />
          Back to home
        </Link>
      }
    />
  )
}
