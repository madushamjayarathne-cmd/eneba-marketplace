import { useState, type InputHTMLAttributes } from 'react'
import { IconEye, IconEyeOff } from '@tabler/icons-react'
import { cn } from '../../lib/cn'
import { Input } from './Input'

// The toggle is a real button with aria-pressed, so screen readers announce the current visibility.
export function PasswordInput({ className, ...props }: InputHTMLAttributes<HTMLInputElement>) {
  const [visible, setVisible] = useState(false)
  return (
    <div className="relative">
      <Input {...props} type={visible ? 'text' : 'password'} className={cn('w-full pr-12', className)} />
      <button
        type="button"
        aria-label={visible ? 'Hide password' : 'Show password'}
        aria-pressed={visible}
        onClick={() => setVisible((v) => !v)}
        className="absolute right-1 top-1/2 grid size-9 -translate-y-1/2 place-items-center rounded-md text-muted hover:bg-brand-100 hover:text-ink focus-visible:outline-brand-700"
      >
        {visible ? (
          <IconEyeOff size={18} stroke={1.5} aria-hidden="true" />
        ) : (
          <IconEye size={18} stroke={1.5} aria-hidden="true" />
        )}
      </button>
    </div>
  )
}
