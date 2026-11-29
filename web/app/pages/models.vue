<script setup lang="ts">
import type { DropdownMenuItem, TableColumn } from '@nuxt/ui'
import type { CatalogModel, ModelInfo, ModelsResponse } from '~/types/admin'

const api = useAdminApi()
const { data, status, refresh } = await useAsyncData('models', () => api<ModelsResponse>('/models'))
const { catalog, editable, load, write } = useCatalog()
await useAsyncData('catalog', () => load().then(() => true))
// A write answers with the new catalog and this node already serves it: show it.
watch(() => catalog.value?.revision, () => refresh())

const editOpen = ref(false)
const editing = ref<CatalogModel | null>(null)
const historyOpen = ref(false)
const deleting = ref<string | null>(null)
const deleteOpen = computed({ get: () => deleting.value !== null, set: (v) => { if (!v) deleting.value = null } })

function openEdit(name: string | null) {
  editing.value = name ? catalog.value?.models.find(m => m.name === name) ?? null : null
  editOpen.value = true
}

function actions(id: string): DropdownMenuItem[][] {
  return [
    [{ label: 'Edit', icon: 'i-lucide-pencil', onSelect: () => openEdit(id) }],
    [{ label: 'Delete', icon: 'i-lucide-trash-2', color: 'error' as const, onSelect: () => { deleting.value = id } }],
  ]
}

async function remove() {
  const name = deleting.value
  deleting.value = null
  if (name) await write('DELETE', `/models/${encodeURIComponent(name)}`, null, `Deleted model ${name}`)
}

const columns: TableColumn<ModelInfo>[] = [
  { accessorKey: 'id', header: 'Model (client name)' },
  { accessorKey: 'provider', header: 'Provider' },
  { accessorKey: 'upstream', header: 'Upstream model' },
  { id: 'price', header: 'Price / 1M tokens' },
  { id: 'actions', header: '' },
]
</script>

<template>
  <UDashboardPanel id="models">
    <template #header>
      <UDashboardNavbar title="Models">
        <template #leading>
          <UDashboardSidebarCollapse />
        </template>
        <template #right>
          <UButton icon="i-lucide-history" label="History" color="neutral" variant="ghost" @click="historyOpen = true" />
          <UButton v-if="editable" icon="i-lucide-plus" label="Add model" @click="openEdit(null)" />
        </template>
      </UDashboardNavbar>
    </template>

    <template #body>
      <UAlert
        icon="i-lucide-info"
        color="neutral"
        variant="subtle"
        :title="catalog?.mode === 'file'
          ? 'The catalog is managed by the config file (catalog.mode: file): change the file to change models.'
          : `Models and providers are stored in the database catalog (revision ${catalog?.revision ?? '-'}). Changes reach every node within seconds.`"
        :description="data?.passthrough
          ? 'Passthrough is on: clients can also call <provider>/<model>, e.g. openrouter/openai/gpt-4o-mini.'
          : 'Passthrough is off: clients can only call the aliases below.'"
      />

      <div class="flex flex-wrap items-center gap-2">
        <span class="text-sm text-muted">Providers:</span>
        <UBadge v-for="p in data?.providers ?? []" :key="p" :label="p" color="neutral" variant="outline" />
      </div>

      <UTable :data="data?.data ?? []" :columns="columns" :loading="status === 'pending'">
        <template #id-cell="{ row }">
          <code>{{ row.original.id }}</code>
        </template>
        <template #provider-cell="{ row }">
          <div v-for="(t, i) in row.original.targets" :key="i">
            {{ t.provider }}
            <span v-if="row.original.policy === 'round_robin'" class="text-muted">(weight {{ t.weight }})</span>
          </div>
          <span v-if="row.original.targets.length > 1" class="text-xs text-muted">{{ row.original.policy.replace('_', ' ') }}, falls back in order</span>
        </template>
        <template #upstream-cell="{ row }">
          <div v-for="(t, i) in row.original.targets" :key="i">
            <code class="text-muted">{{ t.upstream }}</code>
          </div>
        </template>
        <template #price-cell="{ row }">
          <div v-for="(t, i) in row.original.targets" :key="i">
            <span v-if="t.price" class="tabular-nums">
              in ${{ t.price.input }} / out ${{ t.price.output }}
            </span>
            <span v-else class="text-muted">provider-reported or free</span>
          </div>
        </template>
        <template #actions-cell="{ row }">
          <UDropdownMenu v-if="editable" :items="actions(row.original.id)" :content="{ align: 'end' }">
            <UButton icon="i-lucide-ellipsis" color="neutral" variant="ghost" size="sm" aria-label="Actions" />
          </UDropdownMenu>
        </template>
      </UTable>
    </template>
  </UDashboardPanel>

  <ModelModal v-model:open="editOpen" :model="editing" />
  <CatalogHistory v-model:open="historyOpen" />
  <UModal v-model:open="deleteOpen" title="Delete model?" :description="`Clients can no longer call ${deleting}. API keys that list it keep the name.`">
    <template #footer>
      <div class="flex w-full justify-end gap-2">
        <UButton label="Cancel" color="neutral" variant="outline" @click="deleting = null" />
        <UButton label="Delete" color="error" @click="remove" />
      </div>
    </template>
  </UModal>
</template>
