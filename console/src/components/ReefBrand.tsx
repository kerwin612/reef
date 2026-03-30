import { useId } from 'react'
import { cn } from '@/lib/utils'

type ReefBrandProps = {
  className?: string
  markClassName?: string
  titleClassName?: string
  title?: string
}

export function ReefBrand({
  className,
  markClassName,
  titleClassName,
  title = 'Reef Console',
}: ReefBrandProps) {
  const brandId = useId()
  const bgGradientId = `${brandId}-bg`
  const coralGradientId = `${brandId}-coral`

  return (
    <div className={cn('flex min-w-0 items-center gap-3', className)}>
      <svg
        viewBox="0 0 200 200"
        aria-hidden="true"
        className={cn('size-8 shrink-0', markClassName)}
      >
        <defs>
          <linearGradient id={bgGradientId} x1="0%" y1="0%" x2="100%" y2="100%">
            <stop offset="0%" stopColor="#0f766e" />
            <stop offset="100%" stopColor="#155e75" />
          </linearGradient>
          <linearGradient id={coralGradientId} x1="0%" y1="0%" x2="100%" y2="100%">
            <stop offset="0%" stopColor="#fb7185" />
            <stop offset="100%" stopColor="#f97316" />
          </linearGradient>
        </defs>
        <rect x="0" y="0" width="200" height="200" rx="44" fill={`url(#${bgGradientId})`} />
        <circle cx="58" cy="56" r="18" fill="#67e8f9" fillOpacity="0.9" />
        <path
          d="M38 146c20-34 29-55 30-90"
          fill="none"
          stroke={`url(#${coralGradientId})`}
          strokeWidth="14"
          strokeLinecap="round"
        />
        <path
          d="M70 112c20-18 31-38 36-70"
          fill="none"
          stroke={`url(#${coralGradientId})`}
          strokeWidth="12"
          strokeLinecap="round"
        />
        <path
          d="M66 138c14-12 28-22 48-32"
          fill="none"
          stroke={`url(#${coralGradientId})`}
          strokeWidth="11"
          strokeLinecap="round"
        />
        <path
          d="M86 160c18-10 36-16 72-18"
          fill="none"
          stroke={`url(#${coralGradientId})`}
          strokeWidth="12"
          strokeLinecap="round"
        />
        <path
          d="M124 116c11-20 15-42 16-68"
          fill="none"
          stroke={`url(#${coralGradientId})`}
          strokeWidth="10"
          strokeLinecap="round"
        />
        <path
          d="M122 136c14-12 27-18 46-20"
          fill="none"
          stroke={`url(#${coralGradientId})`}
          strokeWidth="10"
          strokeLinecap="round"
        />
        <path
          d="M116 170c22-6 40-4 58 4"
          fill="none"
          stroke={`url(#${coralGradientId})`}
          strokeWidth="11"
          strokeLinecap="round"
        />
        <path
          d="M28 176c52-14 98-12 148 10"
          fill="none"
          stroke="#bae6fd"
          strokeWidth="8"
          strokeLinecap="round"
          strokeOpacity="0.7"
        />
      </svg>
      <span className={cn('truncate text-lg font-semibold leading-none', titleClassName)}>{title}</span>
    </div>
  )
}
