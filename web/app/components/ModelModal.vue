<script setup lang="ts">
import type { CatalogModel } from '~/types/admin'
import type { ModelForm } from '~/utils/catalogForm'

/** Add a model or change one, with its targets in order (spec-0005). */
const props = defineProps<{ model: CatalogModel | null }>()
const open = defineModel<boolean>('open', { required: true })
const { catalog, write } = useCatalog()

const providers = computed(() => (catalog.value?.providers ?? []).map(p => ({ label: `${p.name} (${p.type})`, value: p.name })))
const form = ref<ModelForm>({ name: '', policy: 'priority', sticky: 'none', maxAttempts: '', targets: [] })
const saving = ref(false)

watch(open, (v) => {
  if (!v) return
  form.value = props.model
    ? modelFormFrom(props.model)
    : { name: '', policy: 'priority', sticky: 'none', maxAttempts: '', targets: [emptyTargetForm(providers.value[0]?.value)] }
})

const policies = [
  { label: 'priority: first target first, the next on failure', value: 'priority' },
  { label: 'round robin: spread by weight', value: 'round_robin' },
]
const stickies = [
  { label: 'none', value: 'none' },
  { label: 'per API key', value: 'key' },
  { label: 'per end user', value: 'end_user' },
  { label: 'per session', value: 'session' },
]

function move(i: number, by: number) {
  const t = form.value.targets
  const j = i + by
  if (j < 0 || j >= t.length) return
  ;[t[i], t[j]] = [t[j]!, t[i]!]
}

async function save() {
  saving.value = true
  const body = modelInput(form.value)
  const ok = props.model
    ? await write('PUT', `/models/${encodeURIComponent(props.model.name)}`, body, `Saved model ${body.name}`)
    : await write('POST', '/models', body, `Added model ${body.name}`)
  saving.value = false
  if (ok) open.value = false
}
</script>

<template>
  <UModal
    v-model:open="open"
    :title="model ? `Edit model ${model.name}` : 'Add model'"
    description="The name is what clients send. Each target is a provider and the model name it uses."
    :ui="{ content: 'max-w-3xl' }"
  >
    <template #body>
      <form id="model-form" class="space-y-4" @submit.prevent="save">
        <div class="grid grid-cols-3 gap-3">
          <UFormField label="Name (client name)" required :help="model ? 'To rename, delete and add again.' : undefined">
            <UInput v-model="form.name" class="w-full" :disabled="!!model" placeholder="gpt-4o" autofocus />
          </UFormField>
          <UFormField label="Target policy">
            <USelect v-model="form.policy" :items="policies" class="w-full" />
          </UFormField>
          <UFormField v-if="form.policy === 'round_robin'" label="Sticky">
            <USelect v-model="form.sticky" :items="stickies" class="w-full" />
          </UFormField>
          <UFormField label="Tries per request" help="Targets tried. Empty = all.">
            <UInput v-model="form.maxAttempts" type="number" min="0" class="w-full" />
          </UFormField>
        </div>

        <USeparator label="Targets, in order" />
        <UCard v-for="(t, i) in form.targets" :key="i" :ui="{ body: 'space-y-3 sm:p-4' }">
          <div class="flex items-end gap-2">
            <UFormField label="Provider" class="flex-1">
              <USelect v-model="t.provider" :items="providers" class="w-full" />
            </UFormField>
            <UFormField label="Upstream model" help="Empty = the client name." class="flex-1">
              <UInput v-model="t.upstream" class="w-full" placeholder="openai/gpt-4o" />
            </UFormField>
            <UFormField v-if="form.policy === 'round_robin'" label="Weight" class="w-20">
              <UInput v-model="t.weight" type="number" min="1" class="w-full" placeholder="1" />
            </UFormField>
            <div class="flex gap-1 pb-6">
              <UButton icon="i-lucide-arrow-up" color="neutral" variant="ghost" size="sm" :disabled="i === 0" aria-label="Move up" @click="move(i, -1)" />
              <UButton icon="i-lucide-arrow-down" color="neutral" variant="ghost" size="sm" :disabled="i === form.targets.length - 1" aria-label="Move down" @click="move(i, 1)" />
              <UButton icon="i-lucide-trash-2" color="error" variant="ghost" size="sm" :disabled="form.targets.length === 1" aria-label="Remove target" @click="form.targets.splice(i, 1)" />
            </div>
          </div>
          <div class="grid grid-cols-4 gap-3">
            <UFormField label="Input $ / 1M">
              <UInput v-model="t.priceIn" type="number" step="any" min="0" class="w-full" />
            </UFormField>
            <UFormField label="Output $ / 1M">
              <UInput v-model="t.priceOut" type="number" step="any" min="0" class="w-full" />
            </UFormField>
            <UFormField label="Cached input $ / 1M" help="Empty = input price">
              <UInput v-model="t.priceCached" type="number" step="any" min="0" class="w-full" />
            </UFormField>
            <UFormField label="Cache write $ / 1M" help="Empty = 1.25 x input">
              <UInput v-model="t.priceWrite" type="number" step="any" min="0" class="w-full" />
            </UFormField>
          </div>
          <div class="flex flex-wrap items-center gap-4 text-sm">
            <span class="text-muted">API formats (none ticked = what the provider type serves):</span>
            <UCheckbox v-model="t.openai" label="OpenAI" />
            <UCheckbox v-model="t.anthropic" label="Anthropic" />
          </div>
        </UCard>
        <UButton icon="i-lucide-plus" label="Add a target" color="neutral" variant="outline" @click="form.targets.push(emptyTargetForm(providers[0]?.value))" />
        <p class="text-sm text-muted">
          No price means the provider's reported cost is used, or the model is free.
        </p>
      </form>
    </template>
    <template #footer>
      <div class="flex w-full justify-end gap-2">
        <UButton label="Cancel" color="neutral" variant="outline" @click="open = false" />
        <UButton type="submit" form="model-form" :label="model ? 'Save' : 'Add model'" :loading="saving" />
      </div>
    </template>
  </UModal>
</template>
