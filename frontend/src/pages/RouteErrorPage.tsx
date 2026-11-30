import { IconArrowLeft } from '@tabler/icons-react'
import { isRouteErrorResponse, Link, useRouteError } from 'react-router'
import { buttonStyles } from '../components/ui/buttonStyles'
import { useDocumentTitle } from '../lib/useDocumentTitle'

// This element replaces the whole layout, so it renders its own landmark and a way back home.
export function RouteErrorPage() {
  const error = useRouteError()
  useDocumentTitle('Something went wrong')

  if (isRouteErrorResponse(error) && error.status === 404) {
    return (
      <main id="main" className="mx-auto flex min-h-dvh max-w-xl flex-col items-center justify-center gap-6 px-4 text-center">
        <h1 className="text-3xl font-bold text-white">Page not found</h1>
        <p className="text-brand-100">The link may be out of date, or the page may have moved.</p>
        <Link to="/" className={buttonStyles()}>
          <IconArrowLeft size={18} stroke={1.5} aria-hidden="true" />
          Back to home
        </Link>
      </main>
    )
  }

  return (
    <main id="main" className="mx-auto flex min-h-dvh max-w-xl flex-col items-center justify-center gap-6 px-4 text-center">
      <h1 className="text-3xl font-bold text-white">Something went wrong</h1>
      <p role="alert" className="text-brand-100">
        This page could not be displayed. Try again from the home page.
      </p>
      <Link to="/" className={buttonStyles()}>
        <IconArrowLeft size={18} stroke={1.5} aria-hidden="true" />
        Back to home
      </Link>
    </main>
  )
}
