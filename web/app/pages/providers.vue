<script setup lang="ts">
import type { DropdownMenuItem, TableColumn } from '@nuxt/ui'
import type { AccountState, CatalogAccount, CatalogProvider, CreditEntry, CreditEntryInput, CreditState, ListResponse, ProvidersResponse } from '~/types/admin'

const api = useAdminApi()
const toast = useToast()
const { canWrite } = useSession()
const { data, status, refresh } = await useAsyncData('providers', () => api<ProvidersResponse>('/providers'))
const { catalog, editable, load, write } = useCatalog()
await useAsyncData('catalog', () => load().then(() => true))
// A write answers with the new catalog and this node already serves it: show it.
watch(() => catalog.value?.revision, () => refresh())

// ---- catalog edits (spec-0006 section 8) ----

const stored = (name: string) => catalog.value?.providers.find(p => p.name === name) ?? null
const providerOpen = ref(false)
const providerEditing = ref<CatalogProvider | null>(null)
const accountOpen = ref(false)
const accountProvider = ref<CatalogProvider | null>(null)
const accountEditing = ref<CatalogAccount | null>(null)
const deleting = ref<{ provider: string, account?: string } | null>(null)
const deleteOpen = computed({ get: () => deleting.value !== null, set: (v) => { if (!v) deleting.value = null } })

function openProvider(name: string | null) {
  providerEditing.value = name ? stored(name) : null
  providerOpen.value = true
}

function openAccount(provider: string, account: string | null) {
  const p = stored(provider)
  accountProvider.value = p
  accountEditing.value = account ? p?.accounts.find(a => a.name === account) ?? null : null
  accountOpen.value = true
}

async function moveAccount(provider: string, account: string, by: number) {
  const p = stored(provider)
  if (!p) return
  const order = p.accounts.map(a => a.name)
  const i = order.indexOf(account)
  const j = i + by
  if (i < 0 || j < 0 || j >= order.length) return
  ;[order[i], order[j]] = [order[j]!, order[i]!]
  await write('PUT', `/providers/${encodeURIComponent(provider)}`, { ...providerInput(providerFormFrom(p)), account_order: order }, `Moved ${provider}/${account}`)
}

function accountActions(provider: string, account: string): DropdownMenuItem[][] {
  const names = stored(provider)?.accounts.map(a => a.name) ?? []
  const i = names.indexOf(account)
  return [
    [
      { label: 'Edit', icon: 'i-lucide-pencil', onSelect: () => openAccount(provider, account) },
      { label: 'Move up', icon: 'i-lucide-arrow-up', disabled: i <= 0, onSelect: () => moveAccount(provider, account, -1) },
      { label: 'Move down', icon: 'i-lucide-arrow-down', disabled: i < 0 || i >= names.length - 1, onSelect: () => moveAccount(provider, account, 1) },
    ],
    [{ label: 'Delete', icon: 'i-lucide-trash-2', color: 'error' as const, disabled: names.length <= 1, onSelect: () => { deleting.value = { provider, account } } }],
  ]
}

async function remove() {
  const d = deleting.value
  deleting.value = null
  if (!d) return
  const p = encodeURIComponent(d.provider)
  if (d.account) await write('DELETE', `/providers/${p}/accounts/${encodeURIComponent(d.account)}`, null, `Deleted account ${d.provider}/${d.account}`)
  else await write('DELETE', `/providers/${p}`, null, `Deleted provider ${d.provider}`)
}

function keyText(provider: string, account: string) {
  const a = stored(provider)?.accounts.find(x => x.name === account)
  if (!a) return ''
  if (a.key_form === 'encrypted') return a.key_hint ? `encrypted, ...${a.key_hint}` : 'encrypted'
  return a.key_form === 'reference' ? a.key_ref : 'no key'
}

const columns: TableColumn<AccountState>[] = [
  { accessorKey: 'name', header: 'Account' },
  { id: 'key', header: 'Key' },
  { accessorKey: 'weight', header: 'Weight' },
  { accessorKey: 'state', header: 'State' },
  { accessorKey: 'credit', header: 'Credit' },
  { accessorKey: 'last_error', header: 'Last error' },
  { id: 'actions', header: '' },
]

function policyText(p: { policy: string, sticky: string, max_attempts: number, cooldown: string }) {
  const sticky = p.sticky !== 'none' ? `, sticky by ${p.sticky.replace('_', ' ')}` : ''
  return `${p.policy.replace('_', ' ')}${sticky} - up to ${p.max_attempts} tries - rest ${p.cooldown}`
}

function fmtTime(s?: string) {
  return s ? new Date(s).toLocaleTimeString() : ''
}

const usd = (n = 0) => (n < 0 ? '-$' : '$') + Math.abs(n).toFixed(2)
const creditColor = { ok: 'success', warning: 'warning', exhausted: 'error' } as const
const creditLabel = { monthly: 'Plan credit', prepaid: 'Prepaid', payg: 'Pay-as-you-go' } as const

// The cycle in the credit's own time zone; cycle_end is exclusive, so the last day is the day before.
function cycleText(c: CreditState) {
  if (!c.cycle_start || !c.cycle_end) return ''
  const day = (ms: number) => new Date(ms).toLocaleDateString(undefined, { timeZone: c.timezone || 'UTC', day: 'numeric', month: 'short' })
  return `${day(Date.parse(c.cycle_start))} - ${day(Date.parse(c.cycle_end) - 1)} (${c.timezone || 'UTC'})`
}

function creditText(c: CreditState) {
  switch (c.type) {
    case 'monthly': return `${usd(c.spent_usd)} of ${usd(c.usd)} used`
    case 'payg': return `${usd(c.spent_usd)} of ${usd(c.usd)} budget`
    case 'prepaid': return c.since ? `${usd(c.balance_usd)} left of ${usd(c.topups_usd)}` : 'No top-up yet'
  }
}

// ---- prepaid ledger ----

const ledgerOpen = ref(false)
const ledgerFor = ref<{ provider: string, account: string } | null>(null)
const entries = ref<CreditEntry[]>([])
const saving = ref(false)
const form = reactive({ usd: '', note: '', date: '' })

const entryColumns: TableColumn<CreditEntry>[] = [
  { accessorKey: 'at', header: 'Date', cell: ({ row }) => new Date(row.original.at).toLocaleDateString() },
  { accessorKey: 'usd', header: 'USD' },
  { accessorKey: 'note', header: 'Note' },
  { accessorKey: 'actor', header: 'By' },
]

async function loadEntries() {
  if (!ledgerFor.value) return
  const res = await api<ListResponse<CreditEntry>>('/credit-entries', { query: ledgerFor.value })
  entries.value = res.data
}

async function openLedger(provider: string, account: string) {
  ledgerFor.value = { provider, account }
  Object.assign(form, { usd: '', note: '', date: '' })
  entries.value = []
  ledgerOpen.value = true
  try {
    await loadEntries()
  }
  catch (err) {
    toast.add({ title: 'Could not load the ledger', description: apiErrorMessage(err), color: 'error' })
  }
}

async function addEntry() {
  if (!ledgerFor.value) return
  const amount = Number(form.usd)
  if (!Number.isFinite(amount) || amount === 0) {
    toast.add({ title: 'Enter an amount other than 0', color: 'error' })
    return
  }
  saving.value = true
  const body: CreditEntryInput = {
    ...ledgerFor.value,
    usd: amount,
    note: form.note.trim(),
    // A chosen day means the start of that day, local time; empty means now.
    at: form.date ? new Date(`${form.date}T00:00:00`).toISOString() : undefined,
  }
  try {
    await api<CreditEntry>('/credit-entries', { method: 'POST', body })
    toast.add({ title: `Recorded ${usd(amount)} for ${body.provider}/${body.account}`, color: 'success' })
    Object.assign(form, { usd: '', note: '', date: '' })
    await Promise.all([loadEntries(), refresh()])
  }
  catch (err) {
    toast.add({ title: 'Could not record the entry', description: apiErrorMessage(err), color: 'error' })
  }
  finally {
    saving.value = false
  }
}
</script>

<template>
  <UDashboardPanel id="providers">
    <template #header>
      <UDashboardNavbar title="Providers">
        <template #leading>
          <UDashboardSidebarCollapse />
        </template>
        <template #right>
          <UButton icon="i-lucide-refresh-cw" color="neutral" variant="ghost" :loading="status === 'pending'" @click="refresh()" />
          <UButton v-if="editable" icon="i-lucide-plus" label="Add provider" @click="openProvider(null)" />
        </template>
      </UDashboardNavbar>
    </template>

    <template #body>
      <UAlert
        icon="i-lucide-info"
        color="neutral"
        variant="subtle"
        title="Account state is shared by all gateway nodes."
        description="An account rests after a rate limit, outage, bad key or no credits, and the next account takes its requests on every node. Credit spend is the cost the gateway metered, so it can differ a little from the provider's bill."
      />

      <UAlert
        v-if="catalog?.mode === 'file'"
        icon="i-lucide-file-lock"
        color="warning"
        variant="subtle"
        title="The catalog is managed by the config file (catalog.mode: file). Change the file to change providers and accounts."
      />

      <UCard v-for="p in data?.data ?? []" :key="p.name">
        <template #header>
          <div class="flex flex-wrap items-center gap-2">
            <code class="font-semibold">{{ p.name }}</code>
            <UBadge :label="p.type" color="neutral" variant="outline" />
            <span class="text-sm text-muted">{{ policyText(p) }}</span>
            <div v-if="editable" class="ms-auto flex gap-1">
              <UButton icon="i-lucide-plus" label="Account" size="xs" color="neutral" variant="outline" @click="openAccount(p.name, null)" />
              <UButton icon="i-lucide-pencil" label="Edit" size="xs" color="neutral" variant="outline" @click="openProvider(p.name)" />
              <UButton icon="i-lucide-trash-2" size="xs" color="error" variant="ghost" aria-label="Delete provider" @click="deleting = { provider: p.name }" />
            </div>
          </div>
        </template>
        <UTable :data="p.accounts" :columns="columns">
          <template #name-cell="{ row }">
            <code>{{ row.original.name }}</code>
          </template>
          <template #key-cell="{ row }">
            <code class="text-sm text-muted">{{ keyText(p.name, row.original.name) }}</code>
          </template>
          <template #actions-cell="{ row }">
            <UDropdownMenu v-if="editable" :items="accountActions(p.name, row.original.name)" :content="{ align: 'end' }">
              <UButton icon="i-lucide-ellipsis" color="neutral" variant="ghost" size="sm" aria-label="Account actions" />
            </UDropdownMenu>
          </template>
          <template #weight-cell="{ row }">
            <span v-if="p.policy === 'round_robin'" class="tabular-nums">{{ row.original.weight }}</span>
            <span v-else class="text-muted">-</span>
          </template>
          <template #state-cell="{ row }">
            <UBadge v-if="row.original.state === 'ok'" label="ok" color="success" variant="subtle" />
            <UBadge v-else :label="`resting until ${fmtTime(row.original.cooldown_until)}`" color="warning" variant="subtle" />
          </template>
          <template #credit-cell="{ row }">
            <div v-if="row.original.credit" class="min-w-56 space-y-1">
              <div class="flex items-center justify-between gap-2 text-sm">
                <span class="text-muted">{{ creditLabel[row.original.credit.type] }}</span>
                <UBadge :label="`${row.original.credit.used_percent}%`" :color="creditColor[row.original.credit.level]" variant="subtle" />
              </div>
              <div class="text-sm tabular-nums">{{ creditText(row.original.credit) }}</div>
              <UProgress :model-value="Math.min(row.original.credit.used_percent, 100)" :color="creditColor[row.original.credit.level]" size="xs" />
              <div v-if="row.original.credit.type !== 'prepaid'" class="text-xs text-muted">{{ cycleText(row.original.credit) }}</div>
              <UButton
                v-else
                size="xs"
                variant="link"
                class="px-0"
                :icon="canWrite ? 'i-lucide-plus' : 'i-lucide-list'"
                :label="canWrite ? 'Top-ups' : 'Ledger'"
                @click="openLedger(p.name, row.original.name)"
              />
            </div>
            <span v-else class="text-muted">-</span>
          </template>
          <template #last_error-cell="{ row }">
            <span v-if="row.original.last_error" class="text-sm">
              {{ row.original.last_error }}
              <span class="text-muted">at {{ fmtTime(row.original.last_error_at) }}</span>
            </span>
            <span v-else class="text-muted">-</span>
          </template>
        </UTable>
      </UCard>
    </template>
  </UDashboardPanel>

  <ProviderModal v-model:open="providerOpen" :provider="providerEditing" />
  <AccountModal v-model:open="accountOpen" :provider="accountProvider" :account="accountEditing" />
  <UModal
    v-model:open="deleteOpen"
    :title="deleting?.account ? 'Delete account?' : 'Delete provider?'"
    :description="deleting?.account
      ? `${deleting.provider}/${deleting.account} takes no more requests. Its prepaid ledger stays in the database.`
      : `${deleting?.provider} and all its accounts are removed. A provider that a model still uses cannot be deleted: change or delete those models first.`"
  >
    <template #footer>
      <div class="flex w-full justify-end gap-2">
        <UButton label="Cancel" color="neutral" variant="outline" @click="deleting = null" />
        <UButton label="Delete" color="error" @click="remove" />
      </div>
    </template>
  </UModal>

  <UModal
    v-model:open="ledgerOpen"
    :title="`Ledger of ${ledgerFor?.provider}/${ledgerFor?.account}`"
    description="Top-ups and corrections of this prepaid account. Entries cannot be changed or deleted: record a negative amount to correct the balance."
  >
    <template #body>
      <div class="space-y-4">
        <form v-if="canWrite" id="add-entry" class="space-y-3" @submit.prevent="addEntry">
          <div class="grid grid-cols-2 gap-3">
            <UFormField label="Amount (USD)" help="Negative corrects the balance.">
              <UInput v-model="form.usd" type="number" step="0.01" placeholder="50" class="w-full" autofocus />
            </UFormField>
            <UFormField label="Date" help="When the money arrived. Empty = now.">
              <UInput v-model="form.date" type="date" class="w-full" />
            </UFormField>
          </div>
          <UFormField label="Note">
            <UInput v-model="form.note" maxlength="200" placeholder="invoice number" class="w-full" />
          </UFormField>
        </form>
        <UTable :data="entries" :columns="entryColumns" :empty="'No entries yet'">
          <template #usd-cell="{ row }">
            <span class="tabular-nums" :class="row.original.usd < 0 ? 'text-error' : ''">{{ usd(row.original.usd) }}</span>
          </template>
        </UTable>
      </div>
    </template>
    <template #footer>
      <div class="flex w-full justify-end gap-2">
        <UButton label="Close" color="neutral" variant="outline" @click="ledgerOpen = false" />
        <UButton v-if="canWrite" type="submit" form="add-entry" label="Record" :loading="saving" />
      </div>
    </template>
  </UModal>
</template>
