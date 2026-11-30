import { IconArrowRight, IconTrash } from "@tabler/icons-react";
import { Link } from "react-router";
import { CART_MAX_QUANTITY } from "../cart/cartState";
import { useCart } from "../cart/useCart";
import { BackLink } from "../components/ui/BackLink";
import { Select } from "../components/ui/Input";
import { StatePanel } from "../components/ui/StatePanel";
import { buttonStyles } from "../components/ui/buttonStyles";
import { formatMoney } from "../lib/money";
import { useDocumentTitle } from "../lib/useDocumentTitle";

const QUANTITIES = Array.from(
  { length: CART_MAX_QUANTITY },
  (_, index) => index + 1,
);

export function CartPage() {
  useDocumentTitle("Cart");
  const { lines, itemCount, subtotal, setQuantity, removeItem } = useCart();

  if (lines.length === 0) {
    return (
      <div className="flex flex-col gap-6">
        <h1 className="text-3xl font-bold">Cart</h1>
        <StatePanel
          variant="empty"
          title="Your cart is empty"
          description="Find digital keys in the store and add them here."
          action={
            <Link to="/store" className={buttonStyles()}>
              Browse the store
            </Link>
          }
        />
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-6">
      <BackLink to="/store">Continue shopping</BackLink>
      <div className="grid gap-8 lg:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]">
        <section
          aria-labelledby="cart-heading"
          className="flex min-w-0 flex-col gap-4"
        >
          <h1 id="cart-heading" className="text-3xl font-bold">
            Cart{" "}
            <span className="text-lg font-medium text-brand-100">
              ({itemCount} {itemCount === 1 ? "item" : "items"})
            </span>
          </h1>
          <ul className="flex flex-col gap-3">
            {lines.map((line) => (
              <li
                key={line.offerId}
                className="flex flex-col gap-3 rounded-xl bg-white p-4 text-ink shadow-sm sm:flex-row sm:items-center sm:justify-between"
              >
                <div className="min-w-0">
                  <Link
                    to={`/products/${encodeURIComponent(line.productSlug)}`}
                    className="font-semibold underline-offset-4 hover:underline"
                  >
                    {line.productName}
                  </Link>
                  <p className="text-sm text-muted">
                    Seller: {line.sellerName}
                  </p>
                  <p className="text-sm text-muted">
                    {formatMoney(line.unitPriceCents, line.currency)} each
                  </p>
                </div>
                <div className="flex flex-wrap items-center gap-3">
                  <Select
                    aria-label={`Quantity for ${line.productName} from ${line.sellerName}`}
                    className="w-20"
                    value={line.quantity}
                    onChange={(event) =>
                      setQuantity(line.offerId, Number(event.target.value))
                    }
                  >
                    {QUANTITIES.map((value) => (
                      <option key={value} value={value}>
                        {value}
                      </option>
                    ))}
                  </Select>
                  <p className="min-w-24 text-right font-bold text-brand-800">
                    {formatMoney(
                      line.unitPriceCents * line.quantity,
                      line.currency,
                    )}
                  </p>
                  <button
                    type="button"
                    onClick={() => removeItem(line.offerId)}
                    className="inline-flex min-h-11 items-center gap-1.5 rounded-lg px-3 text-sm font-semibold text-danger-600 underline underline-offset-4 hover:bg-danger-50"
                  >
                    <IconTrash size={16} stroke={1.5} aria-hidden="true" />
                    Remove
                    <span className="sr-only">
                      {" "}
                      {line.productName} from {line.sellerName}
                    </span>
                  </button>
                </div>
              </li>
            ))}
          </ul>
        </section>

        <aside
          aria-labelledby="summary-heading"
          className="h-fit rounded-xl bg-white p-6 text-ink shadow-md"
        >
          <h2 id="summary-heading" className="text-lg font-bold">
            Order summary
          </h2>
          <dl className="mt-4 flex flex-col gap-2 text-sm">
            <div className="flex justify-between gap-4">
              <dt>Items</dt>
              <dd>{itemCount}</dd>
            </div>
            <div className="flex justify-between gap-4 text-base font-bold">
              <dt>Estimated total</dt>
              <dd>
                {subtotal
                  ? formatMoney(subtotal.cents, subtotal.currency)
                  : "Calculated at checkout"}
              </dd>
            </div>
          </dl>
          <p className="mt-4 text-xs text-muted">
            Prices are saved from when you added each offer. Checkout
            recalculates every price on the server before payment.
          </p>
          <Link
            to="/checkout"
            className={`${buttonStyles()} mt-6 w-full text-base`}
          >
            Proceed to checkout
            <IconArrowRight size={18} stroke={1.5} aria-hidden="true" />
          </Link>
        </aside>
      </div>
    </div>
  );
}
