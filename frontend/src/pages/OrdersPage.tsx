import { Link, useSearchParams } from 'react-router'
import { useOrderList } from '../api/queries'
import { OrderStatusBadge } from '../components/orders/OrderStatusBadge'
import { Pagination } from '../components/ui/Pagination'
import { Skeleton } from '../components/ui/Skeleton'
import { StatePanel } from '../components/ui/StatePanel'
import { buttonStyles } from '../components/ui/buttonStyles'
import { formatDateTime } from '../lib/format'
import { formatMoney } from '../lib/money'
import { useDocumentTitle } from '../lib/useDocumentTitle'

function parsePage(value: string | null): number {
  const page = Number(value)
  return Number.isInteger(page) && page >= 1 ? page : 1
}

export function OrdersPage() {
  useDocumentTitle('My orders')
  const [searchParams] = useSearchParams()
  const page = parsePage(searchParams.get('page'))
  const orders = useOrderList(page)
  const data = orders.data
  const totalPages = data ? Math.max(1, Math.ceil(data.total / data.page_size)) : 1

  const renderContent = () => {
    if (orders.isPending) {
      return (
        <div role="status" aria-label="Loading orders" className="flex flex-col gap-3">
          {Array.from({ length: 3 }, (_, index) => (
            <Skeleton key={index} className="h-24" />
          ))}
        </div>
      )
    }

    if (orders.isError) {
      return (
        <StatePanel
          variant="error"
          title="Your orders could not load."
          description="Check your connection and try again."
          onRetry={() => void orders.refetch()}
        />
      )
    }

    if (!data || data.items.length === 0) {
      return (
        <StatePanel
          variant="empty"
          title="You have no orders yet."
          description="Completed purchases appear here with their digital keys."
          action={
            <Link to="/store" className={buttonStyles()}>
              Browse the store
            </Link>
          }
        />
      )
    }

    return (
      <>
        <ul className="flex flex-col gap-3" aria-busy={orders.isPlaceholderData}>
          {data.items.map((order) => (
            <li key={order.id}>
              <Link
                to={`/orders/${encodeURIComponent(order.id)}`}
                className="flex flex-col gap-2 rounded-xl bg-white p-4 text-ink shadow-sm hover:shadow-md sm:flex-row sm:items-center sm:justify-between"
              >
                <div className="min-w-0">
                  <p className="font-semibold">Order placed {formatDateTime(order.created_at)}</p>
                  <p className="text-sm text-muted">
                    {order.item_count} {order.item_count === 1 ? 'item' : 'items'} · {order.id}
                  </p>
                </div>
                <div className="flex items-center gap-4">
                  <OrderStatusBadge status={order.status} />
                  <p className="font-bold text-brand-800">{formatMoney(order.total_cents, order.currency)}</p>
                </div>
              </Link>
            </li>
          ))}
        </ul>
        <Pagination
          page={data.page}
          totalPages={totalPages}
          buildHref={(target) => `/orders?${new URLSearchParams({ page: String(target) })}`}
        />
      </>
    )
  }

  return (
    <section aria-labelledby="orders-heading" className="flex flex-col gap-6">
      <h1 id="orders-heading" className="text-3xl font-bold">
        My orders
      </h1>
      {renderContent()}
    </section>
  )
}
