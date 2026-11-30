import type { ReactNode } from "react";
import { IconArrowLeft } from "@tabler/icons-react";
import { Link } from "react-router";
import { cn } from "../../lib/cn";

interface BackLinkProps {
  // Explicit fallback route. Browser history is not used, so the target is always predictable.
  to: string;
  children: ReactNode;
  className?: string;
}

export function BackLink({ to, children, className }: BackLinkProps) {
  return (
    <Link
      to={to}
      className={cn(
        "inline-flex min-h-11 w-fit items-center gap-2 rounded-lg px-2 text-sm font-semibold text-brand-100 underline-offset-4 hover:text-white hover:underline",
        className,
      )}
    >
      <IconArrowLeft size={18} stroke={1.5} aria-hidden="true" />
      {children}
    </Link>
  );
}
