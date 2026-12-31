/*
Copyright (C) 2023-2026 QuantumNous — Sspacee wallet purchase CTA
*/
import { ArrowRight, ExternalLink } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'

import type { PurchaseLink } from '../types'

interface XianyuPurchaseBannerProps {
  purchaseLinks?: PurchaseLink[]
  topupLink?: string
  loading?: boolean
}

export function XianyuPurchaseBanner({
  purchaseLinks,
  topupLink,
  loading,
}: XianyuPurchaseBannerProps) {
  const { t } = useTranslation()

  const links: PurchaseLink[] =
    (purchaseLinks?.length ?? 0) > 0
      ? purchaseLinks!
      : topupLink
        ? [{ sku: 'topup', label: t('Xianyu buy CNY30'), url: topupLink }]
        : []

  if (loading) {
    return <Skeleton className='h-40 w-full rounded-2xl sm:h-36' />
  }

  if (links.length === 0) {
    return null
  }

  const primary = links[0]

  return (
    <section
      aria-label={t('Xianyu purchase flow title')}
      className='relative overflow-hidden rounded-2xl border-2 border-orange-500 bg-gradient-to-br from-orange-50 via-white to-amber-50 p-4 shadow-md ring-1 ring-orange-500/30 sm:p-6 dark:border-orange-400 dark:from-orange-950/80 dark:via-background dark:to-amber-950/50'
    >
      <div className='pointer-events-none absolute -right-8 -top-8 h-32 w-32 rounded-full bg-orange-400/20 blur-2xl' />
      <div className='relative flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between'>
        <div className='min-w-0 space-y-2'>
          <p className='text-xs font-bold uppercase tracking-wide text-orange-700 dark:text-orange-300'>
            {t('Xianyu banner eyebrow')}
          </p>
          <h2 className='text-xl font-bold leading-snug text-foreground sm:text-2xl'>
            {t('Xianyu banner title')}
          </h2>
          <p className='max-w-xl text-sm text-muted-foreground sm:text-base'>
            {t('Xianyu banner subtitle')}
          </p>
        </div>
        <div className='flex w-full shrink-0 flex-col gap-2 sm:w-auto sm:min-w-[280px]'>
          <Button
            asChild
            size='lg'
            className='h-14 w-full text-base font-bold shadow-lg sm:text-lg'
          >
            <a
              href={primary.url}
              target='_blank'
              rel='noopener noreferrer'
              className='inline-flex items-center justify-center gap-2'
            >
              {primary.label || t('Xianyu buy CNY30')}
              <ExternalLink className='h-5 w-5 shrink-0' />
            </a>
          </Button>
          {links.length > 1 ? (
            <ul className='flex flex-wrap gap-2 text-sm'>
              {links.slice(1).map((link) => (
                <li key={link.sku || link.url}>
                  <a
                    href={link.url}
                    target='_blank'
                    rel='noopener noreferrer'
                    className='font-medium text-orange-700 underline-offset-4 hover:underline dark:text-orange-300'
                  >
                    {link.label || link.sku}
                  </a>
                </li>
              ))}
            </ul>
          ) : null}
          <p className='flex items-center gap-1 text-xs text-muted-foreground'>
            <ArrowRight className='h-3.5 w-3.5 shrink-0' />
            {t('Xianyu banner after pay')}
          </p>
        </div>
      </div>
    </section>
  )
}