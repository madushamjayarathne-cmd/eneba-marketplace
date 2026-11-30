import { useEffect, useId, useRef, useState, type KeyboardEvent } from 'react'
import { Link, useLocation } from 'react-router'
import { IconChevronDown, IconLogout, IconPackage, IconSettings } from '@tabler/icons-react'
import type { User } from '../../api/types'
import { fullName, initials } from '../../lib/userDisplay'

type AccountMenuProps = {
  user: User
  signingOut: boolean
  onSignOut: () => void
}

const itemClass =
  'flex w-full items-center gap-3 rounded-md px-3 py-2 text-left text-sm font-medium hover:bg-brand-100 focus-visible:outline-brand-700 disabled:opacity-60'

const dividerClass = 'my-1 h-px bg-brand-100'

// Disclosure pattern: the trigger toggles a panel of links and buttons. Tab, or ArrowUp/ArrowDown, moves between items.
export function AccountMenu({ user, signingOut, onSignOut }: AccountMenuProps) {
  const location = useLocation()
  const menuId = useId()
  const name = fullName(user)
  const containerRef = useRef<HTMLDivElement>(null)
  const triggerRef = useRef<HTMLButtonElement>(null)
  const panelRef = useRef<HTMLDivElement>(null)
  // Storing the location key that was opened means any navigation closes the menu without an extra effect.
  const [openKey, setOpenKey] = useState<string | null>(null)
  const open = openKey === location.key

  useEffect(() => {
    if (!open) return

    const onPointerDown = (event: PointerEvent) => {
      if (!containerRef.current?.contains(event.target as Node)) setOpenKey(null)
    }
    const onKeyDown = (event: globalThis.KeyboardEvent) => {
      if (event.key === 'Escape') {
        setOpenKey(null)
        triggerRef.current?.focus()
      }
    }

    document.addEventListener('pointerdown', onPointerDown)
    document.addEventListener('keydown', onKeyDown)
    return () => {
      document.removeEventListener('pointerdown', onPointerDown)
      document.removeEventListener('keydown', onKeyDown)
    }
  }, [open])

  const close = () => setOpenKey(null)

  const handlePanelKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    const items = Array.from(panelRef.current?.querySelectorAll<HTMLElement>('[data-menu-item]') ?? [])
    const index = items.indexOf(document.activeElement as HTMLElement)
    const focusAt = (i: number) => items[(i + items.length) % items.length]?.focus()
    if (event.key === 'ArrowDown') {
      event.preventDefault()
      focusAt(index + 1)
    } else if (event.key === 'ArrowUp') {
      event.preventDefault()
      focusAt(index < 0 ? items.length - 1 : index - 1)
    } else if (event.key === 'Home') {
      event.preventDefault()
      focusAt(0)
    } else if (event.key === 'End') {
      event.preventDefault()
      focusAt(items.length - 1)
    }
  }

  return (
    <div
      ref={containerRef}
      className="relative"
      onBlur={(event) => {
        if (!event.currentTarget.contains(event.relatedTarget as Node | null)) close()
      }}
    >
      <button
        ref={triggerRef}
        type="button"
        aria-label={`Account menu for ${name}`}
        aria-expanded={open}
        aria-controls={menuId}
        onClick={() => setOpenKey(open ? null : location.key)}
        className="group relative inline-flex h-11 items-center gap-1 rounded-lg px-1.5 text-white hover:bg-white/10 hover:text-accent-300 active:bg-white/15"
      >
        <span
          aria-hidden="true"
          className="grid size-8 place-items-center rounded-full bg-accent-400 text-xs font-bold text-ink"
        >
          {initials(user)}
        </span>
        <IconChevronDown size={16} stroke={1.5} aria-hidden="true" className={open ? 'rotate-180' : undefined} />
        {!open && (
          <span
            aria-hidden="true"
            className="pointer-events-none absolute left-1/2 top-full z-50 mt-2 hidden -translate-x-1/2 whitespace-nowrap rounded-md bg-ink px-2 py-1 text-xs font-medium text-white shadow group-hover:block group-focus-visible:block"
          >
            Account
          </span>
        )}
      </button>

      <div
        ref={panelRef}
        id={menuId}
        hidden={!open}
        onKeyDown={handlePanelKeyDown}
        className="absolute right-0 top-full z-50 mt-2 w-72 max-w-[calc(100vw-2rem)] rounded-lg bg-white p-1 text-ink shadow-xl"
      >
        <div className="flex items-center gap-3 px-3 py-2">
          <span
            aria-hidden="true"
            className="grid size-10 shrink-0 place-items-center rounded-full bg-accent-400 text-sm font-bold text-ink"
          >
            {initials(user)}
          </span>
          <div className="min-w-0">
            <p className="truncate text-sm font-semibold" title={name}>
              {name}
            </p>
            <p className="truncate text-xs text-muted" title={user.email}>
              {user.email}
            </p>
          </div>
        </div>
        <div className={dividerClass} role="presentation" />
        <Link to="/orders" data-menu-item onClick={close} className={itemClass}>
          <IconPackage size={18} stroke={1.5} aria-hidden="true" />
          My Orders
        </Link>
        <Link to="/account/settings" data-menu-item onClick={close} className={itemClass}>
          <IconSettings size={18} stroke={1.5} aria-hidden="true" />
          Settings
        </Link>
        <div className={dividerClass} role="presentation" />
        <button type="button" data-menu-item onClick={onSignOut} disabled={signingOut} className={itemClass}>
          <IconLogout size={18} stroke={1.5} aria-hidden="true" />
          Sign out
        </button>
      </div>
    </div>
  )
}
