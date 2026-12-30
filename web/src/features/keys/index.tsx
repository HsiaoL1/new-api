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
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { SectionPageLayout } from '@/components/layout'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { activeConnections, useDirect } from '@/features/direct/api'
import { CredentialCard } from '@/features/direct/credentials'

import { ApiKeysDialogs } from './components/api-keys-dialogs'
import { ApiKeysPrimaryButtons } from './components/api-keys-primary-buttons'
import { ApiKeysProvider } from './components/api-keys-provider'
import { ApiKeysTable } from './components/api-keys-table'

export function ApiKeys() {
  const { t } = useTranslation()
  const { config, id } = useDirect()
  const [tab, setTab] = useState(() =>
    window.location.hash === '#direct' ? 'direct' : 'relay'
  )
  const direct = config?.customer_type === 'direct'
  const show = direct && tab === 'direct'
  const connections = activeConnections(config)
  return (
    <ApiKeysProvider>
      <SectionPageLayout fixedContent>
        <SectionPageLayout.Title>{t('API Keys')}</SectionPageLayout.Title>
        <SectionPageLayout.Actions>
          {!show && <ApiKeysPrimaryButtons />}
        </SectionPageLayout.Actions>
        <SectionPageLayout.Content>
          <div className='flex h-full min-h-0 flex-1 flex-col gap-3'>
            {direct && (
              <Tabs value={tab} onValueChange={(v) => setTab(String(v))}>
                <TabsList>
                  <TabsTrigger value='relay'>{t('Relay keys')}</TabsTrigger>
                  <TabsTrigger value='direct'>
                    {t('Direct credentials')}
                  </TabsTrigger>
                </TabsList>
              </Tabs>
            )}
            {show ? (
              <div className='min-h-0 space-y-4 overflow-auto pb-6'>
                {connections.length ? (
                  connections.map((c) => (
                    <CredentialCard
                      key={[id, config.version, c.id].join('-')}
                      connection={c}
                    />
                  ))
                ) : (
                  <p className='text-muted-foreground py-10 text-center'>
                    {t('No active direct credentials')}
                  </p>
                )}
              </div>
            ) : (
              <ApiKeysTable />
            )}
          </div>
        </SectionPageLayout.Content>
      </SectionPageLayout>

      {!show && <ApiKeysDialogs />}
    </ApiKeysProvider>
  )
}
