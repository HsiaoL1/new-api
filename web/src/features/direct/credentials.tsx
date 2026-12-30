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
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { CopyButton } from '@/components/copy-button'
import { Button } from '@/components/ui/button'
import {
  SecureVerificationDialog,
  useSecureVerification,
} from '@/features/auth/secure-verification'
import { api } from '@/lib/api'
import { handleServerError } from '@/lib/handle-server-error'
import { requireServerSuccess } from '@/lib/server-error-message'

import { type Connection, type Credentials, proofConfig } from './api'

export function CredentialCard({ connection: c }: { connection: Connection }) {
  const { t } = useTranslation()
  const verification = useSecureVerification()
  const [keys, setKeys] = useState<Credentials>()
  const [busy, setBusy] = useState(false)
  useEffect(() => {
    if (!keys) return
    const clear = () => setKeys(undefined)
    const timer = setTimeout(clear, 30000)
    document.addEventListener('visibilitychange', clear)
    return () => {
      clearTimeout(timer)
      document.removeEventListener('visibilitychange', clear)
    }
  }, [keys])
  async function reveal() {
    if (keys) {
      setKeys(undefined)
      return
    }
    setBusy(true)
    try {
      const proof = await verification.requestVerification({
        scope: 'direct.read',
        context: { connection_id: c.id },
        title: t('Direct credentials'),
        description: t(
          'Verify your identity to reveal credentials for 30 seconds.'
        ),
      })
      if (!proof) return
      const res = await api.post(
        `/api/user/self/direct-connections/${c.id}/reveal`,
        {},
        proofConfig(proof.proof_token)
      )
      if (!document.hidden) setKeys(requireServerSuccess(res.data).data)
    } catch (e) {
      handleServerError(e)
    } finally {
      setBusy(false)
    }
  }
  const rows: string[][] = c.hint
    ? [
        ['Base URL', c.base_url],
        ['API Key', keys?.api_key ?? c.hint],
      ]
    : []
  if (c.access_hint) {
    rows.push(
      [t('Asset endpoint'), c.asset_url],
      ['Access Key', keys?.ak ?? c.access_hint],
      ['Secret Key', keys?.sk ?? '••••••••'],
      [t('Region'), c.region],
      [t('Workspace'), c.space]
    )
  }
  return (
    <section className='bg-card min-w-0 space-y-4 rounded-2xl border p-4 shadow-xs sm:p-5'>
      <div className='flex flex-wrap items-center justify-between gap-2'>
        <h3 className='font-semibold break-all'>{c.name}</h3>
        <Button size='sm' variant='outline' disabled={busy} onClick={reveal}>
          {keys ? t('Hide') : t('Reveal credentials')}
        </Button>
      </div>
      <dl className='space-y-2 text-sm'>
        {rows
          .filter(([, value]) => value)
          .map(([label, value]) => (
            <div
              key={label}
              className='bg-muted/50 flex flex-wrap items-center gap-2 rounded-lg px-3 py-2'
            >
              <dt className='text-muted-foreground w-28'>{label}</dt>
              <dd className='min-w-0 flex-1 font-mono break-all'>{value}</dd>
              {(value === c.base_url || value === c.asset_url || keys) && (
                <CopyButton value={value} />
              )}
            </div>
          ))}
      </dl>
      <div className='flex flex-wrap items-center gap-2 text-sm'>
        <span>{t('Integration guides')}</span>
        {c.models.map((m) => (
          <Link
            key={m.code}
            to='/docs'
            search={{ topic: `direct-${m.code}` }}
            className='bg-accent text-accent-foreground rounded-lg px-3 py-1 break-all'
          >
            {m.code} ↗
          </Link>
        ))}
      </div>
      <SecureVerificationDialog {...verification.dialogProps} />
    </section>
  )
}
