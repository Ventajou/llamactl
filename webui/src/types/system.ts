export interface HostMemory {
  total_bytes: number
  available_bytes: number
  used_bytes: number
  used_percent: number
}

export interface InstanceStats {
  prompt_toks_per_sec: number
  generation_toks_per_sec: number
  available: boolean
}

export interface InstanceMemory {
  name: string
  status: string
  // null when unavailable: not running, Docker, or remote
  rss_bytes: number | null
  available: boolean
  // null when unavailable: not running, MLX/custom backend, metrics
  // endpoint unreachable, or no baseline sample yet
  stats: InstanceStats | null
}

export interface MemoryStats {
  host: HostMemory
  instances: InstanceMemory[]
}
