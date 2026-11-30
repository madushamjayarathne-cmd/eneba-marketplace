import { useId } from 'react'
import { Link } from 'react-router'
import { QueryErrorResetBoundary } from '@tanstack/react-query'
import { IconArrowRight } from '@tabler/icons-react'
import { useHomeBlock } from '../../api/queries'
import type { BannerItem, BlockMeta } from '../../api/types'
import { cn } from '../../lib/cn'
import { classifyLink } from '../../lib/safeNext'
import { buttonStyles } from '../ui/buttonStyles'
import { ErrorBoundary } from '../ui/ErrorBoundary'
import { StatePanel } from '../ui/StatePanel'
import { ProductGrid, ProductGridSkeleton } from '../product/ProductGrid'

const TILE_CLASSES =
  'group relative block h-full overflow-hidden rounded-xl bg-brand-900 text-white shadow-md transition-shadow hover:shadow-xl'

// The hero gets the large type and CTA; other banners use the compact variant.
function BannerTile({ item, featured = false, priority = false }: { item: BannerItem; featured?: boolean; priority?: boolean }) {
  const link = classifyLink(item.link)
  const isInternal = link?.kind === 'internal'
  const ctaLabel = isInternal ? (featured ? 'Shop now' : 'Explore') : featured ? 'Visit offer' : 'Visit'
  // The whole tile is the link, so the CTA is a styled span rather than a nested button.
  const cta = link && (
    <span className={featured ? buttonStyles('primary') : cn(buttonStyles('secondary'), 'min-h-9 px-3 py-1 text-sm')}>
      {ctaLabel}
      <IconArrowRight size={featured ? 18 : 16} stroke={1.5} aria-hidden="true" />
    </span>
  )
  const body = (
    <>
      <img
        src={item.image_url}
        alt=""
        width={1200}
        height={480}
        loading={priority ? 'eager' : 'lazy'}
        fetchPriority={priority ? 'high' : 'auto'}
        referrerPolicy="no-referrer"
        className="absolute inset-0 h-full w-full object-cover motion-safe:transition-transform motion-safe:duration-500 motion-safe:group-hover:scale-105"
      />
      <span aria-hidden="true" className="absolute inset-0 bg-gradient-to-t from-brand-950 via-brand-950/60 to-transparent" />
      <span className={cn('absolute inset-x-0 bottom-0 flex flex-col items-start gap-3 p-5 sm:p-6', featured && 'lg:p-10')}>
        <span className={cn('font-bold leading-tight', featured ? 'text-3xl sm:text-4xl lg:text-5xl' : 'text-lg sm:text-xl')}>
          {item.title}
        </span>
        {cta}
      </span>
    </>
  )

  // CMS links are untrusted: only same-site paths use the router, and only https opens externally.
  if (!link) return <div className={TILE_CLASSES}>{body}</div>
  if (link.kind === 'internal') {
    return (
      <Link to={link.to} className={TILE_CLASSES}>
        {body}
      </Link>
    )
  }
  return (
    <a href={link.href} target="_blank" rel="noopener noreferrer" className={TILE_CLASSES}>
      {body}
      <span className="sr-only">(opens in a new tab)</span>
    </a>
  )
}

// Hero spans two columns on desktop; the next two banners stack on the right. Extra banners wrap below.
function BannerLayout({ items }: { items: BannerItem[] }) {
  const [hero, ...rest] = items
  const side = rest.slice(0, 2)
  const extras = rest.slice(2)
  const soloSide = side.length === 1
  const soloHero = side.length === 0

  return (
    <div className="flex flex-col gap-4">
      <ul className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:h-[28rem] lg:grid-cols-3 lg:grid-rows-2">
        <li
          className={cn(
            'h-56 sm:col-span-2 sm:h-72 lg:row-span-2 lg:h-auto',
            soloHero ? 'lg:col-span-3' : 'lg:col-span-2',
          )}
        >
          <BannerTile item={hero} featured priority />
        </li>
        {side.map((item) => (
          <li
            key={`${item.link}-${item.title}`}
            className={cn(
              'h-56 sm:h-72 lg:col-start-3 lg:h-auto',
              soloSide && 'sm:col-span-2 lg:row-span-2',
            )}
          >
            <BannerTile item={item} />
          </li>
        ))}
      </ul>
      {extras.length > 0 && (
        <ul className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {extras.map((item) => (
            <li key={`${item.link}-${item.title}`} className="h-56 sm:h-64">
              <BannerTile item={item} />
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}

function BlockContent({ blockKey }: { blockKey: string }) {
  const block = useHomeBlock(blockKey)
  const data = block.data

  if (!data) {
    return <ProductGridSkeleton count={4} />
  }

  if (data.type === 'banner') {
    if (data.items.length === 0) return <StatePanel variant="empty" title="No banners right now." />
    return <BannerLayout items={data.items} />
  }

  if (data.type === 'product_row') {
    if (data.items.length === 0) return <StatePanel variant="empty" title="Nothing to show in this section yet." />
    return <ProductGrid items={data.items} />
  }

  // Unknown block types from a newer backend are skipped instead of breaking the page.
  return null
}

// Each section fetches its own block, so one slow or failing block does not block the others.
export function HomeSection({ meta }: { meta: BlockMeta }) {
  const headingId = useId()

  return (
    <section aria-labelledby={headingId} className="flex flex-col gap-4">
      {/* The hero banner block is visually unlabelled; its title remains available to screen readers. */}
      <h2 id={headingId} className={meta.type === 'banner' ? 'sr-only' : 'text-2xl font-bold'}>
        {meta.title}
      </h2>
      <QueryErrorResetBoundary>
        {({ reset }) => (
          <ErrorBoundary
            onReset={reset}
            fallback={(_error, retry) => (
              <StatePanel variant="error" title={`${meta.title} could not load.`} onRetry={retry} />
            )}
          >
            <div className={cn('min-w-0')}>
              <BlockContent blockKey={meta.key} />
            </div>
          </ErrorBoundary>
        )}
      </QueryErrorResetBoundary>
    </section>
  )
}
