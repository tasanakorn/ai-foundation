<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui'
import type { CatalogChange, ListResponse } from '~/types/admin'

/** The catalog's change history: one row per revision (spec-0006 section 4.3). */
const open = defineModel<boolean>('open', { required: true })
const api = useAdminApi()
const toast = useToast()
const changes = ref<CatalogChange[]>([])
const loading = ref(false)

watch(open, async (v) => {
  if (!v) return
  loading.value = true
  try {
    changes.value = (await api<ListResponse<CatalogChange>>('/catalog/changes', { query: { limit: 100 } })).data
  }
  catch (err) {
    toast.add({ title: 'Could not load the history', description: apiErrorMessage(err), color: 'error' })
  }
  finally {
    loading.value = false
  }
})

const columns: TableColumn<CatalogChange>[] = [
  { accessorKey: 'revision', header: 'Revision' },
  { accessorKey: 'created_at', header: 'When', cell: ({ row }) => fmtTime(row.original.created_at) },
  { accessorKey: 'actor', header: 'By' },
  { accessorKey: 'summary', header: 'Change' },
]
</script>

<template>
  <UModal v-model:open="open" title="Catalog history" description="Newest first. By is an admin user ID, master_key, cli, import, file or seed." :ui="{ content: 'max-w-3xl' }">
    <template #body>
      <UTable :data="changes" :columns="columns" :loading="loading" :empty="'No changes yet'" />
    </template>
  </UModal>
</template>
