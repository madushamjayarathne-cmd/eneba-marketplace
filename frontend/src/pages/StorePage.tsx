import { useMemo, useState, type FormEvent, type ReactNode } from 'react'
import { IconAdjustmentsHorizontal } from '@tabler/icons-react'
import { Link, useSearchParams } from 'react-router'
import { usePlatforms, useProducts, useRegions } from '../api/queries'
import { ProductGrid, ProductGridSkeleton } from '../components/product/ProductGrid'
import { Button } from '../components/ui/Button'
import { Input, Select } from '../components/ui/Input'
import { Pagination } from '../components/ui/Pagination'
import { StatePanel } from '../components/ui/StatePanel'
import { buttonStyles } from '../components/ui/buttonStyles'
import { cn } from '../lib/cn'
import {
  KIND_LABELS,
  KIND_VALUES,
  SORT_LABELS,
  SORT_VALUES,
  parseCatalogParams,
  serializeCatalogParams,
  type CatalogFilters,
  type SortValue,
} from '../lib/catalogParams'
import { formatMajorInput, parseMajorToCents } from '../lib/money'
import { useDocumentTitle } from '../lib/useDocumentTitle'

function storeUrl(filters: CatalogFilters): string {
  const query = serializeCatalogParams(filters).toString()
  return query ? `/store?${query}` : '/store'
}

function priceInput(cents: number | null): string {
  return cents === null ? '' : formatMajorInput(cents)
}

function FilterField({ label, children }: { label: string; children: ReactNode }) {
  return (
    <label className="flex flex-col gap-1.5 text-sm font-medium text-white">
      {label}
      {children}
    </label>
  )
}

// The URL is the source of truth for filters and sort, so results can be shared and survive reloads.
export function StorePage() {
  const [searchParams, setSearchParams] = useSearchParams()
  const filters = useMemo(() => parseCatalogParams(searchParams), [searchParams])
  const products = useProducts(serializeCatalogParams(filters).toString())
  const platforms = usePlatforms()
  const regions = useRegions()
  const [filtersVisible, setFiltersVisible] = useState(false)

  const [minInput, setMinInput] = useState(() => priceInput(filters.minPriceCents))
  const [maxInput, setMaxInput] = useState(() => priceInput(filters.maxPriceCents))
  const [syncedPrices, setSyncedPrices] = useState({ min: filters.minPriceCents, max: filters.maxPriceCents })
  const [priceError, setPriceError] = useState<string | null>(null)

  if (syncedPrices.min !== filters.minPriceCents || syncedPrices.max !== filters.maxPriceCents) {
    setSyncedPrices({ min: filters.minPriceCents, max: filters.maxPriceCents })
    setMinInput(priceInput(filters.minPriceCents))
    setMaxInput(priceInput(filters.maxPriceCents))
  }

  useDocumentTitle(filters.q ? `Results for "${filters.q}"` : 'Store')

  const applyFilters = (patch: Partial<CatalogFilters>) => {
    setSearchParams(serializeCatalogParams({ ...filters, ...patch, page: 1 }))
  }

  const applyPrices = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    const minText = minInput.trim()
    const maxText = maxInput.trim()
    const min = minText === '' ? null : parseMajorToCents(minText)
    const max = maxText === '' ? null : parseMajorToCents(maxText)

    if ((minText !== '' && min === null) || (maxText !== '' && max === null)) {
      setPriceError('Enter prices such as 10 or 12.50.')
      return
    }
    if (min !== null && max !== null && min > max) {
      setPriceError('The minimum price must be lower than the maximum.')
      return
    }
    setPriceError(null)
    applyFilters({ minPriceCents: min, maxPriceCents: max })
  }

  const hasActiveFilters = serializeCatalogParams(filters).toString() !== ''
  const data = products.data
  const totalPages = data ? Math.max(1, Math.ceil(data.total / data.page_size)) : 1
  const heading = filters.q ? `Results for “${filters.q}”` : 'Store'

  const renderResults = () => {
    if (products.isPending) return <ProductGridSkeleton />
    if (products.isError) {
      return (
        <StatePanel
          variant="error"
          title="Products could not load."
          description="Check your connection and try again."
          onRetry={() => void products.refetch()}
        />
      )
    }
    if (!data || data.items.length === 0) {
      return (
        <StatePanel
          variant="empty"
          title="No products match these filters."
          description="Try a different search or clear some filters."
          action={
            hasActiveFilters ? (
              <Link to="/store" className={buttonStyles('secondary')}>
                Clear filters
              </Link>
            ) : undefined
          }
        />
      )
    }
    return (
      <>
        <ProductGrid items={data.items} />
        <Pagination
          page={filters.page}
          totalPages={totalPages}
          buildHref={(page) => storeUrl({ ...filters, page })}
        />
      </>
    )
  }

  return (
    <div className="grid gap-8 lg:grid-cols-[16rem_minmax(0,1fr)]">
      <div>
        <Button
          variant="secondary"
          className="w-full lg:hidden"
          aria-expanded={filtersVisible}
          aria-controls="catalog-filters"
          onClick={() => setFiltersVisible((visible) => !visible)}
        >
          <IconAdjustmentsHorizontal size={18} stroke={1.5} aria-hidden="true" />
          {filtersVisible ? 'Hide filters' : 'Show filters'}
        </Button>

        <aside
          id="catalog-filters"
          aria-label="Filters"
          className={cn(
            'mt-4 flex-col gap-6 rounded-xl bg-brand-900 p-5 lg:sticky lg:top-28 lg:mt-0 lg:flex',
            filtersVisible ? 'flex' : 'hidden',
          )}
        >
          <FilterField label="Platform">
            <Select value={filters.platform} onChange={(event) => applyFilters({ platform: event.target.value })}>
              <option value="">All platforms</option>
              {platforms.data?.map((platform) => (
                <option key={platform.code} value={platform.code}>
                  {platform.name}
                </option>
              ))}
            </Select>
          </FilterField>

          <FilterField label="Region">
            <Select value={filters.region} onChange={(event) => applyFilters({ region: event.target.value })}>
              <option value="">All regions</option>
              {regions.data?.map((region) => (
                <option key={region.code} value={region.code}>
                  {region.name}
                </option>
              ))}
            </Select>
          </FilterField>

          <FilterField label="Type">
            <Select
              value={filters.kind}
              onChange={(event) => applyFilters({ kind: event.target.value as CatalogFilters['kind'] })}
            >
              <option value="">All types</option>
              {KIND_VALUES.map((kind) => (
                <option key={kind} value={kind}>
                  {KIND_LABELS[kind]}
                </option>
              ))}
            </Select>
          </FilterField>

          <form onSubmit={applyPrices} aria-describedby={priceError ? 'price-error' : undefined} className="flex flex-col gap-3">
            <fieldset className="flex flex-col gap-3">
              <legend className="text-sm font-medium text-white">Price (EUR)</legend>
              <div className="grid grid-cols-2 gap-2">
                <label className="flex flex-col gap-1 text-xs text-brand-100">
                  Min
                  <Input
                    inputMode="decimal"
                    placeholder="0"
                    value={minInput}
                    aria-invalid={priceError ? true : undefined}
                    onChange={(event) => setMinInput(event.target.value)}
                  />
                </label>
                <label className="flex flex-col gap-1 text-xs text-brand-100">
                  Max
                  <Input
                    inputMode="decimal"
                    placeholder="Any"
                    value={maxInput}
                    aria-invalid={priceError ? true : undefined}
                    onChange={(event) => setMaxInput(event.target.value)}
                  />
                </label>
              </div>
            </fieldset>
            {priceError && (
              <p id="price-error" role="alert" className="text-sm text-accent-300">
                {priceError}
              </p>
            )}
            <Button type="submit" variant="secondary">
              Apply prices
            </Button>
          </form>

          {hasActiveFilters && (
            <Link to="/store" className="text-sm font-medium text-accent-300 underline underline-offset-4">
              Clear all filters
            </Link>
          )}
        </aside>
      </div>

      <section aria-labelledby="results-heading" className="min-w-0">
        <div className="flex flex-wrap items-end justify-between gap-4">
          <div>
            <h1 id="results-heading" className="text-2xl font-bold">
              {heading}
            </h1>
            {data && (
              <p className="text-sm text-brand-100" aria-live="polite">
                {data.total} {data.total === 1 ? 'product' : 'products'}
              </p>
            )}
          </div>
          <label className="flex items-center gap-2 text-sm font-medium text-white">
            Sort by
            <Select
              className="w-auto"
              value={filters.sort}
              onChange={(event) => applyFilters({ sort: event.target.value as SortValue })}
            >
              {SORT_VALUES.map((sort) => (
                <option key={sort} value={sort}>
                  {SORT_LABELS[sort]}
                </option>
              ))}
            </Select>
          </label>
        </div>

        <div className="mt-6">{renderResults()}</div>
      </section>
    </div>
  )
}
