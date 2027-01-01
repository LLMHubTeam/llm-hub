import { expect, test } from 'vitest'

import { dashboardTimeRange } from '../stats'

test('a rolling day includes the current partial hour and 23 previous hours', () => {
  const end = new Date('2026-01-02T14:37:00Z')
  const start = new Date('2026-01-01T15:00:00Z')
  expect(dashboardTimeRange(1, { end_timestamp: end })).toEqual({
    start_timestamp: start.getTime() / 1000,
    end_timestamp: end.getTime() / 1000,
  })
})

test('a custom start exactly on an hour retains its first bucket even for 24-hour spans', () => {
  const start = new Date('2026-01-01T14:00:00Z')
  const end = new Date('2026-01-02T14:00:00Z')
  expect(
    dashboardTimeRange(1, { start_timestamp: start, end_timestamp: end })
      .start_timestamp
  ).toBe(start.getTime() / 1000)
})
