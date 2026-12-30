import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'

import { references, reviewed, parseDisplay } from '../../pricing/catalog'
import { useUpdateOption } from '../hooks/use-update-option'

export function CatalogSection({ value }: { value: string }) {
  const { t } = useTranslation()
  const [query, search] = useState('')
  const [display, set] = useState(() => parseDisplay(value))
  const update = useUpdateOption()
  return (
    <section className='space-y-4'>
      <h2 className='text-lg font-semibold'>{t('Model catalog')}</h2>
      <p className='text-muted-foreground text-sm'>
        {t(
          'Only reference listings are affected. Routes and account rates remain unchanged.'
        )}{' '}
        · {reviewed}
      </p>
      <Input
        value={query}
        placeholder={t('Search models')}
        onChange={(e) => search(e.target.value)}
      />
      <div className='max-h-[52vh] divide-y overflow-auto'>
        {references
          .filter((q) =>
            `${q.provider} ${q.name}`
              .toLowerCase()
              .includes(query.trim().toLowerCase())
          )
          .map((q) => (
            <div
              className='flex flex-wrap items-center justify-between gap-2 py-3 text-sm'
              key={q.id}
            >
              <div>
                <a
                  className='text-primary wrap-anywhere'
                  target='_blank'
                  rel='noreferrer'
                  href={q.url}
                >
                  {q.name} ↗
                </a>
                <p className='text-muted-foreground text-xs'>
                  {q.provider} · ${q.price}
                  {q.output && ` / $${q.output}`} · {t(q.unit)}{' '}
                  {q.spec && t(q.spec)}
                </p>
              </div>
              <select
                className='bg-background rounded-lg border p-2'
                aria-label={q.name}
                value={display[q.id] || ''}
                onChange={(e) => set({ ...display, [q.id]: e.target.value })}
              >
                <option value=''>{t('Default')}</option>
                <option value='pin'>{t('Pinned')}</option>
                <option value='hide'>{t('Hidden')}</option>
              </select>
            </div>
          ))}
      </div>
      <Button
        disabled={update.isPending}
        onClick={() =>
          update.mutate({
            key: 'CatalogDisplay',
            value: JSON.stringify(
              Object.fromEntries(Object.entries(display).filter(([, v]) => v))
            ),
          })
        }
      >
        {t('Save')}
      </Button>
    </section>
  )
}
