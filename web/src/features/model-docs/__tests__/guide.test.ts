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
import { describe, expect, it } from 'vitest'

import { getGuide } from '../guide'

describe('model integration guides', () => {
  const zh = getGuide(false, 'https://api.example.com/v1')
  const en = getGuide(true, 'https://api.example.com/v1')
  it('keeps translated topics and section anchors stable', () => {
    expect(zh.map((a) => [a.id, a.sections.length])).toEqual(
      en.map((a) => [a.id, a.sections.length])
    )
    expect(new Set(zh.map((a) => a.id)).size).toEqual(zh.length)
    expect(zh[0].label).toBe('首页')
    expect(en[0].label).toBe('Home')
    for (const a of zh) {
      expect(new Set(a.sections.map((s) => s.title)).size).toEqual(
        a.sections.length
      )
    }
  })
  it('uses the configured address for relay and usage requests', () => {
    const snippets = zh.flatMap((a) => a.sections.map((s) => s.code)).join('\n')
    expect(snippets).toContain('https://api.example.com/v1/chat/completions')
    expect(snippets).toContain('https://api.example.com/api/usage/token/')
    expect(snippets).not.toContain('/v1/v1')
    expect(snippets).toContain('Bearer $HEZTA_API_KEY')
  })
})

it('limits the pilot examples to the test guide and uses native task IDs', () => {
  for (const en of [false, true]) {
    expect(
      getGuide(en, 'https://example.com/v1', true).some(
        (a) => a.id === 'pilot-chat'
      )
    ).toBe(false)
    const pilot = getGuide(en, 'https://example.com/v1', true, [
      'deepseek-v4.1-flash-1017',
      'glm-5.3',
    ])
    const page = pilot.find((a) => a.id === 'seedance')
    const code = page?.sections.map((s) => s.code).join(' ')
    expect(code).toContain('doubao-seedance-2.6')
    expect(code).toContain(
      'https://example.com/api/v3/contents/generations/tasks/$TASK_ID'
    )
    expect(code).not.toContain('/v1/api/v3')
    expect(code).not.toContain('ciyuanpulse')
    expect(
      pilot.find((a) => a.id === 'pilot-chat')?.sections[1].code
    ).toContain('deepseek-v4.1-flash-1017')
    expect(JSON.stringify(getGuide(en, 'https://example.com/v1'))).toContain(
      'doubao-seedance-2.6'
    )
    const catalog = getGuide(en, 'https://example.com/v1')
    expect(JSON.stringify(catalog)).not.toContain('sd-pilot-a')
    expect(
      catalog.find((a) => a.id === 'seedance-media')?.sections[2].code
    ).toContain('reference_video')
    expect(JSON.stringify(page)).not.toContain('sd-pilot-')
    if (!en) expect(page?.summary).toContain('密钥可用的模型')
  }
})
