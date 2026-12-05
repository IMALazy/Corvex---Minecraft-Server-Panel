import { useState } from 'react'

interface BrandMarkProps {
  size?: 'sm' | 'lg'
}

export function BrandMark({ size = 'sm' }: BrandMarkProps) {
  const [failed, setFailed] = useState(false)
  const sizeClass = size === 'lg' ? 'h-12 w-12' : 'h-8 w-8'

  return (
    <span className={`${sizeClass} inline-flex shrink-0 items-center justify-center overflow-hidden rounded`} aria-hidden={!failed}>
      {!failed && (
        <img
          src="/brand/corvex-logo.svg"
          alt=""
          className="h-full w-full object-contain"
          onError={() => setFailed(true)}
        />
      )}
    </span>
  )
}
