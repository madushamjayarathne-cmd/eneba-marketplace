import { cn } from '../../lib/cn'

export type ButtonVariant = 'primary' | 'secondary' | 'ghost'

const BASE =
  'inline-flex min-h-11 items-center justify-center gap-2 rounded-lg px-4 py-2 font-semibold transition-colors disabled:cursor-not-allowed disabled:opacity-50'

const VARIANTS: Record<ButtonVariant, string> = {
  primary: 'bg-accent-400 text-ink hover:bg-accent-300',
  secondary: 'border border-white/60 text-white hover:bg-white/10',
  ghost: 'text-white underline-offset-4 hover:underline',
}

// Shared by <Button> and link-styled actions so both look identical.
export function buttonStyles(variant: ButtonVariant = 'primary'): string {
  return cn(BASE, VARIANTS[variant])
}
