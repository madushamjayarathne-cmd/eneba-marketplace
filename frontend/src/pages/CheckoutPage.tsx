import { useRef, useState, type FormEvent } from "react";
import { Link, useNavigate } from "react-router";
import { ApiError } from "../api/client";
import { useCheckout } from "../api/queries";
import type { CheckoutRequest } from "../api/types";
import { useCart } from "../cart/useCart";
import { StatePanel } from "../components/ui/StatePanel";
import { BackLink } from "../components/ui/BackLink";
import { buttonStyles } from "../components/ui/buttonStyles";
import { cn } from "../lib/cn";
import { formatMoney } from "../lib/money";
import { useDocumentTitle } from "../lib/useDocumentTitle";

// Test card tokens understood by the backend payment simulator. Only the approved token succeeds.
const PAYMENT_OPTIONS = [
  {
    token: "tok_test_approved",
    label: "Approve payment",
    hint: "Simulated card. The order completes and digital keys are allocated.",
  },
  {
    token: "tok_test_declined",
    label: "Decline payment",
    hint: "Simulated card. The payment provider declines the charge.",
  },
] as const;

function checkoutErrorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.status === 401)
      return "Your session has expired. Log in again to continue.";
    if (error.status === 402)
      return "Your payment was declined. Choose the approved option and try again.";
    if (error.status === 409 && error.code === "INSUFFICIENT_STOCK") {
      return "Some items are no longer available in the quantity you chose. Review your cart and try again.";
    }
    if (error.status < 500) return error.message;
  }
  return "We could not complete your order. Please try again.";
}

export function CheckoutPage() {
  useDocumentTitle("Checkout");
  const navigate = useNavigate();
  const { lines, subtotal, clear } = useCart();
  const checkout = useCheckout();
  const [cardToken, setCardToken] = useState<string>(PAYMENT_OPTIONS[0].token);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  // A retry of the same cart and payment choice reuses its key, so a double click or a retry after a network
  // error cannot create a second order. Declines and conflicts clear the key so the next attempt is a new request.
  const idempotency = useRef<{ signature: string; key: string } | null>(null);

  if (lines.length === 0) {
    return (
      <div className="flex flex-col gap-6">
        <h1 className="text-3xl font-bold">Checkout</h1>
        <StatePanel
          variant="empty"
          title="Your cart is empty"
          description="Add digital keys to your cart before checking out."
          action={
            <Link to="/store" className={buttonStyles()}>
              Browse the store
            </Link>
          }
        />
      </div>
    );
  }

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (checkout.isPending) return;

    const request: CheckoutRequest = {
      items: lines.map((line) => ({
        offer_id: line.offerId,
        quantity: line.quantity,
      })),
      payment: { method: "card", card_token: cardToken },
    };
    const signature = JSON.stringify(request);
    const key =
      idempotency.current?.signature === signature
        ? idempotency.current.key
        : crypto.randomUUID();
    idempotency.current = { signature, key };
    setErrorMessage(null);

    try {
      const { order } = await checkout.mutateAsync({
        request,
        idempotencyKey: key,
      });
      idempotency.current = null;
      clear();
      navigate(`/orders/${encodeURIComponent(order.id)}`, {
        replace: true,
        state: { placed: true },
      });
    } catch (error) {
      if (
        error instanceof ApiError &&
        (error.status === 402 || error.status === 409)
      ) {
        idempotency.current = null;
      }
      setErrorMessage(checkoutErrorMessage(error));
    }
  };

  return (
    <div className="flex flex-col gap-6">
      <BackLink to="/cart">Back to cart</BackLink>
      <div className="grid gap-8 lg:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]">
        <section
          aria-labelledby="checkout-heading"
          className="flex min-w-0 flex-col gap-6"
        >
          <h1 id="checkout-heading" className="text-3xl font-bold">
            Checkout
          </h1>
          <form
            onSubmit={handleSubmit}
            aria-busy={checkout.isPending}
            className="flex flex-col gap-6 rounded-xl bg-white p-6 text-ink shadow-md"
          >
            <fieldset className="flex flex-col gap-3">
              <legend className="text-lg font-bold">Simulated payment</legend>
              <p className="text-sm text-muted">
                This demo does not take real payments. Choose the outcome to
                simulate.
              </p>
              {PAYMENT_OPTIONS.map((option) => (
                <label
                  key={option.token}
                  className="flex cursor-pointer items-start gap-3 rounded-lg border border-brand-100 p-3 has-[:checked]:border-brand-700 has-[:checked]:bg-brand-100"
                >
                  <input
                    type="radio"
                    name="payment"
                    value={option.token}
                    checked={cardToken === option.token}
                    onChange={() => setCardToken(option.token)}
                    className="mt-1 h-4 w-4 accent-brand-700"
                  />
                  <span>
                    <span className="block font-semibold">{option.label}</span>
                    <span className="block text-sm text-muted">
                      {option.hint}
                    </span>
                  </span>
                </label>
              ))}
            </fieldset>

            {errorMessage && (
              <p
                role="alert"
                className="rounded-lg bg-danger-50 p-3 text-sm font-medium text-danger-600"
              >
                {errorMessage}
              </p>
            )}

            <button
              type="submit"
              disabled={checkout.isPending}
              className={cn(buttonStyles(), "w-full")}
            >
              {checkout.isPending ? "Processing payment…" : "Place order"}
            </button>
          </form>
        </section>

        <aside
          aria-labelledby="summary-heading"
          className="h-fit rounded-xl bg-white p-6 text-ink shadow-md"
        >
          <h2 id="summary-heading" className="text-lg font-bold">
            Summary
          </h2>
          <ul className="mt-4 flex flex-col gap-3 text-sm">
            {lines.map((line) => (
              <li key={line.offerId} className="flex justify-between gap-3">
                <span>
                  {line.quantity} × {line.productName}
                </span>
                <span className="font-medium">
                  {formatMoney(
                    line.unitPriceCents * line.quantity,
                    line.currency,
                  )}
                </span>
              </li>
            ))}
          </ul>
          <p className="mt-4 flex justify-between gap-3 border-t border-brand-100 pt-4 font-bold">
            <span>Estimated total</span>
            <span>
              {subtotal
                ? formatMoney(subtotal.cents, subtotal.currency)
                : "Calculated at checkout"}
            </span>
          </p>
          <p className="mt-3 text-xs text-muted">
            Final prices are recalculated on the server.{" "}
            <Link to="/cart" className="underline underline-offset-4">
              Edit cart
            </Link>
          </p>
        </aside>
      </div>
    </div>
  );
}
