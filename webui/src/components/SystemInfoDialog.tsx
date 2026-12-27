import type React from 'react'
import { useState, useEffect, useCallback } from 'react'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import SelectInput from '@/components/form/SelectInput'
import {
  RefreshCw,
  AlertCircle,
  Loader2,
  ChevronDown,
  ChevronRight,
  Monitor,
  HelpCircle,
  Info
} from 'lucide-react'
import { serverApi } from '@/lib/api'
import { formatBytes } from '@/lib/utils'
import type { MemoryStats } from '@/types/system'
import { BackendType, type BackendTypeValue } from '@/types/instance'

// Helper to get version from environment
const getAppVersion = (): string => {
  try {
    return (import.meta.env as Record<string, string>).VITE_APP_VERSION || 'unknown'
  } catch {
    return 'unknown'
  }
}

interface SystemInfoDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
}

interface BackendInfo {
  version: string
  devices: string
  help: string
}

const BACKEND_OPTIONS = [
  { value: BackendType.LLAMA_CPP, label: 'Llama Server' },
  { value: BackendType.MLX_LM, label: 'MLX LM' },
  { value: BackendType.VLLM, label: 'vLLM' },
]

const SystemInfoDialog: React.FC<SystemInfoDialogProps> = ({
  open,
  onOpenChange
}) => {
  const [selectedBackend, setSelectedBackend] = useState<BackendTypeValue>(BackendType.LLAMA_CPP)
  const [backendInfo, setBackendInfo] = useState<BackendInfo | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [showHelp, setShowHelp] = useState(false)
  const [memoryStats, setMemoryStats] = useState<MemoryStats | null>(null)
  const [memoryLoading, setMemoryLoading] = useState(false)
  const [memoryError, setMemoryError] = useState<string | null>(null)

  // Fetch backend info
  const fetchBackendInfo = useCallback(async (backend: BackendTypeValue) => {
    if (backend !== BackendType.LLAMA_CPP) {
      setBackendInfo(null)
      setError(null)
      return
    }

    setLoading(true)
    setError(null)

    try {
      const [version, devices, help] = await Promise.all([
        serverApi.getVersion(),
        serverApi.getDevices(),
        serverApi.getHelp()
      ])

      setBackendInfo({ version, devices, help })
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to fetch backend info')
    } finally {
      setLoading(false)
    }
  }, [])

  const fetchMemoryStats = useCallback(async () => {
    setMemoryLoading(true)
    setMemoryError(null)
    try {
      setMemoryStats(await serverApi.getMemory())
    } catch (err) {
      setMemoryError(err instanceof Error ? err.message : 'Failed to fetch memory usage')
    } finally {
      setMemoryLoading(false)
    }
  }, [])

  // Load data when dialog opens or backend changes
  useEffect(() => {
    if (open) {
      void fetchBackendInfo(selectedBackend)
      void fetchMemoryStats()
    }
  }, [open, selectedBackend, fetchBackendInfo, fetchMemoryStats])

  const handleBackendChange = (value: string) => {
    setSelectedBackend(value as BackendTypeValue)
    setShowHelp(false) // Reset help section when switching backends
  }

  const renderBackendSpecificContent = () => {
    if (selectedBackend !== BackendType.LLAMA_CPP) {
      return (
        <div className="flex items-center justify-center py-8">
          <div className="text-center space-y-3">
            <Info className="h-8 w-8 text-gray-400 mx-auto" />
            <div>
              <h3 className="font-semibold text-gray-700">Backend Info Not Available</h3>
              <p className="text-sm text-gray-500 mt-1">
                Information for {BACKEND_OPTIONS.find(b => b.value === selectedBackend)?.label} backend is not yet implemented.
              </p>
            </div>
          </div>
        </div>
      )
    }

    if (loading && !backendInfo) {
      return (
        <div className="flex items-center justify-center py-8">
          <Loader2 className="h-6 w-6 animate-spin text-gray-400" />
          <span className="ml-2 text-gray-400">Loading backend information...</span>
        </div>
      )
    }

    if (error) {
      return (
        <div className="flex items-center gap-2 p-4 bg-destructive/10 border border-destructive/20 rounded-lg">
          <AlertCircle className="h-4 w-4 text-destructive" />
          <span className="text-sm text-destructive">{error}</span>
        </div>
      )
    }

    if (!backendInfo) {
      return null
    }

    return (
      <div className="space-y-6">
        {/* Backend Version Section */}
        <div className="space-y-3">
          <h3 className="font-semibold">
            {BACKEND_OPTIONS.find(b => b.value === selectedBackend)?.label} Version
          </h3>

          <div className="bg-gray-900 rounded-lg p-4">
            <div className="mb-2">
              <span className="text-sm text-gray-400">$ llama-server --version</span>
            </div>
            <pre className="text-sm text-gray-300 whitespace-pre-wrap font-mono">
              {backendInfo.version}
            </pre>
          </div>
        </div>

        {/* Devices Section */}
        <div className="space-y-3">
          <div className="flex items-center gap-2">
            <h3 className="font-semibold">Available Devices</h3>
          </div>

          <div className="bg-gray-900 rounded-lg p-4">
            <div className="mb-2">
              <span className="text-sm text-gray-400">$ llama-server --list-devices</span>
            </div>
            <pre className="text-sm text-gray-300 whitespace-pre-wrap font-mono">
              {backendInfo.devices}
            </pre>
          </div>
        </div>

        {/* Help Section */}
        <div className="space-y-3">
          <Button
            variant="ghost"
            onClick={() => setShowHelp(!showHelp)}
            className="flex items-center gap-2 p-0 h-auto font-semibold"
          >
            {showHelp ? (
              <ChevronDown className="h-4 w-4" />
            ) : (
              <ChevronRight className="h-4 w-4" />
            )}
            <HelpCircle className="h-4 w-4" />
            Command Line Options
          </Button>

          {showHelp && (
            <div className="bg-gray-900 rounded-lg p-4">
              <div className="mb-2">
                <span className="text-sm text-gray-400">$ llama-server --help</span>
              </div>
              <pre className="text-sm text-gray-300 whitespace-pre-wrap font-mono max-h-64 overflow-y-auto">
                {backendInfo.help}
              </pre>
            </div>
          )}
        </div>
      </div>
    )
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-4xl max-w-[calc(100%-2rem)] max-h-[80vh] flex flex-col">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <Monitor className="h-5 w-5" />
            System Information
          </DialogTitle>
          <DialogDescription>
            View system and backend-specific environment and capabilities
          </DialogDescription>
        </DialogHeader>

        <div className="flex-1 overflow-y-auto">
          <div className="space-y-6">
            {/* Llamactl Version Section - Always shown */}
            <div className="space-y-3">
              <h3 className="font-semibold">Llamactl Version</h3>
              <div className="bg-gray-900 rounded-lg p-4">
                <pre className="text-sm text-gray-300 whitespace-pre-wrap font-mono">
                  {getAppVersion()}
                </pre>
              </div>
            </div>

            {/* Host Memory Section - Always shown */}
            <div className="space-y-3">
              <div className="flex items-center gap-2">
                <h3 className="font-semibold">Host Memory</h3>
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => void fetchMemoryStats()}
                  disabled={memoryLoading}
                  data-testid="refresh-memory-button"
                >
                  {memoryLoading ? (
                    <Loader2 className="h-4 w-4 animate-spin" />
                  ) : (
                    <RefreshCw className="h-4 w-4" />
                  )}
                </Button>
              </div>

              {memoryError && (
                <div className="flex items-center gap-2 p-4 bg-destructive/10 border border-destructive/20 rounded-lg">
                  <AlertCircle className="h-4 w-4 text-destructive" />
                  <span className="text-sm text-destructive">{memoryError}</span>
                </div>
              )}

              {memoryStats && (
                <div className="space-y-3">
                  <div className="bg-gray-900 rounded-lg p-4 space-y-2">
                    <div className="flex justify-between text-sm">
                      <span className="text-gray-400">Total</span>
                      <span className="text-gray-300">{formatBytes(memoryStats.host.total_bytes)}</span>
                    </div>
                    <div className="flex justify-between text-sm">
                      <span className="text-gray-400">Used</span>
                      <span className="text-gray-300">{formatBytes(memoryStats.host.used_bytes)} ({memoryStats.host.used_percent.toFixed(1)}%)</span>
                    </div>
                    <div className="flex justify-between text-sm">
                      <span className="text-gray-400">Available</span>
                      <span className="text-gray-300">{formatBytes(memoryStats.host.available_bytes)}</span>
                    </div>
                    <div className="h-2 rounded-full bg-gray-700 overflow-hidden">
                      <div
                        className="h-full bg-primary"
                        style={{ width: `${Math.min(100, Math.max(0, memoryStats.host.used_percent))}%` }}
                        data-testid="host-memory-bar"
                      />
                    </div>
                  </div>

                  {memoryStats.instances.length > 0 && (
                    <div className="overflow-x-auto">
                      <table className="w-full text-sm" data-testid="instance-memory-table">
                        <thead>
                          <tr className="text-left text-muted-foreground">
                            <th className="py-1 pr-4 font-medium">Instance</th>
                            <th className="py-1 pr-4 font-medium">Status</th>
                            <th className="py-1 pr-4 font-medium">Memory (RSS)</th>
                            <th className="py-1 pr-4 font-medium">Prompt tok/s</th>
                            <th className="py-1 font-medium">Generation tok/s</th>
                          </tr>
                        </thead>
                        <tbody>
                          {memoryStats.instances.map((entry) => (
                            <tr key={entry.name} className="border-t border-border">
                              <td className="py-1 pr-4">{entry.name}</td>
                              <td className="py-1 pr-4">{entry.status}</td>
                              <td className="py-1 pr-4">
                                {entry.available && entry.rss_bytes !== null
                                  ? formatBytes(entry.rss_bytes)
                                  : '—'}
                              </td>
                              <td className="py-1 pr-4">
                                {entry.stats?.available ? `${entry.stats.prompt_toks_per_sec.toFixed(1)}` : '—'}
                              </td>
                              <td className="py-1">
                                {entry.stats?.available ? `${entry.stats.generation_toks_per_sec.toFixed(1)}` : '—'}
                              </td>
                            </tr>
                          ))}
                        </tbody>
                      </table>
                    </div>
                  )}
                </div>
              )}
            </div>

            {/* Backend Selection Section */}
            <div className="space-y-3">
              <h3 className="font-semibold">Backend Information</h3>
              <div className="flex items-center gap-3">
                <div className="flex-1">
                  <SelectInput
                    id="backend-select"
                    label=""
                    value={selectedBackend}
                    onChange={(value) => handleBackendChange(value || BackendType.LLAMA_CPP)}
                    options={BACKEND_OPTIONS}
                    className="text-sm"
                  />
                </div>
                {selectedBackend === BackendType.LLAMA_CPP && (
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => void fetchBackendInfo(selectedBackend)}
                    disabled={loading}
                  >
                    {loading ? (
                      <Loader2 className="h-4 w-4 animate-spin" />
                    ) : (
                      <RefreshCw className="h-4 w-4" />
                    )}
                  </Button>
                )}
              </div>
            </div>

            {/* Backend-specific content */}
            {renderBackendSpecificContent()}
          </div>
        </div>

        <DialogFooter>
          <Button onClick={() => onOpenChange(false)}>
            Close
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

export default SystemInfoDialog