// @vitest-environment jsdom
import { describe, expect, it } from 'vitest'
import router from './index'

describe('original page routes', () => {
  it('keeps every page from the original management console', () => {
    const paths = router.getRoutes().map(route => route.path)
    expect(paths).toEqual(expect.arrayContaining([
      '/login', '/dashboard', '/elder', '/worker', '/service', '/order', '/health', '/log'
    ]))
  })
})
