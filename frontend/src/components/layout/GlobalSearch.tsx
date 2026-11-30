import { useEffect, useId, useRef, useState, type FormEvent, type KeyboardEvent } from 'react'
import { IconSearch } from '@tabler/icons-react'
import { useLocation, useNavigate, useSearchParams } from 'react-router'
import { useSearchSuggestions } from '../../api/queries'
import { cn } from '../../lib/cn'
import { useDebouncedValue } from '../../lib/useDebouncedValue'

const MIN_QUERY_LENGTH = 2
const DEBOUNCE_MS = 300

// ARIA combobox pattern: arrow keys move through suggestions, Enter opens the active one, Escape closes the list.
export function GlobalSearch() {
  const navigate = useNavigate()
  const location = useLocation()
  const [searchParams] = useSearchParams()
  const inputId = useId()
  const listId = useId()
  const containerRef = useRef<HTMLDivElement>(null)

  // On the store page the box mirrors the active search, but only when the URL query changes so typing is not overwritten.
  const storeQuery = location.pathname === '/store' ? (searchParams.get('q') ?? '') : null
  const [text, setText] = useState(storeQuery ?? '')
  const [syncedQuery, setSyncedQuery] = useState(storeQuery)
  const [open, setOpen] = useState(false)
  const [activeIndex, setActiveIndex] = useState(-1)

  if (storeQuery !== syncedQuery) {
    setSyncedQuery(storeQuery)
    if (storeQuery !== null) setText(storeQuery)
  }

  useEffect(() => {
    const onPointerDown = (event: PointerEvent) => {
      if (!containerRef.current?.contains(event.target as Node)) setOpen(false)
    }
    document.addEventListener('pointerdown', onPointerDown)
    return () => document.removeEventListener('pointerdown', onPointerDown)
  }, [])

  const trimmed = text.trim()
  const debounced = useDebouncedValue(trimmed, DEBOUNCE_MS)
  const suggestions = useSearchSuggestions(debounced)
  const items = suggestions.data ?? []
  const showItems = open && trimmed.length >= MIN_QUERY_LENGTH && items.length > 0
  const activeItem = showItems && activeIndex >= 0 && activeIndex < items.length ? items[activeIndex] : undefined

  let statusMessage: string | null = null
  if (trimmed.length === 1) {
    statusMessage = 'Type at least 2 characters to see suggestions.'
  } else if (trimmed.length >= MIN_QUERY_LENGTH) {
    if (suggestions.isError) statusMessage = 'Suggestions are unavailable right now.'
    else if (suggestions.isPending) statusMessage = 'Searching…'
    else if (items.length === 0) statusMessage = 'No matching products. Press Enter to search the store.'
  }

  const optionId = (index: number) => `${listId}-option-${index}`

  const openProduct = (slug: string) => {
    setOpen(false)
    navigate(`/products/${encodeURIComponent(slug)}`)
  }

  const goToSearch = (query: string) => {
    setOpen(false)
    navigate(`/store?${new URLSearchParams({ q: query })}`)
  }

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    if (trimmed.length < MIN_QUERY_LENGTH) {
      setOpen(true)
      return
    }
    if (activeItem) {
      openProduct(activeItem.slug)
      return
    }
    goToSearch(trimmed)
  }

  const handleKeyDown = (event: KeyboardEvent<HTMLInputElement>) => {
    if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
      if (items.length === 0) return
      event.preventDefault()
      setOpen(true)
      const step = event.key === 'ArrowDown' ? 1 : -1
      setActiveIndex((current) => (current + step + items.length) % items.length)
    } else if (event.key === 'Escape' && open) {
      event.preventDefault()
      setOpen(false)
      setActiveIndex(-1)
    }
  }

  return (
    <div ref={containerRef} className="relative w-full">
      <form role="search" onSubmit={handleSubmit} className="flex">
        <label htmlFor={inputId} className="sr-only">
          Search products
        </label>
        <input
          id={inputId}
          type="search"
          role="combobox"
          autoComplete="off"
          value={text}
          onChange={(event) => {
            setText(event.target.value)
            setActiveIndex(-1)
            setOpen(true)
          }}
          onFocus={() => setOpen(true)}
          onKeyDown={handleKeyDown}
          aria-autocomplete="list"
          aria-expanded={showItems}
          aria-controls={listId}
          aria-activedescendant={activeItem ? optionId(activeIndex) : undefined}
          placeholder="Search games, gift cards…"
          className="h-11 min-w-0 flex-1 rounded-l-lg bg-white px-4 text-ink placeholder:text-muted focus-visible:outline-brand-700"
        />
        <button
          type="submit"
          className="inline-flex h-11 items-center gap-2 rounded-r-lg bg-accent-400 px-3.5 font-semibold text-ink hover:bg-accent-300 active:bg-accent-400 sm:px-4"
        >
          <IconSearch size={18} stroke={1.5} aria-hidden="true" />
          <span className="sr-only sm:not-sr-only">Search</span>
        </button>
      </form>

      <div
        hidden={!open || trimmed.length === 0}
        className="absolute inset-x-0 top-full z-50 mt-1 overflow-hidden rounded-lg bg-white text-ink shadow-xl"
      >
        <ul id={listId} role="listbox" aria-label="Product suggestions" hidden={!showItems} className="max-h-96 overflow-y-auto">
          {items.map((suggestion, index) => (
            <li
              key={suggestion.slug}
              id={optionId(index)}
              role="option"
              aria-selected={index === activeIndex}
              onMouseDown={(event) => event.preventDefault()}
              onMouseEnter={() => setActiveIndex(index)}
              onClick={() => openProduct(suggestion.slug)}
              className={cn('cursor-pointer px-4 py-2.5 text-sm', index === activeIndex && 'bg-brand-100')}
            >
              {suggestion.name}
            </li>
          ))}
        </ul>
        {!showItems && statusMessage && <p role="status" className="px-4 py-3 text-sm text-muted">{statusMessage}</p>}
      </div>
    </div>
  )
}
