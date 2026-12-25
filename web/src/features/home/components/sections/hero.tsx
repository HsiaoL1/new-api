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
import { Link } from '@tanstack/react-router'
import {
  ArrowRight,
  ArrowUpRight,
  CircleCheck,
  Layers,
  Menu,
  ShieldCheck,
} from 'lucide-react'
import { Trans, useTranslation } from 'react-i18next'

import { LanguageSwitcher } from '@/components/language-switcher'
import { ProfileDropdown } from '@/components/profile-dropdown'
import { ThemeSwitch } from '@/components/theme-switch'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuTrigger,
  DropdownMenuContent,
  DropdownMenuItem,
} from '@/components/ui/dropdown-menu'
import { useTopNavLinks } from '@/hooks/use-top-nav-links'

import { brand, usePublicBrand } from '../../public-brand'
import { GatewayDiagram } from '../gateway-diagram'

interface HeroProps {
  isAuthenticated: boolean
}

export function Hero(props: HeroProps) {
  const { t } = useTranslation()
  usePublicBrand()
  const links = useTopNavLinks()
  const docs = links.find((link) => link.external || link.href === '/docs')
  const pricing = links.find((link) => link.href === '/pricing')
  const sections = [
    { hash: 'models', label: t('Models') },
    { hash: 'solutions', label: t('Solutions') },
    { hash: 'security', label: t('Data security') },
    { hash: 'faq', label: t('FAQ') },
  ]
  const docsHref = '/docs'
  const keyPath = props.isAuthenticated ? '/keys' : '/sign-up'
  const title = t('Access leading AI models with one <brand>API</brand>')
  return (
    <>
      <header className='gh-header'>
        <div className='gh-bar'>
          <Link to='/' className='gh-logo'>
            <span>
              <img src={brand.logo} alt='' className='size-8' />
            </span>
            <strong className='truncate'>{brand.name}</strong>
          </Link>
          <nav className='hidden items-center gap-6 lg:flex'>
            {sections.map((s) => (
              <Link key={s.hash} to='/' hash={s.hash}>
                {s.label}
              </Link>
            ))}
            {docs && (
              <a href={docsHref} className='inline-flex items-center gap-1'>
                {t('Docs')} <ArrowUpRight size={13} />
              </a>
            )}
          </nav>
          <div className='gh-controls'>
            <LanguageSwitcher />
            <ThemeSwitch />
            {props.isAuthenticated ? (
              <ProfileDropdown />
            ) : (
              <Button
                variant='outline'
                className='hidden sm:inline-flex'
                render={<Link to='/sign-in' />}
              >
                {t('Sign in')}
              </Button>
            )}
            <Button
              className='gh-primary hidden sm:inline-flex'
              render={
                <Link to={props.isAuthenticated ? '/dashboard' : '/sign-up'} />
              }
            >
              {props.isAuthenticated ? t('Console') : t('Get API key')}
            </Button>
            <DropdownMenu>
              <DropdownMenuTrigger
                render={
                  <Button
                    variant='outline'
                    size='icon'
                    aria-label={t('Toggle navigation menu')}
                    className='lg:hidden'
                  />
                }
              >
                <Menu />
              </DropdownMenuTrigger>
              <DropdownMenuContent align='end' className='min-w-44'>
                {sections.map((s) => (
                  <DropdownMenuItem
                    key={s.hash}
                    render={<Link to='/' hash={s.hash} />}
                  >
                    {s.label}
                  </DropdownMenuItem>
                ))}
                {docs && (
                  <DropdownMenuItem render={<a href={docsHref} />}>
                    {t('Docs')}
                  </DropdownMenuItem>
                )}
                <DropdownMenuItem
                  render={
                    <Link
                      to={props.isAuthenticated ? '/dashboard' : '/sign-in'}
                    />
                  }
                >
                  {props.isAuthenticated ? t('Console') : t('Sign in')}
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          </div>
        </div>
      </header>
      <section className='gh-hero' aria-labelledby='gateway-title'>
        <div className='gh-kicker'>
          <ShieldCheck size={13} />
          {t('Unified AI API infrastructure')}
        </div>
        <h1 id='gateway-title'>
          <Trans defaults={title} components={{ brand: <span /> }} />
        </h1>
        <p className='gh-lead'>
          {t(
            'Connect your applications and internal tools to multiple models. Route requests, track usage and review costs through one gateway.'
          )}
        </p>
        <div className='gh-actions'>
          <Button className='gh-primary' render={<Link to={keyPath} />}>
            {t('Get API key')} <ArrowRight size={16} />
          </Button>
          <Button variant='outline' render={<a href={docsHref} />}>
            {t('View document')}
          </Button>
          {pricing && (
            <Button
              variant='outline'
              render={
                <Link to={pricing.requiresAuth ? '/sign-in' : '/pricing'} />
              }
            >
              <Layers />
              {t('Model Square')}
            </Button>
          )}
        </div>
        <div className='gh-checks'>
          {[
            t('Multi-protocol Compatible'),
            t('One API key'),
            t('Token-based'),
            t('Usage Logs'),
          ].map((label) => (
            <span key={label}>
              <CircleCheck size={14} />
              {label}
            </span>
          ))}
        </div>
        <GatewayDiagram name={brand.name} />
      </section>
    </>
  )
}
