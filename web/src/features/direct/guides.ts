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
import { Plug } from 'lucide-react'

import type { Article, Section } from '@/features/model-docs/guide'

import { activeConnections, readDirect, useDirect, type Mapping } from './api'

export function resolveGuide(models: Mapping[], topic?: string) {
  const direct = topic?.startsWith('direct-')
  const selected = direct
    ? models.find((m) => `direct-${m.code}` === topic)
    : models.find((m) => m.topic && m.topic === topic)
  const relay = direct ? selected?.topic : topic?.replace(/^relay-/, '')
  const choices = relay ? models.filter((m) => m.topic === relay) : []
  return { selected, relay, choices, unavailable: !!direct && !selected }
}

export function useGuides(
  publicPages: Article[],
  topic: string | undefined,
  en: boolean
) {
  const { id, config, pending } = useDirect()
  const models = activeConnections(config).flatMap((c) =>
    c.models.map((m) => ({
      ...m,
      name: c.name,
      hint: c.hint,
      access: c.access_hint,
    }))
  )
  const resolved = resolveGuide(models, topic)
  const code = resolved.selected?.code
  const lang = en ? 'en' : 'zh'
  const query = useQuery({
    queryKey: ['direct', id, config?.version, code, lang],
    queryFn: ({ signal }) =>
      readDirect<{ version: number; sections: Section[] }>(
        `self/direct-docs/${encodeURIComponent(code ?? '')}?lang=${lang}`,
        signal
      ),
    enabled: !!code,
    gcTime: 0,
    retry: false,
    refetchOnWindowFocus: 'always',
  })
  const group = en ? 'Direct access' : '直连接入'
  const wait = en ? 'Loading…' : '加载中…'
  const denied = en ? 'This guide is unavailable.' : '此接入指南暂不可用。'
  const pages: Article[] = models.map((m) => ({
    id: `direct-${m.code}`,
    label: m.code,
    icon: Plug,
    tab: 'api',
    group,
    title: `${m.code} · ${group}`,
    summary: [
      m.name,
      m.generate || m.query ? m.hint : '',
      m.assets ? m.access : '',
      en ? `Request model ID · ${m.model}` : `请求模型 ID · ${m.model}`,
    ]
      .filter(Boolean)
      .join(' · '),
    sections: [],
  }))
  const articles = [...publicPages, ...pages]
  const selected = code
    ? pages.find((a) => a.id === `direct-${code}`)
    : undefined
  if (selected) {
    if (
      query.data &&
      query.data.version === config?.version &&
      !query.isError
    ) {
      selected.sections = query.data.sections
    } else selected.summary = query.isPending ? wait : denied
  }
  const unavailable: Article = {
    id: 'unavailable',
    label: group,
    title: group,
    group,
    icon: Plug,
    tab: 'api',
    summary: pending ? wait : denied,
    sections: [],
  }
  const article =
    selected ??
    (resolved.unavailable
      ? unavailable
      : (publicPages.find((a) => a.id === resolved.relay) ?? publicPages[0]))
  return { ...resolved, articles, article }
}
