import { ArrowUpRight, ChevronRight } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
} from '@/components/ui/dialog'
import { getLobeIcon } from '@/lib/lobe-icon'

import { categories, reviewed, type Entry } from './catalog'

function Rates({ item }: { item: Entry }) {
  const { t } = useTranslation()
  const { quote: q, beta } = item
  if (beta) {
    return (
      <div className='text-muted-foreground text-xs'>
        {t('Reference rates · 480p / 720p · CNY per million tokens')}
        <div className='mt-2 flex flex-wrap gap-x-5'>
          {[
            [t('With video input'), beta.video],
            [t('Without video input'), beta.other],
          ].map(([key, value]) => (
            <span key={key}>
              {key}{' '}
              <strong className='text-foreground text-lg'>¥{value}</strong>
            </span>
          ))}
        </div>
      </div>
    )
  }
  if (!q) return <span>{t('View account rates')}</span>
  return (
    <div className='text-muted-foreground text-xs'>
      {t('Official list price')} · {t(q.unit)}
      <div className='mt-2 flex flex-wrap items-baseline gap-x-2'>
        {q.output && t('Input')}
        <strong className='text-foreground text-lg'>${q.price}</strong>
        {q.output && (
          <>
            {t('Output')}
            <strong className='text-foreground text-lg'>${q.output}</strong>
          </>
        )}
      </div>
    </div>
  )
}

const statusColor = {
  'No resources': 'bg-muted',
  Available: 'bg-emerald-500/10 text-emerald-600',
  'Private beta': 'bg-primary/10 text-primary',
}
export function ModelCatalog({
  items,
  search,
  clear,
  open,
}: {
  items: Entry[]
  search: string
  clear: () => void
  open: (id: string) => void
}) {
  const { t } = useTranslation()
  const [category, setCategory] = useState('')
  const [provider, setProvider] = useState('')
  const [status, setStatus] = useState('')
  const [selected, select] = useState<Entry>()
  const [limit, setLimit] = useState(18)
  const describe = (item: Entry) =>
    [
      t(item.category),
      item.quote?.source === 'ali' && t('International'),
      item.quote?.source === 'google' && t('Global'),
      item.quote?.spec ? t(item.quote.spec) : item.beta?.sizes,
    ]
      .filter(Boolean)
      .join(' · ')
  const matches = items.filter(
    (item) =>
      (!provider || provider === item.provider) &&
      (!status || status === item.status) &&
      search
        .trim()
        .toLowerCase()
        .split(/\s+/)
        .every((word) =>
          [item.id, item.name, item.provider, describe(item), t(item.status)]
            .join(' ')
            .toLowerCase()
            .includes(word)
        )
  )
  const results = matches.filter(
    (item) => !category || item.category === category
  )
  return (
    <section>
      <div className='directory-panel mb-5 flex flex-wrap items-center gap-2 p-4 text-sm'>
        {['', ...categories, 'Other'].map((key) => {
          const count = matches.filter((i) => !key || i.category === key).length
          if (key === 'Other' && !items.some((i) => i.category === key)) {
            return null
          }
          return (
            <button
              key={key}
              type='button'
              aria-pressed={category === key}
              onClick={() => {
                setCategory(key)
                setLimit(18)
              }}
              className='hover:bg-muted aria-pressed:bg-primary aria-pressed:text-primary-foreground cursor-pointer rounded-full px-4 py-2 font-medium'
            >
              {key ? t(key) : t('All')}{' '}
              <span className='text-xs opacity-75'>{count}</span>
            </button>
          )
        })}
        <div className='ml-auto flex flex-wrap gap-2'>
          <select
            aria-label={t('All providers')}
            className='bg-background max-w-full rounded-xl border p-2'
            value={provider}
            onChange={(e) => {
              setProvider(e.target.value)
              setLimit(18)
            }}
          >
            <option value=''>{t('All providers')}</option>
            {[...new Set(items.map((i) => i.provider))].sort().map((p) => (
              <option key={p}>{p}</option>
            ))}
          </select>
          <select
            aria-label={t('Resource status')}
            className='bg-background rounded-xl border p-2'
            value={status}
            onChange={(e) => {
              setStatus(e.target.value)
              setLimit(18)
            }}
          >
            <option value=''>{t('Resource status')}</option>
            {['Available', 'Private beta', 'No resources'].map((s) => (
              <option value={s} key={s}>
                {t(s)}
              </option>
            ))}
          </select>
        </div>
      </div>
      {!results.length && (
        <div className='directory-panel p-12 text-center'>
          {t('No models found')}{' '}
          <button
            type='button'
            className='text-primary cursor-pointer'
            onClick={() => {
              setCategory('')
              setProvider('')
              setStatus('')
              clear()
            }}
          >
            {t('Reset')}
          </button>
        </div>
      )}
      <div className='grid gap-4 md:grid-cols-2 xl:grid-cols-3'>
        {results.slice(0, limit).map((item) => (
          <button
            key={item.id}
            type='button'
            data-slot='card'
            className='directory-panel group flex min-w-0 cursor-pointer flex-col gap-4 p-5 text-left transition hover:-translate-y-0.5'
            onClick={() =>
              item.status === 'Available' ? open(item.id) : select(item)
            }
          >
            <div className='text-muted-foreground flex w-full items-center gap-2 text-xs'>
              {getLobeIcon(item.icon, 24)}
              {item.provider}
              <span
                className={`ml-auto rounded-full px-2.5 py-1 ${
                  statusColor[item.status]
                }`}
              >
                {t(item.status)}
              </span>
            </div>
            <div>
              <h3 className='text-lg font-semibold wrap-anywhere'>
                {item.name}
              </h3>
              <p className='text-muted-foreground mt-1 text-xs'>
                {describe(item)}
              </p>
            </div>
            <div className='mt-auto flex w-full items-center justify-between border-t pt-4'>
              <Rates item={item} />
              <ChevronRight className='text-muted-foreground group-hover:text-primary size-4 shrink-0' />
            </div>
          </button>
        ))}
      </div>
      {results.length > limit && (
        <button
          type='button'
          className='directory-panel hover:text-primary mx-auto mt-6 block cursor-pointer px-6 py-3 text-sm'
          onClick={() => setLimit(limit + 18)}
        >
          {t('Load more')} · {limit} / {results.length}
        </button>
      )}
      <Dialog
        open={!!selected}
        onOpenChange={(v) => {
          if (!v) select(undefined)
        }}
      >
        {selected && (
          <DialogContent className='rounded-2xl'>
            <DialogHeader>
              <DialogTitle className='pr-4 wrap-anywhere'>
                {selected.name}
              </DialogTitle>
              <DialogDescription>
                {selected.provider} · {describe(selected)} ·{' '}
                {t(selected.status)}
              </DialogDescription>
            </DialogHeader>
            <div className='bg-muted/50 rounded-xl p-4'>
              <Rates item={selected} />
            </div>
            {selected.quote && (
              <>
                <p className='text-muted-foreground text-sm'>
                  {t(
                    'This model is not connected. Prices are in USD for the displayed configuration only. Other options may cost extra.'
                  )}
                </p>
                <a
                  className='text-primary inline-flex items-center gap-1 text-sm'
                  target='_blank'
                  rel='noreferrer'
                  href={selected.quote.url}
                >
                  {t('Official pricing')} · {reviewed}
                  <ArrowUpRight size={16} />
                </a>
              </>
            )}
            {selected.beta && (
              <>
                <code>
                  {selected.id} · {selected.beta.time} s
                </code>
                <p className='text-muted-foreground text-sm'>
                  {t(
                    'Availability depends on your API key. Image-only references use the rate without video input.'
                  )}
                </p>
                <a href='/docs?topic=seedance' className='text-primary'>
                  {t('Integration guide')} →
                </a>
              </>
            )}
          </DialogContent>
        )}
      </Dialog>
    </section>
  )
}
