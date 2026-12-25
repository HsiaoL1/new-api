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
import {
  createMemoryHistory,
  createRootRoute,
  createRouter,
  RouterProvider,
} from '@tanstack/react-router'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it, vi } from 'vitest'

import { ModelLeaderboard } from '../components/model-leaderboard'
import { RankingsHero } from '../components/rankings-hero'

it('shows the selected period and routes each period through the existing handler', async () => {
  const change = vi.fn()
  const user = userEvent.setup()
  render(<RankingsHero period='week' onPeriodChange={change} />)
  expect(screen.getByRole('tab', { selected: true })).toHaveTextContent('Week')
  for (const tab of screen.getAllByRole('tab')) {
    await user.click(tab)
  }
  expect(change.mock.calls).toEqual([['today'], ['week'], ['month'], ['year']])
})

it('keeps the model and vendor links for populated rankings', async () => {
  const router = createRouter({
    history: createMemoryHistory({ initialEntries: ['/'] }),
    routeTree: createRootRoute({
      component: () => (
        <ModelLeaderboard
          rows={[
            {
              rank: 1,
              model_name: 'example-model',
              vendor: 'example',
              category: 'all',
              total_tokens: 1200,
              share: 1,
              growth_pct: 0,
            },
          ]}
        />
      ),
    }),
  })
  render(<RouterProvider router={router} />)
  expect(
    await screen.findByRole('link', { name: 'example-model' })
  ).toHaveAttribute('href', '/pricing/example-model')
  expect(
    screen.getByRole('link', { name: 'example' }).getAttribute('href')
  ).toContain('vendor=example')
})
