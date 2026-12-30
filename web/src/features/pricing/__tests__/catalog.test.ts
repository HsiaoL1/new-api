import { expect, it } from 'vitest'

import { catalog, references, parseDisplay } from '../catalog'

it('keeps all quotes sourced and separate from account models', () => {
  const rows = catalog([])
  expect(rows.filter((r) => r.status === 'No resources')).toHaveLength(100)
  expect(rows.filter((r) => r.status === 'Available')).toHaveLength(0)
  expect(new Set(rows.map((r) => r.id)).size).toBe(rows.length)
  for (const q of references) {
    expect(q.url).toMatch(/^https:\/\//)
    expect(Number(q.price)).toBeGreaterThan(0)
    if (q.output) expect(Number(q.output)).toBeGreaterThan(0)
  }
})
it('prioritizes real pricing over public presentation preferences', () => {
  const display = parseDisplay(
    '{"gen4.5":"hide","Imagen 4":"pin","fake":"pin"}'
  )
  expect(
    catalog([], display).find((i) => i.status === 'No resources')?.name
  ).toBe('Imagen 4')
  expect(catalog([], display).some((i) => i.id === 'gen4.5')).toBe(false)
  const items = catalog(
    [{ model_name: 'gen4.5' }, { model_name: 'doubao-seedance-2.0' }],
    display
  )
  expect(items).toHaveLength(106)
  expect(items.slice(0, 2).every((i) => i.status === 'Available')).toBe(true)
  expect(parseDisplay('{')).toEqual({})
})
