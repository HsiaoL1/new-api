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
import { useTranslation } from 'react-i18next'

import { CommandMenu } from '@/components/command-menu'
import { ConfigDrawer } from '@/components/config-drawer'
import { AnimatedOutlet } from '@/components/page-transition'
import { Search } from '@/components/search'
import { SkipToMain } from '@/components/skip-to-main'
import {
  SidebarInset,
  SidebarProvider,
  SidebarTrigger,
} from '@/components/ui/sidebar'
import { LayoutProvider } from '@/context/layout-provider'
import { SearchProvider } from '@/context/search-provider'
import { getCookie } from '@/lib/cookies'
import { useAuthStore } from '@/stores/auth-store'

import '@/styles/sd-surface.css'
import '@/styles/console.css'
import { AppSidebar } from './app-sidebar'
import { PublicHeader } from './public-header'

type AuthenticatedLayoutProps = {
  children?: React.ReactNode
}

export function AuthenticatedLayout(props: AuthenticatedLayoutProps) {
  const { t } = useTranslation()
  const defaultOpen = getCookie('sidebar_state') !== 'false'
  const signedIn = useAuthStore((s) => !!s.auth.user)
  // Unmount pages on sign-out, otherwise their queries refetch and toast "Session expired!" / "invalid access token"
  if (!signedIn) return null

  return (
    <LayoutProvider>
      <SearchProvider>
        <SidebarProvider
          defaultOpen={defaultOpen}
          className='sd-surface sd-console-shell relative flex-col'
        >
          <SkipToMain />
          <PublicHeader activeHref='/dashboard' showMobileNotifications />
          <div className='sd-workspace'>
            <div className='sd-console-toolbar'>
              <SidebarTrigger className='size-9' />
              <h1>{t('Console')}</h1>
              <Search className='sd-console-search' />
              <ConfigDrawer />
            </div>
            <div className='flex min-h-0 flex-1'>
              <AppSidebar />
              <SidebarInset
                id='content'
                className='@container/content min-h-0 min-w-0 overflow-hidden'
              >
                {props.children ?? <AnimatedOutlet />}
              </SidebarInset>
            </div>
          </div>
        </SidebarProvider>
        <CommandMenu />
      </SearchProvider>
    </LayoutProvider>
  )
}
