import { Link, useLocation } from "react-router";
import type { ProductCard as ProductCardData } from "../../api/types";
import { KIND_LABELS } from "../../lib/catalogParams";
import { formatMoney } from "../../lib/money";
import { ProductImage } from "./ProductImage";

export function ProductChips({ product }: { product: ProductCardData }) {
  const chips = [
    KIND_LABELS[product.kind],
    product.platform?.name,
    product.region?.name,
  ].filter((chip): chip is string => Boolean(chip));

  return (
    <ul className="flex flex-wrap gap-1.5" aria-label="Product attributes">
      {chips.map((chip) => (
        <li
          key={chip}
          className="rounded-full bg-brand-100 px-2 py-0.5 text-xs font-medium text-brand-900"
        >
          {chip}
        </li>
      ))}
    </ul>
  );
}

export function ProductCard({ product }: { product: ProductCardData }) {
  const location = useLocation();
  return (
    <article className="flex h-full flex-col overflow-hidden rounded-xl bg-white text-ink shadow-md transition-shadow hover:shadow-xl">
      <Link
        to={`/products/${encodeURIComponent(product.slug)}`}
        state={{ from: location.pathname + location.search }}
        className="flex h-full flex-col"
      >
        <ProductImage name={product.name} src={product.image_url} />
        <div className="flex flex-1 flex-col gap-2 p-4">
          <ProductChips product={product} />
          <h3 className="line-clamp-2 font-semibold leading-snug">
            {product.name}
          </h3>
          <div className="mt-auto flex items-end justify-between gap-2 pt-2">
            <p className="text-sm text-muted">
              {product.offers_count}{" "}
              {product.offers_count === 1 ? "offer" : "offers"}
            </p>
            <p className="text-right">
              <span className="block text-xs text-muted">From</span>
              <span className="text-lg font-bold text-brand-800">
                {formatMoney(product.min_price_cents, product.currency)}
              </span>
            </p>
          </div>
        </div>
      </Link>
    </article>
  );
}
