import type { AccountInput, CatalogAccount, CatalogModel, CatalogProvider, CreditConfig, CreditType, ProviderInput } from '~/types/admin'

// Form state for the catalog dialogs, and its conversion to the admin API bodies
// (spec-0006 section 8.2). Number fields are kept as text while editing.

export interface AccountForm {
  name: string
  /** keep: leave the key as it is (edit only) */
  keyMode: 'keep' | 'none' | 'reference' | 'typed'
  keyRef: string
  apiKey: string
  weight: string
  baseUrl: string
  headers: string
  workspaceId: string
  /** none: not tracked (a select item cannot have the value '') */
  creditType: 'none' | CreditType
  creditUsd: string
  creditCycleDay: string
  creditTimezone: string
}

export function emptyAccountForm(name = ''): AccountForm {
  return { name, keyMode: 'reference', keyRef: '', apiKey: '', weight: '', baseUrl: '', headers: '', workspaceId: '', creditType: 'none', creditUsd: '', creditCycleDay: '', creditTimezone: '' }
}

export function accountFormFrom(a: CatalogAccount): AccountForm {
  return {
    name: a.name,
    keyMode: 'keep',
    keyRef: a.key_ref,
    apiKey: '',
    weight: a.weight?.toString() ?? '',
    baseUrl: a.base_url,
    headers: formatPairs(a.headers),
    workspaceId: a.workspace_id,
    creditType: a.credit?.type ?? 'none',
    creditUsd: a.credit?.usd?.toString() ?? '',
    creditCycleDay: a.credit?.cycle_day?.toString() ?? '',
    creditTimezone: a.credit?.timezone ?? '',
  }
}

export function accountInput(f: AccountForm): AccountInput {
  const out: AccountInput = {
    name: f.name.trim(),
    weight: optNumber(f.weight),
    base_url: f.baseUrl.trim(),
    headers: parsePairs(f.headers),
    workspace_id: f.workspaceId.trim(),
  }
  if (f.keyMode === 'reference') out.key_ref = f.keyRef.trim()
  if (f.keyMode === 'none') out.key_ref = ''
  if (f.keyMode === 'typed') out.api_key = f.apiKey.trim()
  if (f.creditType !== 'none') {
    const c: CreditConfig = { type: f.creditType }
    if (f.creditType !== 'prepaid') {
      c.usd = optNumber(f.creditUsd)
      c.cycle_day = optNumber(f.creditCycleDay)
      c.timezone = f.creditTimezone.trim() || undefined
    }
    out.credit = c
  }
  return out
}

export interface ProviderForm {
  name: string
  type: CatalogProvider['type']
  baseUrl: string
  headers: string
  workspaceId: string
  openaiFormat: string
  promptCache: string
  policy: CatalogProvider['policy']
  sticky: CatalogProvider['sticky']
  maxAttempts: string
  cooldown: string
}

export function emptyProviderForm(): ProviderForm {
  return { name: '', type: 'openai', baseUrl: '', headers: '', workspaceId: '', openaiFormat: 'native', promptCache: 'auto', policy: 'priority', sticky: 'none', maxAttempts: '', cooldown: '30s' }
}

export function providerFormFrom(p: CatalogProvider): ProviderForm {
  return {
    name: p.name,
    type: p.type,
    baseUrl: p.base_url,
    headers: formatPairs(p.headers),
    workspaceId: p.workspace_id,
    openaiFormat: p.openai_format,
    promptCache: p.prompt_cache || 'auto',
    policy: p.policy,
    sticky: p.sticky,
    maxAttempts: p.max_attempts ? String(p.max_attempts) : '',
    cooldown: p.cooldown,
  }
}

export function providerInput(f: ProviderForm): ProviderInput {
  const anthropic = f.type === 'anthropic'
  return {
    name: f.name.trim(),
    type: f.type,
    base_url: f.baseUrl.trim(),
    headers: parsePairs(f.headers),
    workspace_id: anthropic ? f.workspaceId.trim() : '',
    openai_format: anthropic ? f.openaiFormat : '',
    prompt_cache: anthropic && f.openaiFormat === 'native' ? f.promptCache : '',
    policy: f.policy,
    sticky: f.policy === 'round_robin' ? f.sticky : 'none',
    max_attempts: optNumber(f.maxAttempts) ?? 0,
    cooldown: f.cooldown.trim(),
  }
}

/** A model being edited: prices and weights as text. */
export interface TargetForm {
  provider: string
  upstream: string
  weight: string
  openai: boolean
  anthropic: boolean
  priceIn: string
  priceOut: string
  priceCached: string
  priceWrite: string
}

export interface ModelForm {
  name: string
  policy: CatalogModel['policy']
  sticky: CatalogModel['sticky']
  maxAttempts: string
  targets: TargetForm[]
}

export function emptyTargetForm(provider = ''): TargetForm {
  return { provider, upstream: '', weight: '', openai: false, anthropic: false, priceIn: '', priceOut: '', priceCached: '', priceWrite: '' }
}

export function modelFormFrom(m: CatalogModel): ModelForm {
  return {
    name: m.name,
    policy: m.policy,
    sticky: m.sticky,
    maxAttempts: m.max_attempts ? String(m.max_attempts) : '',
    targets: m.targets.map(t => ({
      provider: t.provider,
      upstream: t.upstream,
      weight: t.weight?.toString() ?? '',
      openai: t.formats.includes('openai'),
      anthropic: t.formats.includes('anthropic'),
      priceIn: t.price?.input?.toString() ?? '',
      priceOut: t.price?.output?.toString() ?? '',
      priceCached: t.price?.cached_input ? String(t.price.cached_input) : '',
      priceWrite: t.price?.cache_write ? String(t.price.cache_write) : '',
    })),
  }
}

/** The model body. Formats left empty get the provider type's defaults; the model's formats are the union. */
export function modelInput(f: ModelForm): CatalogModel {
  return {
    name: f.name.trim(),
    formats: [],
    policy: f.policy,
    sticky: f.policy === 'round_robin' ? f.sticky : 'none',
    max_attempts: optNumber(f.maxAttempts) ?? 0,
    targets: f.targets.map((t) => {
      const priced = t.priceIn !== '' || t.priceOut !== ''
      return {
        provider: t.provider,
        upstream: t.upstream.trim(),
        weight: optNumber(t.weight),
        formats: [...(t.openai ? ['openai' as const] : []), ...(t.anthropic ? ['anthropic' as const] : [])],
        price: priced
          ? { input: optNumber(t.priceIn) ?? 0, output: optNumber(t.priceOut) ?? 0, cached_input: optNumber(t.priceCached) ?? 0, cache_write: optNumber(t.priceWrite) }
          : undefined,
      }
    }),
  }
}
