import { useState } from 'react'
import { cn } from '../../lib/cn'

interface ProductImageProps {
  name: string
  src: string | null
  className?: string
}

// The name is shown next to the image, so the image itself is decorative. Fixed dimensions prevent layout shift.
export function ProductImage({ name, src, className }: ProductImageProps) {
  const [failed, setFailed] = useState(false)

  if (!src || failed) {
    return (
      <div
        aria-hidden="true"
        className={cn('flex aspect-[4/3] w-full items-center justify-center bg-brand-100 text-4xl font-bold text-brand-700', className)}
      >
        {name.charAt(0).toUpperCase()}
      </div>
    )
  }

  return (
    <img
      src={src}
      alt=""
      width={640}
      height={480}
      loading="lazy"
      referrerPolicy="no-referrer"
      onError={() => setFailed(true)}
      className={cn('aspect-[4/3] w-full object-cover', className)}
    />
  )
}
