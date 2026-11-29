import type { CatalogView } from '~/types/admin'

/**
 * The stored catalog (spec-0006 section 8). Every write sends the revision it is based
 * on (If-Match) and gets the whole new catalog back. A 412 means someone else changed
 * it first: the catalog is read again and the admin retries.
 */
export function useCatalog() {
  const api = useAdminApi()
  const toast = useToast()
  const { canWrite } = useSession()
  const catalog = useState<CatalogView | null>('catalog', () => null)
  const editable = computed(() => canWrite.value && !!catalog.value?.writable)

  async function load() {
    catalog.value = await api<CatalogView>('/catalog')
  }

  /** Sends one write. Returns true when it was committed. */
  async function write(method: 'POST' | 'PUT' | 'DELETE', path: string, body: unknown, done: string): Promise<boolean> {
    if (!catalog.value) return false
    try {
      catalog.value = await api<CatalogView>(path, {
        method,
        body: method === 'DELETE' ? undefined : (body as Record<string, unknown>),
        headers: { 'If-Match': `"${catalog.value.revision}"` },
      })
      toast.add({ title: done, description: `Catalog revision ${catalog.value.revision}`, color: 'success' })
      return true
    }
    catch (err) {
      const status = (err as { status?: number }).status
      if (status === 412) {
        await load().catch(() => {})
        toast.add({ title: 'Someone else changed the catalog first', description: 'The page now shows the latest catalog. Check it and try again.', color: 'warning' })
      }
      else {
        toast.add({ title: 'Not saved', description: apiErrorMessage(err), color: 'error' })
      }
      return false
    }
  }

  return { catalog, editable, load, write }
}

/** "k=v" lines to a map, for headers. */
export function parsePairs(text: string): Record<string, string> {
  const out: Record<string, string> = {}
  for (const line of text.split('\n')) {
    const i = line.indexOf('=')
    if (i > 0) out[line.slice(0, i).trim()] = line.slice(i + 1).trim()
  }
  return out
}

export function formatPairs(m: Record<string, string> | undefined): string {
  return Object.entries(m ?? {}).map(([k, v]) => `${k}=${v}`).join('\n')
}

/** A number field: '' (or not a number) is undefined. */
export function optNumber(v: string | number | undefined): number | undefined {
  if (v === '' || v === undefined || v === null) return undefined
  const n = Number(v)
  return Number.isFinite(n) ? n : undefined
}
