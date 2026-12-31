/*
Copyright (C) 2023-2026 QuantumNous — Sspacee wallet purchase CTA
*/
import { ArrowRight, ExternalLink } from 'lucide-react'
import { Trans, useTranslation } from 'react-i18next'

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
    return <Skeleton className='h-48 w-full rounded-2xl sm:h-44' />
  }

  if (links.length === 0) {
    return null
  }

  const primary = links[0]

  return (
    <section
      aria-label={t('Xianyu purchase flow title')}
      className='relative overflow-hidden rounded-2xl border-[3px] border-red-600 bg-gradient-to-br from-red-50 via-orange-50 to-white p-4 shadow-lg shadow-red-500/20 ring-2 ring-red-500/40 sm:p-6 dark:border-red-500 dark:from-red-950/40 dark:via-background dark:to-orange-950/30'
    >
      <div className='pointer-events-none absolute -right-10 -top-10 h-36 w-36 rounded-full bg-red-500/25 blur-2xl' />
      <p className='relative mb-3 inline-flex items-center rounded-md border border-red-600 bg-red-600 px-3 py-1 text-sm font-bold tracking-wide text-white shadow-sm'>
        {t('Xianyu banner alert badge')}
      </p>
      <div className='relative flex flex-col gap-4 lg:flex-row lg:items-stretch lg:justify-between lg:gap-8'>
        <div className='min-w-0 flex-1 space-y-3'>
          <p className='text-sm font-semibold text-red-700 dark:text-red-400'>
            {t('Xianyu banner eyebrow')}
          </p>
          <h2 className='text-2xl font-extrabold leading-tight text-foreground sm:text-3xl'>
            <span className='text-red-600 dark:text-red-500'>
              {t('Xianyu banner title highlight')}
            </span>
            {t('Xianyu banner title rest')}
          </h2>
          <p className='rounded-lg border border-red-200 bg-white/90 px-3 py-2 text-base font-medium text-red-700 dark:border-red-800 dark:bg-background/80 dark:text-red-400'>
            {t('Xianyu banner notice red')}
          </p>
          <ol className='list-none space-y-2 text-sm sm:text-base'>
            <li className='flex gap-2'>
              <span className='flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-red-600 text-xs font-bold text-white'>
                1
              </span>
              <span>
                <Trans
                  t={t}
                  i18nKey='Xianyu banner step 1'
                  components={{
                    red: (
                      <span className='font-bold text-red-600 dark:text-red-500' />
                    ),
                  }}
                />
              </span>
            </li>
            <li className='flex gap-2'>
              <span className='flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-red-600 text-xs font-bold text-white'>
                2
              </span>
              <span>
                <Trans
                  t={t}
                  i18nKey='Xianyu banner step 2'
                  components={{
                    red: (
                      <span className='font-bold text-red-600 dark:text-red-500' />
                    ),
                  }}
                />
              </span>
            </li>
            <li className='flex gap-2'>
              <span className='flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-red-600 text-xs font-bold text-white'>
                3
              </span>
              <span>
                <Trans
                  t={t}
                  i18nKey='Xianyu banner step 3'
                  components={{
                    red: (
                      <span className='font-bold text-red-600 dark:text-red-500' />
                    ),
                  }}
                />
              </span>
            </li>
          </ol>
        </div>
        <div className='flex w-full shrink-0 flex-col justify-center gap-2 lg:w-[min(100%,320px)]'>
          <p className='text-center text-sm font-bold text-red-600 lg:text-left dark:text-red-500'>
            {t('Xianyu banner cta hint')}
          </p>
          <Button
            asChild
            size='lg'
            className='h-16 w-full border-2 border-red-800 bg-red-600 text-lg font-extrabold text-white shadow-lg hover:bg-red-700 sm:text-xl'
          >
            <a
              href={primary.url}
              target='_blank'
              rel='noopener noreferrer'
              className='inline-flex items-center justify-center gap-2'
            >
              {primary.label || t('Xianyu buy CNY30')}
              <ExternalLink className='h-6 w-6 shrink-0' />
            </a>
          </Button>
          {links.length > 1 ? (
            <ul className='flex flex-wrap justify-center gap-2 text-sm lg:justify-start'>
              {links.slice(1).map((link) => (
                <li key={link.sku || link.url}>
                  <a
                    href={link.url}
                    target='_blank'
                    rel='noopener noreferrer'
                    className='font-bold text-red-600 underline underline-offset-4 hover:text-red-700 dark:text-red-400'
                  >
                    {link.label || link.sku}
                  </a>
                </li>
              ))}
            </ul>
          ) : null}
          <p className='flex items-center justify-center gap-1 text-center text-xs font-medium text-red-700 lg:justify-start dark:text-red-400'>
            <ArrowRight className='h-3.5 w-3.5 shrink-0' />
            {t('Xianyu banner after pay')}
          </p>
        </div>
      </div>
    </section>
  )
}