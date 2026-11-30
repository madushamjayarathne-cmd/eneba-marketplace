import type { ButtonHTMLAttributes } from 'react'
import { cn } from '../../lib/cn'
import { buttonStyles, type ButtonVariant } from './buttonStyles'

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: ButtonVariant
}

export function Button({ variant = 'primary', className, type = 'button', ...props }: ButtonProps) {
  return <button type={type} className={cn(buttonStyles(variant), className)} {...props} />
}
