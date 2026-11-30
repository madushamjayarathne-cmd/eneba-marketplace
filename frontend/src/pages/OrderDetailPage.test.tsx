import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { OrderDetailPage } from './OrderDetailPage'

const useOrderMock = vi.fn()

vi.mock('../api/queries', () => ({
  useOrder: (id: string) => useOrderMock(id),
}))

function orderWith(status: string, keys: string[] = ['KEY-AAAA-1111']) {
  return {
    id: 'ord_1',
    status,
    created_at: '2026-01-01T10:00:00Z',
    total_cents: 1999,
    currency: 'EUR',
    items: [
      {
        product_id: 'p1',
        product_name: 'Test Game',
        seller_name: 'Seller',
        quantity: 1,
        unit_price_cents: 1999,
        image_url: null,
        keys,
      },
    ],
  }
}

function renderPage(state: unknown) {
  return render(
    <MemoryRouter initialEntries={[{ pathname: '/orders/ord_1', state }]}>
      <OrderDetailPage />
    </MemoryRouter>,
  )
}

describe('OrderDetailPage confirmation', () => {
  beforeEach(() => {
    useOrderMock.mockReset()
  })

  it('shows the success heading only after checkout with a confirmed status', () => {
    useOrderMock.mockReturnValue({ isPending: false, isError: false, data: orderWith('paid') })
    renderPage({ placed: true })
    expect(screen.getByRole('heading', { name: 'Order placed successfully!' })).toBeInTheDocument()
  })

  it('does not show the success heading on a refresh without checkout state', () => {
    useOrderMock.mockReturnValue({ isPending: false, isError: false, data: orderWith('paid') })
    renderPage(null)
    expect(screen.queryByRole('heading', { name: 'Order placed successfully!' })).not.toBeInTheDocument()
  })

  it('does not show the success heading while the server still reports pending', () => {
    useOrderMock.mockReturnValue({ isPending: false, isError: false, data: orderWith('pending') })
    renderPage({ placed: true })
    expect(screen.queryByRole('heading', { name: 'Order placed successfully!' })).not.toBeInTheDocument()
  })
})

describe('OrderDetailPage digital keys', () => {
  beforeEach(() => {
    useOrderMock.mockReset()
  })

  it('shows "Copied!" feedback after a key is copied', async () => {
    const user = userEvent.setup()
    // Defined after setup(), because userEvent.setup() installs its own clipboard stub.
    const writeText = vi.fn().mockResolvedValue(undefined)
    Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true })
    useOrderMock.mockReturnValue({ isPending: false, isError: false, data: orderWith('fulfilled') })

    renderPage(null)
    await user.click(screen.getByRole('button', { name: /^Copy/ }))

    expect(writeText).toHaveBeenCalledWith('KEY-AAAA-1111')
    expect(await screen.findByText('Copied!')).toBeInTheDocument()
  })

  it('shows no Copy button and explains keys arrive later when no key is allocated', () => {
    useOrderMock.mockReturnValue({ isPending: false, isError: false, data: orderWith('paid', []) })
    renderPage(null)
    expect(screen.getByText('Digital keys appear here once the order is delivered.')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /^Copy/ })).not.toBeInTheDocument()
  })
})
