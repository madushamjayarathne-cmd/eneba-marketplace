import { SITE_NAME } from '../../lib/useDocumentTitle'

export function SiteFooter() {
  return (
    <footer className="border-t border-white/10 bg-brand-950">
      <div className="mx-auto max-w-7xl px-4 py-6 text-sm text-brand-100 sm:px-6">
        <p>
          <strong className="text-white">{SITE_NAME}</strong> is an unofficial portfolio demo marketplace. It is not
          affiliated with Eneba. All products, sellers, prices and digital keys are fictional.
        </p>
      </div>
    </footer>
  )
}
