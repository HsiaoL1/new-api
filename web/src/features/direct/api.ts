import { useQuery } from '@tanstack/react-query'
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
import { useEffect, useReducer } from 'react'

import { api } from '@/lib/api'
import { requireServerSuccess } from '@/lib/server-error-message'
import { useAuthStore } from '@/stores/auth-store'

export interface Mapping {
  code: string
  model: string
  topic: string
  assets: boolean
  generate: boolean
  query: boolean
  asset_write: boolean
}
export interface Connection {
  id: number
  name: string
  template: 'chat' | 'seedance'
  base_url: string
  asset_url: string
  region: string
  space: string
  resource_ref?: string
  enabled: boolean
  expires_at: number
  hint: string
  access_hint: string
  models: Mapping[]
}
export interface Config {
  customer_type: 'normal' | 'direct'
  customer_ref?: string
  version: number
  connections: Connection[]
}
export type Credentials = { api_key: string; ak?: string; sk?: string }
export async function readDirect<T>(path: string, signal?: AbortSignal) {
  const r = await api.get<{ success: boolean; data: T }>(`/api/user/${path}`, {
    signal,
  })
  return requireServerSuccess(r.data).data
}
export function useDirect() {
  const id = useAuthStore((s) => s.auth.user?.id)
  const query = useQuery({
    queryKey: ['direct', id],
    enabled: !!id,
    queryFn: ({ signal }) =>
      readDirect<Config>('self/direct-connections', signal),
    gcTime: 0,
    retry: false,
    refetchInterval: 30000,
    refetchOnWindowFocus: 'always',
  })
  const config = id && !query.isError ? query.data : undefined
  const [tick, refresh] = useReducer((n) => n + 1, 0)
  useEffect(() => {
    const expiry = Math.min(
      ...activeConnections(config).map((c) => c.expires_at || Infinity)
    )
    if (!Number.isFinite(expiry)) return
    const timer = setTimeout(
      refresh,
      Math.min(2147483647, Math.max(1, expiry * 1000 - Date.now()))
    )
    return () => clearTimeout(timer)
  }, [config, tick])
  return { id, config, pending: !!id && query.isPending }
}
export function proofConfig(token: string) {
  return {
    headers: { 'X-Security-Proof': token },
    singleUseAuthorization: true,
  }
}
export function activeConnections(config?: Config) {
  return config?.customer_type === 'direct'
    ? config.connections.filter(
        (c) => c.enabled && (!c.expires_at || c.expires_at > Date.now() / 1000)
      )
    : []
}
