import type { ReactNode } from 'react'
import { Link, NavLink, useNavigate } from 'react-router'
import { IconBuildingStore, IconShoppingCart, IconUser } from '@tabler/icons-react'
import { useCurrentUser, useLogout } from '../../api/queries'
import { useCart } from '../../cart/useCart'
import { buttonStyles } from '../ui/buttonStyles'
import { cn } from '../../lib/cn'
import { SITE_NAME } from '../../lib/useDocumentTitle'
import { AccountMenu } from './AccountMenu'
import { GlobalSearch } from './GlobalSearch'

const MAX_BADGE_COUNT = 99

// Icon-only navigation link with a hover/keyboard tooltip. The aria-label is the accessible name; the tooltip is aria-hidden.
function IconNavLink({
  to,
  label,
  icon,
  badge,
}: {
  to: string
  label: string
  icon: ReactNode
  badge?: number
}) {
  const accessibleName = badge ? `${label}, ${badge} ${badge === 1 ? 'item' : 'items'}` : label
  return (
    <NavLink
      to={to}
      aria-label={accessibleName}
      className={({ isActive }) =>
        cn(
          'group relative inline-flex size-11 items-center justify-center rounded-lg text-white hover:bg-white/10 hover:text-accent-300 active:bg-white/15',
          isActive && 'bg-white/10 text-accent-300',
        )
      }
    >
      {icon}
      {badge ? (
        <span
          aria-hidden="true"
          className="absolute right-0 top-0 grid min-w-5 place-items-center rounded-full bg-accent-400 px-1 text-xs font-bold leading-5 text-ink"
        >
          {badge > MAX_BADGE_COUNT ? `${MAX_BADGE_COUNT}+` : badge}
        </span>
      ) : null}
      <span
        aria-hidden="true"
        className="pointer-events-none absolute left-1/2 top-full z-50 mt-2 hidden -translate-x-1/2 whitespace-nowrap rounded-md bg-ink px-2 py-1 text-xs font-medium text-white shadow group-hover:block group-focus-visible:block"
      >
        {label}
      </span>
    </NavLink>
  )
}

export function SiteHeader() {
  const navigate = useNavigate()
  const me = useCurrentUser()
  const logout = useLogout()
  const { itemCount, clear: clearCart } = useCart()
  const user = me.data ?? null

  const handleLogout = () => {
    navigate('/')
    logout.mutate(undefined, {
      onSettled: () => {
        clearCart()
      },
    })
  }

  return (
    <header className="sticky top-0 z-40 border-b border-white/10 bg-brand-900/95 backdrop-blur">
      <div className="mx-auto flex max-w-7xl flex-wrap items-center gap-x-6 gap-y-3 px-4 py-3 sm:px-6">
        <Link to="/" className="flex items-center gap-2 text-lg font-bold text-white">
          <span aria-hidden="true" className="grid size-9 place-items-center rounded-lg bg-accent-400 text-ink">
            K
          </span>
          {SITE_NAME}
        </Link>
        <span className="hidden rounded-full border border-accent-400/70 px-2 py-0.5 text-xs font-semibold text-accent-300 sm:inline-flex">
          Unofficial demo
        </span>

        <div className="order-last w-full md:order-none md:max-w-xl md:flex-1">
          <GlobalSearch />
        </div>

        <nav aria-label="Main" className="ml-auto flex items-center gap-1 text-sm font-medium sm:gap-2">
          <IconNavLink to="/store" label="Store" icon={<IconBuildingStore size={24} stroke={1.5} aria-hidden="true" />} />
          <IconNavLink
            to="/cart"
            label="Cart"
            badge={itemCount > 0 ? itemCount : undefined}
            icon={<IconShoppingCart size={24} stroke={1.5} aria-hidden="true" />}
          />
          <span className="mx-1 h-6 w-px bg-white/15" aria-hidden="true" />
          {me.isPending ? (
            <span aria-hidden="true" className="h-11 w-24" />
          ) : user ? (
            <AccountMenu user={user} signingOut={logout.isPending} onSignOut={handleLogout} />
          ) : (
            <>
              <NavLink
                to="/login"
                aria-label="Sign in"
                className={({ isActive }) =>
                  cn(
                    'inline-flex h-11 items-center gap-2 rounded-lg px-2 font-semibold text-white hover:bg-white/10 hover:text-accent-300 active:bg-white/15 sm:px-3',
                    isActive && 'bg-white/10 text-accent-300',
                  )
                }
              >
                <IconUser size={24} stroke={1.5} aria-hidden="true" />
                <span className="hidden sm:inline">Sign in</span>
              </NavLink>
              <Link
                to="/register"
                className={cn(buttonStyles(), 'h-11 px-3 text-sm sm:px-4')}
              >
                Sign up
              </Link>
            </>
          )}
        </nav>
      </div>
    </header>
  )
}
