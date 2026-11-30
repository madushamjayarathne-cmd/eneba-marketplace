import { useEffect, useState } from "react";
import {
  IconArrowLeft,
  IconCheck,
  IconCircleCheck,
  IconCopy,
  IconKey,
} from "@tabler/icons-react";
import { Link, useLocation, useParams } from "react-router";
import { ApiError } from "../api/client";
import { useOrder } from "../api/queries";
import { OrderStatusBadge } from "../components/orders/OrderStatusBadge";
import { ProductImage } from "../components/product/ProductImage";
import { BackLink } from "../components/ui/BackLink";
import { Button } from "../components/ui/Button";
import { Skeleton } from "../components/ui/Skeleton";
import { StatePanel } from "../components/ui/StatePanel";
import { buttonStyles } from "../components/ui/buttonStyles";
import { formatDateTime } from "../lib/format";
import { formatMoney } from "../lib/money";
import { useDocumentTitle } from "../lib/useDocumentTitle";

const COPIED_FEEDBACK_MS = 2000;

// Keys arrive only in the owner's response and are kept in memory, never in storage.
function KeyList({
  keys,
  productName,
}: {
  keys: string[];
  productName: string;
}) {
  const [copiedKey, setCopiedKey] = useState<string | null>(null);

  useEffect(() => {
    if (copiedKey === null) return;
    const timer = window.setTimeout(
      () => setCopiedKey(null),
      COPIED_FEEDBACK_MS,
    );
    return () => window.clearTimeout(timer);
  }, [copiedKey]);

  if (keys.length === 0) {
    return (
      <p className="text-sm text-muted">
        Keys for this item are not available yet.
      </p>
    );
  }

  const copy = async (key: string) => {
    try {
      await navigator.clipboard.writeText(key);
      setCopiedKey(key);
    } catch {
      setCopiedKey(null);
    }
  };

  return (
    <ul className="flex flex-col gap-3">
      {keys.map((key, index) => (
        <li
          key={key}
          className="flex min-w-0 flex-col gap-3 rounded-lg border border-brand-100 bg-brand-100/60 p-3 sm:flex-row sm:items-center sm:justify-between"
        >
          <code className="min-w-0 flex-1 break-all font-mono text-sm text-ink">
            {key}
          </code>
          <Button className="min-h-11 shrink-0" onClick={() => void copy(key)}>
            {copiedKey === key ? (
              <IconCheck size={18} stroke={1.5} aria-hidden="true" />
            ) : (
              <IconCopy size={18} stroke={1.5} aria-hidden="true" />
            )}
            {copiedKey === key ? "Copied!" : "Copy"}
            <span className="sr-only">
              {" "}
              key {index + 1} for {productName}
            </span>
          </Button>
        </li>
      ))}
    </ul>
  );
}

export function OrderDetailPage() {
  const { id = "" } = useParams();
  const location = useLocation();
  const order = useOrder(id);
  useDocumentTitle(order.data ? `Order ${order.data.id}` : "Order");
  // Set only by checkout. The heading still needs a server-confirmed paid or fulfilled status, so a refresh or stale state cannot fake success.
  const justPlaced =
    (location.state as { placed?: unknown } | null)?.placed === true;

  if (order.isPending) {
    return (
      <div
        role="status"
        aria-label="Loading order"
        className="flex flex-col gap-4"
      >
        <Skeleton className="h-10 w-64" />
        <Skeleton className="h-48" />
      </div>
    );
  }

  if (order.isError) {
    if (order.error instanceof ApiError && order.error.status === 404) {
      return (
        <StatePanel
          variant="empty"
          title="Order not found."
          description="Check the link or return to your orders."
          action={
            <Link to="/orders" className={buttonStyles("secondary")}>
              <IconArrowLeft size={18} stroke={1.5} aria-hidden="true" />
              Back to orders
            </Link>
          }
        />
      );
    }
    return (
      <StatePanel
        variant="error"
        title="This order could not load."
        description="Check your connection and try again."
        onRetry={() => void order.refetch()}
      />
    );
  }

  const data = order.data;
  const isConfirmed = data.status === "paid" || data.status === "fulfilled";
  const showConfirmation = justPlaced && isConfirmed;

  return (
    <article aria-labelledby="order-heading" className="flex flex-col gap-6">
      <BackLink to="/orders">Back to my orders</BackLink>

      {showConfirmation && (
        <section
          aria-labelledby="confirmation-heading"
          className="flex flex-col items-center gap-4 rounded-xl bg-white p-6 text-center text-ink shadow-md sm:p-8"
        >
          <IconCircleCheck
            size={56}
            stroke={1.5}
            className="text-success-700"
            aria-hidden="true"
          />
          <div className="flex flex-col gap-2">
            <h2 id="confirmation-heading" className="text-3xl font-bold">
              Order placed successfully!
            </h2>
            <p className="text-brand-800">
              Thank you for your purchase. Your digital keys are available below
              once fulfillment is complete.
            </p>
          </div>
          <div className="flex flex-col gap-3 sm:flex-row">
            <Link to="/store" className={buttonStyles("primary")}>
              Shop more
            </Link>
            <Link to="/orders" className={buttonStyles("secondary")}>
              My orders
            </Link>
          </div>
        </section>
      )}

      <header className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="min-w-0">
          <h1 id="order-heading" className="text-3xl font-bold">
            Order details
          </h1>
          <p className="mt-1 break-all text-sm text-brand-100">
            Order reference {data.id} · placed {formatDateTime(data.created_at)}
          </p>
        </div>
        <OrderStatusBadge status={data.status} />
      </header>

      {data.status === "pending" && (
        <p
          role="status"
          className="rounded-xl bg-accent-300/20 p-4 text-sm text-white"
        >
          Your payment is being processed and keys are being allocated. This
          page updates automatically.
        </p>
      )}
      {data.status === "failed" && (
        <p
          role="alert"
          className="rounded-xl bg-danger-50 p-4 text-sm text-danger-600"
        >
          This payment was not completed, so no keys were issued.
        </p>
      )}

      <section aria-labelledby="items-heading" className="flex flex-col gap-4">
        <h2 id="items-heading" className="text-xl font-bold">
          Items
        </h2>
        <ul className="flex flex-col gap-4">
          {data.items.map((item) => (
            <li
              key={item.id}
              className="flex min-w-0 flex-col gap-4 rounded-xl bg-white p-4 text-ink shadow-sm"
            >
              <div className="flex min-w-0 gap-4">
                {item.image_url && (
                  <ProductImage
                    name={item.product_name}
                    src={item.image_url}
                    className="h-16 w-16 shrink-0 rounded-lg"
                  />
                )}
                <div className="flex min-w-0 flex-1 flex-col gap-1 sm:flex-row sm:items-start sm:justify-between">
                  <div className="min-w-0">
                    <p className="break-words font-semibold">
                      {item.product_name}
                    </p>
                    <p className="text-sm text-muted">
                      Seller: {item.seller_name} · Quantity: {item.quantity}
                    </p>
                    {data.status === "fulfilled" && item.keys.length > 0 && (
                      <p className="mt-1 inline-flex items-center gap-1.5 rounded-full bg-success-50 px-2.5 py-0.5 text-xs font-semibold text-success-700">
                        <IconKey size={16} stroke={1.5} aria-hidden="true" />
                        Digital key available
                      </p>
                    )}
                  </div>
                  <p className="shrink-0 font-bold text-brand-800">
                    {formatMoney(
                      item.unit_price_cents * item.quantity,
                      data.currency,
                    )}
                  </p>
                </div>
              </div>
              {data.status === "fulfilled" ? (
                <KeyList keys={item.keys} productName={item.product_name} />
              ) : (
                <p className="text-sm text-muted">
                  Digital keys appear here once the order is delivered.
                </p>
              )}
            </li>
          ))}
        </ul>
      </section>

      <p className="text-right text-lg font-bold">
        Total paid: {formatMoney(data.total_cents, data.currency)}
      </p>
    </article>
  );
}
