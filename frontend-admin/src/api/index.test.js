import { beforeEach, describe, expect, it, vi } from 'vitest'

const request = vi.hoisted(() => ({
  get: vi.fn(),
  post: vi.fn(),
  put: vi.fn(),
  delete: vi.fn()
}))

vi.mock('./request', () => ({ default: request }))

const api = await import('./index')

describe('original console API contract', () => {
  beforeEach(() => vi.clearAllMocks())

  it('uses the original elder paging endpoint and query object', async () => {
    request.get.mockResolvedValue({ code: 200, data: { records: [] } })
    await api.getElderPage({ current: 2, size: 10, keyword: '张' })
    expect(request.get).toHaveBeenCalledWith('/elder/page', {
      params: { current: 2, size: 10, keyword: '张' }
    })
  })

  it('uses the original order status endpoint', async () => {
    request.put.mockResolvedValue({ code: 200 })
    await api.updateOrderStatus({ id: 'order-1', status: 1 })
    expect(request.put).toHaveBeenCalledWith('/order/status', { id: 'order-1', status: 1 })
  })
})
