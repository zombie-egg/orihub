import type { ComponentProps } from 'react'
import { cn } from '@/lib/utils'
export function Card({ className, ...props }: ComponentProps<'div'>) {
  return (
    <div
      data-slot="card"
      className={cn('tw:relative tw:overflow-hidden tw:bg-white', className)}
      {...props}
    />
  )
}
export function CardContent({ className, ...props }: ComponentProps<'div'>) {
  return (
    <div
      data-slot="card-content"
      className={cn('tw:text-center', className)}
      {...props}
    />
  )
}
