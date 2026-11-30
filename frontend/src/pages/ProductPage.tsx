import { useState } from "react";
import { IconArrowRight, IconShoppingCart } from "@tabler/icons-react";
import { Link, useLocation, useParams, useSearchParams } from "react-router";
import { ApiError } from "../api/client";
import { useOffers, useProduct } from "../api/queries";
import type { Offer, ProductDetail } from "../api/types";
import { CART_MAX_QUANTITY } from "../cart/cartState";
import { useCart } from "../cart/useCart";
import { ProductChips } from "../components/product/ProductCard";
import { ProductImage } from "../components/product/ProductImage";
import { BackLink } from "../components/ui/BackLink";
import { Button } from "../components/ui/Button";
import { Select } from "../components/ui/Input";
import { Skeleton } from "../components/ui/Skeleton";
import { StatePanel } from "../components/ui/StatePanel";
import { buttonStyles } from "../components/ui/buttonStyles";
import { safeNextPath } from "../lib/safeNext";
import { formatMoney } from "../lib/money";
import { useDocumentTitle } from "../lib/useDocumentTitle";

type OfferSort = "price_asc" | "price_desc";

const OFFER_SORT_LABELS: Record<OfferSort, string> = {
  price_asc: "Lowest price first",
  price_desc: "Highest price first",
};

const QUANTITIES = Array.from(
  { length: CART_MAX_QUANTITY },
  (_, index) => index + 1,
);

function parseOfferSort(value: string | null): OfferSort {
  return value === "price_desc" ? "price_desc" : "price_asc";
}

// The store URL (with its search, filters and sort) is passed by ProductCard. Anything else falls back to /store.
function storeReturnPath(state: unknown): string {
  const from = (state as { from?: unknown } | null)?.from;
  if (
    typeof from === "string" &&
    from.startsWith("/store") &&
    safeNextPath(from) === from
  )
    return from;
  return "/store";
}

type Notice = { message: string; showCartLink: boolean };

export function ProductPage() {
  const { slug = "" } = useParams();
  const location = useLocation();
  const [searchParams, setSearchParams] = useSearchParams();
  const sort = parseOfferSort(searchParams.get("sort"));
  const product = useProduct(slug);
  const offers = useOffers(slug, sort);
  const { addItem, itemCount } = useCart();
  const [notice, setNotice] = useState<Notice | null>(null);
  const backTo = storeReturnPath(location.state);

  useDocumentTitle(product.data?.name);

  if (product.isPending) {
    return <ProductSkeleton />;
  }

  if (product.isError) {
    if (product.error instanceof ApiError && product.error.status === 404) {
      return (
        <StatePanel
          variant="empty"
          title="Product not found"
          description="This product may have been removed."
          action={
            <Link to="/store" className={buttonStyles("secondary")}>
              Browse the store
            </Link>
          }
        />
      );
    }
    return (
      <StatePanel
        variant="error"
        title="We could not load this product."
        onRetry={() => void product.refetch()}
      />
    );
  }

  const item = product.data;

  const handleAdd = (offer: Offer, quantity: number) => {
    const result = addItem(
      {
        offerId: offer.id,
        productSlug: item.slug,
        productName: item.name,
        sellerName: offer.seller.name,
        unitPriceCents: offer.price_cents,
        currency: offer.currency,
      },
      quantity,
    );
    // Stays on the product page so the buyer can keep comparing offers.
    setNotice(
      result.added
        ? {
            message: `Added ${quantity} × ${item.name} from ${offer.seller.name} to your cart.`,
            showCartLink: true,
          }
        : {
            message:
              "Your cart is full. Remove an offer before adding another.",
            showCartLink: false,
          },
    );
  };

  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <BackLink to={backTo}>Back to store</BackLink>
        <Link
          to="/cart"
          className={`${buttonStyles("secondary")} min-h-11`}
          aria-label={`Go to cart, ${itemCount} ${itemCount === 1 ? "item" : "items"}`}
        >
          <IconShoppingCart size={18} stroke={1.5} aria-hidden="true" />
          Go to cart
          <span
            className="rounded-full bg-accent-400 px-2 text-xs font-bold text-ink"
            aria-hidden="true"
          >
            {itemCount}
          </span>
        </Link>
      </div>

      <div className="grid gap-8 md:grid-cols-[minmax(0,2fr)_minmax(0,3fr)]">
        <div className="flex flex-col gap-4">
          <ProductImage
            name={item.name}
            src={item.image_url}
            className="aspect-[4/3] w-full rounded-xl"
          />
          <ProductChips product={item} />
          <h1 className="text-3xl font-bold">{item.name}</h1>
          {item.msrp_cents !== null && (
            <p className="text-sm text-brand-100">
              Retail price{" "}
              <span className="line-through">
                {formatMoney(item.msrp_cents, item.currency)}
              </span>
            </p>
          )}
          <p className="whitespace-pre-line text-brand-100">
            {item.description}
          </p>
        </div>

        <section
          aria-labelledby="offers-heading"
          className="flex min-w-0 flex-col gap-4"
        >
          <div className="flex flex-wrap items-end justify-between gap-3">
            <div>
              <h2 id="offers-heading" className="text-xl font-bold">
                Seller offers
              </h2>
              {offers.data && (
                <p className="text-sm text-brand-100">
                  {offers.data.length}{" "}
                  {offers.data.length === 1 ? "offer" : "offers"}
                </p>
              )}
            </div>
            <label className="flex items-center gap-2 text-sm font-medium text-white">
              Sort
              <Select
                value={sort}
                onChange={(event) =>
                  setSearchParams({ sort: parseOfferSort(event.target.value) })
                }
              >
                {(Object.keys(OFFER_SORT_LABELS) as OfferSort[]).map(
                  (value) => (
                    <option key={value} value={value}>
                      {OFFER_SORT_LABELS[value]}
                    </option>
                  ),
                )}
              </Select>
            </label>
          </div>

          <div
            role="status"
            aria-live="polite"
            className="flex min-h-6 flex-wrap items-center gap-3 text-sm font-medium text-accent-300"
          >
            {notice && (
              <>
                <span>{notice.message}</span>
                {notice.showCartLink && (
                  <Link
                    to="/cart"
                    className="inline-flex min-h-11 items-center gap-1 font-semibold text-white underline underline-offset-4"
                  >
                    View cart
                    <IconArrowRight size={16} stroke={1.5} aria-hidden="true" />
                  </Link>
                )}
              </>
            )}
          </div>

          {renderOffers(item)}
        </section>
      </div>
    </div>
  );

  function renderOffers(current: ProductDetail) {
    if (offers.isPending) {
      return (
        <ul className="flex flex-col gap-3">
          {[0, 1, 2].map((index) => (
            <li key={index}>
              <Skeleton className="h-20 w-full rounded-xl" />
            </li>
          ))}
        </ul>
      );
    }

    if (offers.isError) {
      return (
        <StatePanel
          variant="error"
          title="We could not load seller offers."
          onRetry={() => void offers.refetch()}
        />
      );
    }

    if (offers.data.length === 0) {
      return (
        <StatePanel
          variant="empty"
          title="No offers yet"
          description={`${current.name} has no seller offers at the moment.`}
        />
      );
    }

    return (
      <ul className="flex flex-col gap-3">
        {offers.data.map((offer) => (
          <OfferRow key={offer.id} offer={offer} onAdd={handleAdd} />
        ))}
      </ul>
    );
  }
}

function OfferRow({
  offer,
  onAdd,
}: {
  offer: Offer;
  onAdd: (offer: Offer, quantity: number) => void;
}) {
  const [quantity, setQuantity] = useState(1);

  return (
    <li className="flex flex-col gap-3 rounded-xl bg-white p-4 text-ink shadow-sm sm:flex-row sm:items-center sm:justify-between">
      <div>
        <p className="font-semibold">{offer.seller.name}</p>
        <p
          className={
            offer.in_stock
              ? "text-sm font-medium text-success-700"
              : "text-sm font-medium text-danger-600"
          }
        >
          {offer.in_stock ? "In stock" : "Sold out"}
        </p>
      </div>
      <div className="flex flex-wrap items-center gap-3">
        <p className="text-xl font-bold text-brand-800">
          {formatMoney(offer.price_cents, offer.currency)}
        </p>
        <Select
          aria-label={`Quantity from ${offer.seller.name}`}
          className="w-20"
          value={quantity}
          disabled={!offer.in_stock}
          onChange={(event) => setQuantity(Number(event.target.value))}
        >
          {QUANTITIES.map((value) => (
            <option key={value} value={value}>
              {value}
            </option>
          ))}
        </Select>
        <Button
          disabled={!offer.in_stock}
          onClick={() => onAdd(offer, quantity)}
        >
          {offer.in_stock ? "Add to cart" : "Sold out"}
          {offer.in_stock && (
            <span className="sr-only"> from {offer.seller.name}</span>
          )}
        </Button>
      </div>
    </li>
  );
}

function ProductSkeleton() {
  return (
    <div
      className="grid gap-8 md:grid-cols-[minmax(0,2fr)_minmax(0,3fr)]"
      aria-busy="true"
    >
      <div className="flex flex-col gap-4">
        <Skeleton className="aspect-[4/3] w-full rounded-xl" />
        <Skeleton className="h-8 w-3/4" />
        <Skeleton className="h-4 w-full" />
      </div>
      <div className="flex flex-col gap-3">
        <Skeleton className="h-6 w-40" />
        <Skeleton className="h-20 w-full rounded-xl" />
        <Skeleton className="h-20 w-full rounded-xl" />
      </div>
    </div>
  );
}
