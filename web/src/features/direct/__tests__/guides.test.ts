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

import { activeConnections, type Connection } from '../api'
import { resolveGuide } from '../guides'

const video = {
  code: 'seedance-2.6',
  topic: 'seedance',
  model: 'ep-26',
  generate: true,
  query: true,
  assets: false,
  asset_write: false,
}
describe('direct documentation routing', () => {
  it('matches only the authorized version and allows explicit relay access', () => {
    expect(resolveGuide([video], 'seedance').selected).toEqual(video)
    expect(resolveGuide([video], 'direct-seedance-2.0').unavailable).toBe(true)
    expect(resolveGuide([video], 'relay-seedance')).toMatchObject({
      selected: undefined,
      relay: 'seedance',
      choices: [video],
    })
    expect(resolveGuide([video], 'chat').selected).toBeUndefined()
    expect(resolveGuide([], 'direct-seedance-2.6').unavailable).toBe(true)
  })
  it('keeps direct-only models separate from public articles', () => {
    const standalone = { ...video, topic: '' }
    expect(resolveGuide([standalone], 'direct-seedance-2.6').choices).toEqual(
      []
    )
    expect(resolveGuide([standalone], 'seedance').selected).toBeUndefined()
  })
  it('filters expired, disabled and downgraded grants', () => {
    const c: Connection = {
      id: 1,
      name: 'Video',
      template: 'seedance',
      base_url: 'https://example.org/api/v3',
      asset_url: '',
      region: '',
      space: '',
      hint: '****',
      access_hint: '',
      enabled: true,
      expires_at: 0,
      models: [video],
    }
    const config = {
      version: 1,
      connections: [c, { ...c, enabled: false }, { ...c, expires_at: 1 }],
    }
    expect(activeConnections({ ...config, customer_type: 'direct' })).toEqual([
      c,
    ])
    expect(activeConnections({ ...config, customer_type: 'normal' })).toEqual(
      []
    )
  })
})
