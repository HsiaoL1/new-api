import { Clapperboard, ChevronDown } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import type { seedance } from './seedance'

export function SeedanceCatalog({ items }: { items: typeof seedance }) {
  const { t } = useTranslation()
  if (!items.length) return null
  return (
    <section className='mb-8'>
      <div className='mb-4 flex flex-wrap items-center justify-between gap-2'>
        <h2 className='text-lg font-semibold'>
          Seedance{' '}
          <span className='bg-primary/10 text-primary ml-1 rounded-full px-2 py-1 text-xs'>
            {t('Private beta')}
          </span>
        </h2>
        <span className='text-muted-foreground text-sm'>
          {t('Reference rates · 480p / 720p · CNY per million tokens')}
        </span>
      </div>
      <div className='grid items-start gap-4 md:grid-cols-2 xl:grid-cols-3'>
        {items.map(({ name, id, time, sizes, video, other }) => (
          <details key={id} className='directory-panel group p-5'>
            <summary className='cursor-pointer list-none'>
              <div className='flex items-center gap-3'>
                <Clapperboard className='bg-primary/10 text-primary size-10 rounded-xl p-2.5' />
                <div>
                  <h3 className='font-semibold'>Seedance {name}</h3>
                  <code className='text-muted-foreground text-xs'>{id}</code>
                </div>
                <ChevronDown className='ml-auto size-4 group-open:rotate-180' />
              </div>
              <div className='text-muted-foreground mt-5 grid grid-cols-2 divide-x border-t pt-4 text-xs'>
                {[
                  [t('With video input'), video],
                  [t('Without video input'), other],
                ].map(([label, rate]) => (
                  <div key={label} className='last:pl-5'>
                    {label}
                    <strong className='text-foreground mt-1 block text-xl'>
                      ¥{rate}
                    </strong>
                  </div>
                ))}
              </div>
            </summary>
            <div className='mt-4 space-y-2 border-t pt-4 text-sm'>
              <p>
                {time} s · {sizes}
              </p>
              <p className='text-muted-foreground'>
                {t(
                  'Availability depends on your API key. Image-only references use the rate without video input.'
                )}
              </p>
              <a href='/docs?topic=seedance' className='text-primary'>
                {t('Integration guide')} →
              </a>
            </div>
          </details>
        ))}
      </div>
    </section>
  )
}
