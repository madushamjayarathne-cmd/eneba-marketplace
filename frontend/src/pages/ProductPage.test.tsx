import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes } from 'react-router'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { CartProvider } from '../cart/CartProvider'
import { ProductPage } from './ProductPage'

const useProductMock = vi.fn()
const useOffersMock = vi.fn()

vi.mock('../api/queries', () => ({
  useProduct: (slug: string) => useProductMock(slug),
  useOffers: (slug: string, sort: string) => useOffersMock(slug, sort),
}))

const product = {
  id: 'p1',
  slug: 'test-game',
  name: 'Test Game',
  kind: 'game',
  platform: { code: 'pc', name: 'PC' },
  region: { code: 'global', name: 'Global' },
  image_url: null,
  msrp_cents: null,
  min_price_cents: 1999,
  currency: 'EUR',
  offers_count: 1,
  description: 'A test product.',
}

const offer = {
  id: 'offer-1',
  price_cents: 1999,
  currency: 'EUR',
  in_stock: true,
  seller: { id: 's1', name: 'Seller One' },
}

function renderProduct(state: unknown = null) {
  return render(
    <CartProvider>
      <MemoryRouter initialEntries={[{ pathname: '/products/test-game', state }]}>
        <Routes>
          <Route path="/products/:slug" element={<ProductPage />} />
          <Route path="/store" element={<p>Store page</p>} />
          <Route path="/cart" element={<p>Cart page</p>} />
        </Routes>
      </MemoryRouter>
    </CartProvider>,
  )
}

describe('ProductPage navigation', () => {
  beforeEach(() => {
    window.localStorage.clear()
    useProductMock.mockReset()
    useOffersMock.mockReset()
    useProductMock.mockReturnValue({ isPending: false, isError: false, data: product })
    useOffersMock.mockReturnValue({ isPending: false, isError: false, data: [offer] })
  })

  it('falls back to the store when there is no search history', () => {
    renderProduct()
    expect(screen.getByRole('link', { name: /Back to store/ })).toHaveAttribute('href', '/store')
  })

  it('returns to the exact previous search when it was provided', () => {
    renderProduct({ from: '/store?q=test&sort=price_asc' })
    expect(screen.getByRole('link', { name: /Back to store/ })).toHaveAttribute(
      'href',
      '/store?q=test&sort=price_asc',
    )
  })

  it('keeps the buyer on the product page after adding an offer and offers "View cart"', async () => {
    const user = userEvent.setup()
    renderProduct()

    await user.click(screen.getByRole('button', { name: /add/i }))

    expect(screen.getByText(/Added 1 × Test Game from Seller One to your cart\./)).toBeInTheDocument()
    expect(screen.queryByText('Cart page')).not.toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'View cart' })).toHaveAttribute('href', '/cart')
  })
})
