/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import { useQuery } from '@tanstack/react-query'
import { Link, useNavigate } from '@tanstack/react-router'
import {
  BookOpen,
  ChevronDown,
  ChevronRight,
  CircleAlert,
  CircleHelp,
  ExternalLink,
  Menu,
  Plug,
  Scale,
  Search,
  Tags,
  TextAlignStart,
} from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { CopyButton } from '@/components/copy-button'
import { ThemeSwitch } from '@/components/theme-switch'
import { Button } from '@/components/ui/button'
import {
  CommandDialog,
  Command,
  CommandInput,
  CommandList,
  CommandEmpty,
  CommandItem,
} from '@/components/ui/command'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import {
  Sheet,
  SheetContent,
  SheetTitle,
  SheetTrigger,
} from '@/components/ui/sheet'
import { useGuides } from '@/features/direct/guides'
import { apiBase, brand, usePublicBrand } from '@/features/home/public-brand'
import { getPerfMetricsSummary } from '@/features/performance-metrics/api'
import { usePricingData } from '@/features/pricing/hooks/use-pricing-data'
import { useStatus } from '@/hooks/use-status'
import { toIntlLocale } from '@/i18n/languages'
import { getUserModels } from '@/lib/api'
import { formatNumber } from '@/lib/format'
import { requireServerSuccess } from '@/lib/server-error-message'
import { useAuthStore } from '@/stores/auth-store'

import { getGuide, type Article } from './guide'
import { docsTranslator } from './translations'

import '@/styles/model-docs.css'

function Availability({ english }: { english: boolean }) {
  const t = docsTranslator(english)
  const { models, isLoading, error } = usePricingData()
  const query = useQuery({
    queryKey: ['perf-metrics-summary', 24],
    queryFn: async () => requireServerSuccess(await getPerfMetricsSummary(24)),
    retry: false,
    staleTime: 60000,
    enabled: models.length > 0,
  })
  const rates = new Map(
    query.data?.data?.models.map((m) => [m.model_name, m.success_rate])
  )
  if (isLoading) return <p>{t('Loading…')}</p>
  if (error) return <p>{t('Could not load the catalog. Try again later.')}</p>
  if (!models.length) return <p>{t('No models are listed for this group.')}</p>
  return (
    <table>
      <thead>
        <tr>
          <th>{t('Model')}</th>
          <th>{t('24h success rate')}</th>
        </tr>
      </thead>
      <tbody>
        {models.map((m) => {
          const rate = rates.get(m.model_name)
          return (
            <tr key={m.model_name}>
              <td>{m.model_name}</td>
              <td>
                {rate != null && Number.isFinite(rate)
                  ? `${formatNumber(rate, toIntlLocale(english ? 'en' : 'zhCN'))}%`
                  : '—'}
              </td>
            </tr>
          )
        })}
      </tbody>
    </table>
  )
}

function PageActions({
  article,
  english,
}: {
  article: Article
  english: boolean
}) {
  const t = docsTranslator(english)
  const markdown = [
    `# ${article.title}`,
    article.summary,
    ...article.sections.flatMap((s) => [
      `## ${s.title}`,
      s.body,
      s.code && ['```', s.code, '```'].join('\n'),
      s.href && `[${s.label}](${new URL(s.href, window.location.origin).href})`,
    ]),
  ]
    .filter(Boolean)
    .join('\n\n')
  const prompt = encodeURIComponent(
    [t('Help me integrate using this guide.'), markdown].join('\n')
  )
  return (
    <div className='sd-actions'>
      <a
        href={`https://chatgpt.com/?q=${prompt}`}
        target='_blank'
        rel='noopener noreferrer'
      >
        <BookOpen size={15} />
        {t('Open in ChatGPT')}
      </a>
      <DropdownMenu>
        <DropdownMenuTrigger
          render={
            <Button
              variant='ghost'
              size='icon'
              aria-label={t('More actions')}
            />
          }
        >
          <ChevronDown size={14} />
        </DropdownMenuTrigger>
        <DropdownMenuContent>
          <CopyButton size='sm' value={markdown}>
            {t('Copy Markdown')}
          </CopyButton>
          <DropdownMenuItem
            render={
              <a
                href={`https://claude.ai/new?q=${prompt}`}
                target='_blank'
                rel='noopener noreferrer'
              />
            }
          >
            Claude <ExternalLink />
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </div>
  )
}

export function ModelDocs({ topic, lang }: { topic?: string; lang?: string }) {
  const { i18n } = useTranslation()
  const english = lang ? lang === 'en' : !i18n.language.startsWith('zh')
  const t = docsTranslator(english)
  const language = english ? 'en' : 'zh'
  const { status } = useStatus()
  const base = apiBase(status?.server_address)
  const user = useAuthStore((state) => state.auth.user)
  const pilot = user?.group === 'sd-pilot-a'
  const textModels = useQuery({
    queryKey: ['pilot-text-models', user?.id],
    queryFn: async () =>
      requireServerSuccess(await getUserModels('sd-pilot-text')).data,
    enabled: pilot,
    gcTime: 0,
    retry: false,
  })
  const available = pilot && !textModels.isError ? textModels.data : undefined
  const publicPages = useMemo(
    () => getGuide(english, base, pilot, available),
    [english, base, pilot, available]
  )
  const { articles, article, selected, relay, choices, unavailable } =
    useGuides(publicPages, topic, english)
  const home = article.id === 'home'
  const [search, setSearch] = useState(false)
  const [menu, setMenu] = useState(false)
  const [current, setCurrent] = useState(0)
  const navigate = useNavigate()
  usePublicBrand(home ? article.title : `${article.title} · SDReel`)
  const tabs = [
    ['home', t('Home'), null],
    ['api', t('API reference'), BookOpen],
    ['pricing', t('Pricing'), Tags],
    ['compare', t('Compare'), Scale],
    ['tools', t('Integrations'), Plug],
    ['faq', t('FAQ'), CircleHelp],
  ] as const
  useEffect(() => {
    function shortcut(e: KeyboardEvent) {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault()
        setSearch(true)
      }
    }
    window.addEventListener('keydown', shortcut)
    return () => window.removeEventListener('keydown', shortcut)
  }, [])
  useEffect(() => {
    const headings = [...document.querySelectorAll('.sd-article h2')]
    function track() {
      const last = headings.reduce(
        (prev, h, i) => (h.getBoundingClientRect().top < 195 ? i : prev),
        0
      )
      setCurrent(Math.max(0, last))
    }
    track()
    window.addEventListener('scroll', track, { passive: true })
    return () => window.removeEventListener('scroll', track)
  }, [article])
  const sidebar = (
    <>
      {[...new Set(articles.map((a) => a.group))].map((group) => (
        <div key={group}>
          <strong>{group}</strong>
          {articles
            .filter((a) => a.group === group)
            .map(({ id, label, icon: Icon }) => (
              <Link
                key={id}
                to='/docs'
                search={{ topic: id, lang: language }}
                data-selected={id === article.id}
                onClick={() => setMenu(false)}
              >
                <Icon size={16} />
                {label}
              </Link>
            ))}
        </div>
      ))}
    </>
  )
  const searchText = t('Search docs…')
  const index = articles.indexOf(article)
  return (
    <div className='sd-docs' lang={language}>
      <header className='sd-header'>
        <div className='sd-top'>
          <Link to='/' className='sd-brand'>
            <img alt='' src={brand.logo} width={28} height={28} />
            {brand.name}
          </Link>
          <DropdownMenu>
            <DropdownMenuTrigger render={<Button variant='ghost' />}>
              {english ? 'English' : '简体中文'}
              <ChevronDown />
            </DropdownMenuTrigger>
            <DropdownMenuContent>
              {['zh', 'en'].map((code) => (
                <DropdownMenuItem
                  key={code}
                  render={<Link to='/docs' search={{ topic, lang: code }} />}
                >
                  {code === 'en' ? 'English' : '简体中文'}
                </DropdownMenuItem>
              ))}
            </DropdownMenuContent>
          </DropdownMenu>
          <Button
            className='sd-search'
            variant='outline'
            aria-label={searchText}
            onClick={() => setSearch(true)}
          >
            <Search />
            <span>{searchText}</span>
            <kbd>⌘K</kbd>
          </Button>
          <nav>
            <Link to='/docs' search={{ topic: 'status', lang: language }}>
              {t('Status')}
            </Link>
            <Link to='/'>{t('Website')}</Link>
            <Link to='/docs' search={{ topic: 'image', lang: language }}>
              {t('AI images')}
            </Link>
            <Link className='sd-console' to='/dashboard'>
              {t('Console')}
              <ChevronRight size={16} />
            </Link>
          </nav>
          <ThemeSwitch />
        </div>
        <nav className='sd-tabs'>
          {tabs.map(([id, title, Icon]) => (
            <Link
              key={id}
              to='/docs'
              search={{ topic: id, lang: language }}
              data-selected={article.tab === id}
            >
              {Icon && <Icon size={16} />}
              {title}
            </Link>
          ))}
        </nav>
        <div className='sd-mobile'>
          <Sheet open={menu} onOpenChange={setMenu}>
            <SheetTrigger
              render={
                <Button
                  size='icon'
                  variant='ghost'
                  aria-label={t('Documentation menu')}
                />
              }
            >
              <Menu />
            </SheetTrigger>
            <SheetContent side='left' className='overflow-y-auto p-4'>
              <SheetTitle>SDReel</SheetTitle>
              <nav className='sd-side'>
                <Link to='/dashboard'>{t('Console')}</Link>
                {sidebar}
              </nav>
            </SheetContent>
          </Sheet>
          <span>{article.group}</span>
          <ChevronRight size={14} />
          <strong className='truncate'>{article.title}</strong>
        </div>
      </header>
      <CommandDialog
        title={searchText}
        description={searchText}
        open={search}
        onOpenChange={setSearch}
      >
        <Command>
          <CommandInput placeholder={searchText} />
          <CommandList>
            <CommandEmpty>{t('No results')}</CommandEmpty>
            {articles.map((a) => (
              <CommandItem
                key={a.id}
                value={a.id}
                keywords={
                  a.id.startsWith('direct-')
                    ? [a.label]
                    : [
                        a.title,
                        a.label,
                        a.summary,
                        ...a.sections.flatMap((s) => [
                          s.title,
                          s.body,
                          s.code ?? '',
                        ]),
                      ]
                }
                onSelect={() => {
                  setSearch(false)
                  void navigate({
                    to: '/docs',
                    search: { topic: a.id, lang: language },
                  })
                }}
              >
                <a.icon />
                {a.label}
                <span className='ml-auto text-xs opacity-60'>{a.group}</span>
              </CommandItem>
            ))}
          </CommandList>
        </Command>
      </CommandDialog>
      <div className='sd-grid'>
        <nav className='sd-side'>{sidebar}</nav>
        <main className='sd-article' key={article.id}>
          <h1>{article.title}</h1>
          <p className='sd-summary'>{article.summary}</p>
          <div className='flex flex-wrap items-center gap-3'>
            {choices.length > 0 && (
              <div className='bg-muted inline-flex flex-wrap gap-1 rounded-xl p-1 text-sm'>
                {choices.map((m) => (
                  <Link
                    key={m.code}
                    className={
                      selected === m
                        ? 'bg-background rounded-lg px-3 py-2 shadow-xs'
                        : 'px-3 py-2'
                    }
                    to='/docs'
                    search={{ topic: `direct-${m.code}`, lang: language }}
                  >
                    {english ? 'Direct' : '直连'} · {m.code}
                  </Link>
                ))}
                <Link
                  className={
                    !selected
                      ? 'bg-background rounded-lg px-3 py-2 shadow-xs'
                      : 'px-3 py-2'
                  }
                  to='/docs'
                  search={{ topic: `relay-${relay}`, lang: language }}
                >
                  {english ? 'Relay' : '中转'}
                </Link>
              </div>
            )}
            {selected && (
              <Link to='/keys' hash='direct'>
                {english ? 'Direct credentials' : '直连凭据'} →
              </Link>
            )}
            {unavailable && (
              <Link to='/docs' search={{ topic: 'home', lang: language }}>
                {t('Home')} →
              </Link>
            )}
            {!selected && !unavailable && (
              <PageActions article={article} english={english} />
            )}
          </div>
          {home && (
            <>
              <p>
                {t(
                  'Use SDReel to integrate chat, vision, image, video and speech models. Assign each project its own key and review usage and costs in the console. Check your group and '
                )}
                <Link to='/pricing'>{t('pricing')}</Link>
                {english ? '.' : '。'}
              </p>
              <aside className='sd-note'>
                <CircleAlert size={17} />
                <strong>
                  {t('Check your API key and model access first.')}
                </strong>
                <ul>
                  <li>
                    {t('Create a key in ')}
                    <Link to='/keys'>{t('API Keys')}</Link>
                  </li>
                  <li>
                    {t('Copy the exact ID of a model available to your group.')}
                  </li>
                </ul>
              </aside>
              <video
                controls
                playsInline
                muted
                preload='metadata'
                aria-label={t('SDReel quickstart')}
                src='/sdreel-guide.mp4'
              />
              <p>
                {t('A 24-second guide from creating a key to checking usage.')}
              </p>
              <table>
                <tbody>
                  <tr>
                    <th>Base URL</th>
                    <td>
                      {base}
                      <CopyButton value={base} />
                    </td>
                  </tr>
                  <tr>
                    <th>Authorization</th>
                    <td>Bearer $SDREEL_API_KEY</td>
                  </tr>
                </tbody>
              </table>
            </>
          )}
          {article.id === 'status' && <Availability english={english} />}
          {article.sections.map((s, i) => (
            <section key={s.title}>
              <h2 id={`part-${i}`}>{s.title}</h2>
              <p>{s.body}</p>
              {s.code && (
                <div className='sd-code'>
                  <CopyButton value={s.code} />
                  <pre>
                    <code>{s.code}</code>
                  </pre>
                </div>
              )}
              {s.href && (
                <a
                  href={
                    s.href.startsWith('/docs')
                      ? `${s.href}&lang=${language}`
                      : s.href
                  }
                >
                  {s.label} →
                </a>
              )}
            </section>
          ))}
          <footer>
            {[articles[index - 1], articles[index + 1]]
              .filter(Boolean)
              .map((a) => (
                <Link
                  key={a.id}
                  to='/docs'
                  search={{ topic: a.id, lang: language }}
                >
                  {a.label} <ChevronRight size={14} />
                </Link>
              ))}
          </footer>
        </main>
        <nav className='sd-toc'>
          <strong>
            <TextAlignStart size={14} />
            {t('On this page')}
          </strong>
          {article.sections.map((s, i) => (
            <a key={s.title} href={`#part-${i}`} data-selected={current === i}>
              {s.title}
            </a>
          ))}
        </nav>
      </div>
    </div>
  )
}
