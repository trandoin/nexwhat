/**
 * Lightweight organization-scoped Stale-While-Revalidate (SWR) cache for Axios GET requests.
 * - Instant 0ms reads for cached data
 * - Background revalidation when stale (fresh TTL 15s, stale window 5m)
 * - In-flight request deduplication
 * - Automatic prefix invalidation on POST / PUT / PATCH / DELETE mutations
 */

interface CacheEntry {
  response: any
  timestamp: number
}

const FRESH_TTL_MS = 15 * 1000       // Serve from cache without network call for 15s
const STALE_TTL_MS = 5 * 60 * 1000   // Serve stale immediately & revalidate in background up to 5m

const cache = new Map<string, CacheEntry>()
const inFlight = new Map<string, Promise<any>>()

const BYPASS_PREFIXES = [
  '/auth/',
  '/health',
  '/ws',
  '/media/',
  '/export',
  '/download',
]

export function shouldSkipSWRCache(url: string, config?: any): boolean {
  if (!url) return true
  if (config?.skipCache === true) return true
  if (config?.responseType && config.responseType !== 'json') return true
  const normalized = url.startsWith('/') ? url : `/${url}`
  return BYPASS_PREFIXES.some(p => normalized.includes(p))
}

export function buildSWRKey(url: string, params?: any): string {
  const orgId = localStorage.getItem('selected_organization_id') || 'default'
  let paramStr = ''
  if (params && typeof params === 'object') {
    const keys = Object.keys(params).sort()
    paramStr = keys.map(k => `${k}=${String(params[k])}`).join('&')
  }
  return `${orgId}::${url}::${paramStr}`
}

export function getSWREntry(key: string): { response: any; isFresh: boolean; isStale: boolean } | null {
  const entry = cache.get(key)
  if (!entry) return null
  const age = Date.now() - entry.timestamp
  if (age <= FRESH_TTL_MS) {
    return { response: entry.response, isFresh: true, isStale: false }
  }
  if (age <= STALE_TTL_MS) {
    return { response: entry.response, isFresh: false, isStale: true }
  }
  cache.delete(key)
  return null
}

export function setSWREntry(key: string, response: any): void {
  // Keep memory bounded at ~200 entries
  if (cache.size > 200) {
    const oldestKey = cache.keys().next().value
    if (oldestKey) cache.delete(oldestKey)
  }
  cache.set(key, { response, timestamp: Date.now() })
}

export function getInFlight(key: string): Promise<any> | undefined {
  return inFlight.get(key)
}

export function setInFlight(key: string, promise: Promise<any>): void {
  inFlight.set(key, promise)
  promise.finally(() => {
    if (inFlight.get(key) === promise) {
      inFlight.delete(key)
    }
  })
}

/**
 * Invalidate all cached GETs belonging to the same top-level API resource
 * (e.g. POST /knowledge/text invalidates all /knowledge/* cache keys).
 */
export function invalidateSWRByUrl(url?: string): void {
  if (!url) return
  const clean = url.split('?')[0]
  const segments = clean.split('/').filter(Boolean)
  if (segments.length === 0) return

  // Match first segment (e.g. "/agents", "/knowledge", "/chatbot", "/campaigns", "/contacts")
  const prefix = `/${segments[0]}`
  for (const key of Array.from(cache.keys())) {
    if (key.includes(`::${prefix}`)) {
      cache.delete(key)
    }
  }
}

export function clearSWRCache(): void {
  cache.clear()
  inFlight.clear()
}
