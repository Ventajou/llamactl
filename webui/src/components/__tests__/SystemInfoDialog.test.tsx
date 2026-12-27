import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen } from '@testing-library/react'
import SystemInfoDialog from '@/components/SystemInfoDialog'
import { serverApi } from '@/lib/api'

vi.mock('@/lib/api', () => ({
  serverApi: {
    getVersion: vi.fn(),
    getDevices: vi.fn(),
    getHelp: vi.fn(),
    getMemory: vi.fn(),
  },
}))

const getMemoryMock = vi.mocked(serverApi.getMemory)

describe('SystemInfoDialog - Host Memory', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.mocked(serverApi.getVersion).mockResolvedValue('llama-server version 1')
    vi.mocked(serverApi.getDevices).mockResolvedValue('none')
    vi.mocked(serverApi.getHelp).mockResolvedValue('--help')
    getMemoryMock.mockResolvedValue({
      host: {
        total_bytes: 16 * 1024 ** 3,
        available_bytes: 8 * 1024 ** 3,
        used_bytes: 8 * 1024 ** 3,
        used_percent: 50,
      },
      instances: [
        {
          name: 'running-one', status: 'running', rss_bytes: 4 * 1024 ** 3, available: true,
          stats: { prompt_toks_per_sec: 12.34, generation_toks_per_sec: 45.67, available: true },
        },
        { name: 'stopped-one', status: 'stopped', rss_bytes: null, available: false, stats: null },
      ],
    })
  })

  it('shows host memory totals and per-instance RSS when opened', async () => {
    render(<SystemInfoDialog open onOpenChange={vi.fn()} />)

    expect(await screen.findByText('Host Memory')).toBeInTheDocument()
    expect(await screen.findByText('16.0 GB')).toBeInTheDocument()
    expect(screen.getByText('8.0 GB (50.0%)')).toBeInTheDocument()
    expect(screen.getByTestId('host-memory-bar')).toHaveStyle({ width: '50%' })

    const table = await screen.findByTestId('instance-memory-table')
    expect(table).toHaveTextContent('running-one')
    expect(table).toHaveTextContent('4.0 GB')
    expect(table).toHaveTextContent('12.3')
    expect(table).toHaveTextContent('45.7')
    expect(table).toHaveTextContent('stopped-one')
    expect(table).toHaveTextContent('—')
  })
})
