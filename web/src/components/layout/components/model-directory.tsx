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
import type { ReactNode } from 'react'

import { brand, usePublicBrand } from '@/features/home/public-brand'

import { PublicLayout } from './public-layout'

import '@/styles/sd-surface.css'
import '@/styles/model-directory.css'

export function ModelDirectory({
  title,
  children,
}: {
  title: string
  children: ReactNode
}) {
  usePublicBrand(`${title} · ${brand.name}`)
  return (
    <PublicLayout showMainContainer={false} className='sd-surface sd-directory'>
      {children}
    </PublicLayout>
  )
}

export function DirectoryHero({
  badge,
  title,
  description,
  children,
}: {
  badge: ReactNode
  title: string
  description: string
  children: ReactNode
}) {
  return (
    <header className='directory-hero'>
      <div className='directory-badge'>{badge}</div>
      <h1>{title}</h1>
      <p>{description}</p>
      {children}
    </header>
  )
}
