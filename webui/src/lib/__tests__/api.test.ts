import { instancesApi, serverApi } from '@/lib/api'
import { beforeEach, describe, expect, it, vi } from 'vitest'

// Mock fetch globally
const mockFetch = vi.fn()

describe('API Error Handling', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    // Set the mock fetch in beforeEach to ensure it overrides the setup.ts mock
    global.fetch = mockFetch
  })

  it('converts HTTP errors to meaningful messages', async () => {
    const mockResponse = new Response('Instance already exists', {
      status: 409,
      statusText: 'Conflict'
    })
    mockFetch.mockResolvedValue(mockResponse)

    await expect(instancesApi.create('existing', {}))
      .rejects
      .toThrow('HTTP 409: Instance already exists')
  })

  it('handles empty error responses gracefully', async () => {
    const mockResponse = new Response('', {
      status: 500,
      statusText: 'Internal Server Error'
    })
    mockFetch.mockResolvedValue(mockResponse)

    await expect(instancesApi.list())
      .rejects
      .toThrow('HTTP 500')
  })

  it('handles 204 No Content responses', async () => {
    const mockResponse = new Response(null, {
      status: 204,
      statusText: 'No Content'
    })
    mockFetch.mockResolvedValue(mockResponse)

    const result = await instancesApi.delete('test-instance')
    expect(result).toBeUndefined()
  })

  it('fetches host and instance memory stats', async () => {
    const payload = {
      host: { total_bytes: 16 * 1024 ** 3, available_bytes: 8 * 1024 ** 3, used_bytes: 8 * 1024 ** 3, used_percent: 50 },
      instances: [{ name: 'test', status: 'running', rss_bytes: 1024 ** 3, available: true, stats: { prompt_toks_per_sec: 10, generation_toks_per_sec: 20, available: true } }],
    }
    mockFetch.mockResolvedValue(new Response(JSON.stringify(payload), { status: 200 }))

    const result = await serverApi.getMemory()

    expect(result.host.total_bytes).toBe(16 * 1024 ** 3)
    expect(result.instances[0].rss_bytes).toBe(1024 ** 3)
    expect(result.instances[0].stats?.generation_toks_per_sec).toBe(20)
    expect(mockFetch).toHaveBeenCalledWith(
      expect.stringMatching(/^https?:\/\/[^/]+\/api\/v1\/system\/memory$/),
      expect.any(Object)
    )
  })

  it('builds query parameters correctly for logs', async () => {
    const mockResponse = new Response('logs', {
      status: 200,
      statusText: 'OK'
    })
    mockFetch.mockResolvedValue(mockResponse)

    await instancesApi.getLogs('test-instance', 100)

    expect(mockFetch).toHaveBeenCalledWith(
      expect.stringMatching(
        /^https?:\/\/[^/]+\/api\/v1\/instances\/test-instance\/logs\?lines=100$/
      ),
      expect.any(Object)
    )
  })
})