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
  ArrowUpRight,
  AudioLines,
  BrainCircuit,
  CodeXml,
  Image,
  MessageSquare,
  Video,
} from 'lucide-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { LanguageSwitcher } from '@/components/language-switcher'
import { ThemeSwitch } from '@/components/theme-switch'
import { brand, usePublicBrand } from '@/features/home/public-brand'
import { useTopNavLinks } from '@/hooks/use-top-nav-links'

import '@/styles/home.css'
import '@/styles/account.css'

function GatewayBackdrop() {
  return (
    <div className='account-network' aria-hidden='true'>
      {[
        { side: 'left', icons: [MessageSquare, Image, AudioLines] },
        { side: 'right', icons: [CodeXml, Video, BrainCircuit] },
      ].map(({ side, icons }) => (
        <div key={side} className={`account-branch account-${side}`}>
          <svg viewBox='0 0 320 400' fill='none' preserveAspectRatio='none'>
            <path d='M320 168 H255 Q226 168 226 139 V80 Q226 52 198 52 H122 M320 200 H40 M320 232 H242 Q210 232 210 264 V320 Q210 348 182 348 H97' />
            <circle cx='235' cy='162' r='4' />
            <circle cx='144' cy='200' r='4' />
            <circle cx='210' cy='294' r='4' />
          </svg>
          {icons.map((Icon) => (
            <span key={Icon.displayName}>
              <Icon size={23} strokeWidth={1.65} />
            </span>
          ))}
        </div>
      ))}
    </div>
  )
}

type AccountLayoutProps = {
  title: string
  switchAccount?: ReactNode
  children: ReactNode
}

export function AccountLayout({
  title,
  switchAccount,
  children,
}: AccountLayoutProps) {
  const { t } = useTranslation()
  usePublicBrand(`${title} · ${brand.name}`)
  const links = useTopNavLinks()
  const docs = links.find((link) => link.href === '/docs' || link.external)
  const pricing = links.find((link) => link.href === '/pricing')
  return (
    <div className='gateway-home sd-account'>
      <header className='gh-header'>
        <div className='gh-bar'>
          <Link to='/' className='gh-logo'>
            <span>
              <img src={brand.logo} alt='' className='size-8' />
            </span>
            <strong>{brand.name}</strong>
          </Link>
          <nav className='account-nav'>
            {pricing && (
              <Link
                className='hidden sm:inline-flex'
                to={pricing.requiresAuth ? '/sign-in' : '/pricing'}
              >
                {t('Model Square')}
              </Link>
            )}
            {docs && (
              <a href={docs.href}>
                {t('Docs')}
                <ArrowUpRight size={14} />
              </a>
            )}
            <div className='gh-controls'>
              <LanguageSwitcher />
              <ThemeSwitch />
            </div>
          </nav>
        </div>
      </header>
      <main>
        <GatewayBackdrop />
        <section className='account-card' aria-labelledby='account-title'>
          <div className='account-mark'>
            <img src={brand.logo} width={50} height={50} alt='' />
          </div>
          <h2 id='account-title'>{title}</h2>
          {switchAccount && <p className='account-switch'>{switchAccount}</p>}
          {children}
        </section>
      </main>
    </div>
  )
}
