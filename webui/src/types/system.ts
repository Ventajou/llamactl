export interface HostMemory {
  total_bytes: number
  available_bytes: number
  used_bytes: number
  used_percent: number
}

export interface InstanceMemory {
  name: string
  status: string
  // null when unavailable: not running, Docker, or remote
  rss_bytes: number | null
  available: boolean
}

export interface MemoryStats {
  host: HostMemory
  instances: InstanceMemory[]
}
