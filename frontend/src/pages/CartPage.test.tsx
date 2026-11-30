import { render, screen, within } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router'
import { beforeEach, describe, expect, it } from 'vitest'
import { CartProvider } from '../cart/CartProvider'
import { CART_STORAGE_KEY } from '../cart/cartState'
import { CartPage } from './CartPage'

const seededLine = {
  offerId: 'offer-1',
  productSlug: 'test-game',
  productName: 'Test Game',
  sellerName: 'Seller',
  unitPriceCents: 1999,
  currency: 'EUR',
  quantity: 2,
}

function renderCart() {
  return render(
    <CartProvider>
      <MemoryRouter initialEntries={['/cart']}>
        <Routes>
          <Route path="/cart" element={<CartPage />} />
          <Route path="/store" element={<p>Store page</p>} />
          <Route path="/checkout" element={<p>Checkout page</p>} />
        </Routes>
      </MemoryRouter>
    </CartProvider>,
  )
}

describe('CartPage', () => {
  beforeEach(() => {
    window.localStorage.clear()
  })

  it('restores saved cart lines and calculates the subtotal from them', () => {
    window.localStorage.setItem(CART_STORAGE_KEY, JSON.stringify([seededLine]))
    renderCart()

    expect(screen.getByText('Test Game')).toBeInTheDocument()
    // Summary shows item count and the subtotal for 2 x €19.99.
    const summary = screen.getByText('Estimated total').closest('dl') as HTMLElement
    expect(within(summary).getByText('2')).toBeInTheDocument()
    expect(within(summary).getByText('€39.98')).toBeInTheDocument()
  })

  it('links back to the store with "Continue shopping"', () => {
    window.localStorage.setItem(CART_STORAGE_KEY, JSON.stringify([seededLine]))
    renderCart()
    expect(screen.getByRole('link', { name: 'Continue shopping' })).toHaveAttribute('href', '/store')
  })

  it('offers a prominent "Proceed to checkout" link to the checkout route', () => {
    window.localStorage.setItem(CART_STORAGE_KEY, JSON.stringify([seededLine]))
    renderCart()
    expect(screen.getByRole('link', { name: /Proceed to checkout/ })).toHaveAttribute('href', '/checkout')
  })
})
