import { describe, expect, test } from 'vitest'

import { resources } from '../config'

describe('common usage log table headers', () => {
  test.each(Object.entries(resources))(
    '%s gives the Time and Timing columns different headers',
    (_, locale) => {
      expect(locale.translation.Timing).not.toBe(locale.translation.Time)
    }
  )
})
