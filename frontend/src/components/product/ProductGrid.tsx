import type { ProductCard as ProductCardData } from '../../api/types'
import { Skeleton } from '../ui/Skeleton'
import { ProductCard } from './ProductCard'

const GRID_CLASSES = 'grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4'

export function ProductGrid({ items }: { items: ProductCardData[] }) {
  return (
    <ul className={GRID_CLASSES}>
      {items.map((product) => (
        <li key={product.id}>
          <ProductCard product={product} />
        </li>
      ))}
    </ul>
  )
}

export function ProductGridSkeleton({ count = 8 }: { count?: number }) {
  return (
    <div role="status" aria-label="Loading products" className={GRID_CLASSES}>
      {Array.from({ length: count }, (_, index) => (
        <Skeleton key={index} className="h-72" />
      ))}
    </div>
  )
}
