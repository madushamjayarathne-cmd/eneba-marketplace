import type { OrderStatus } from "../../api/types";
import { cn } from "../../lib/cn";

const STATUS_STYLES: Record<OrderStatus, { label: string; className: string }> =
  {
    pending: { label: "Processing", className: "bg-accent-300/30 text-ink" },
    paid: { label: "Paid", className: "bg-brand-100 text-brand-800" },
    fulfilled: {
      label: "Order placed",
      className: "bg-success-50 text-success-700",
    },
    failed: { label: "Failed", className: "bg-danger-50 text-danger-600" },
  };

// The text label carries the meaning, so colour is never the only signal.
export function OrderStatusBadge({ status }: { status: OrderStatus }) {
  const style = STATUS_STYLES[status];
  return (
    <span
      className={cn(
        "inline-flex rounded-full px-3 py-1 text-xs font-semibold",
        style.className,
      )}
    >
      {style.label}
    </span>
  );
}
