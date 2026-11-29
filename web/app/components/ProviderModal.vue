<script setup lang="ts">
import type { CatalogProvider } from '~/types/admin'
import type { AccountForm, ProviderForm } from '~/utils/catalogForm'

/** Add a provider (with its first account) or change one's settings. Accounts change in AccountModal. */
const props = defineProps<{ provider: CatalogProvider | null }>()
const open = defineModel<boolean>('open', { required: true })
const { catalog, write } = useCatalog()

const form = ref<ProviderForm>(emptyProviderForm())
const account = ref<AccountForm>(emptyAccountForm('default'))
const saving = ref(false)

watch(open, (v) => {
  if (!v) return
  form.value = props.provider ? providerFormFrom(props.provider) : emptyProviderForm()
  account.value = emptyAccountForm('default')
})

const types = [
  { label: 'OpenAI-compatible (OpenAI, vLLM, Ollama, ...)', value: 'openai' },
  { label: 'OpenRouter', value: 'openrouter' },
  { label: 'Anthropic', value: 'anthropic' },
]
const formats = [
  { label: 'native: the gateway translates to the Messages API (prompt caching)', value: 'native' },
  { label: 'compat: Anthropic OpenAI compatibility layer', value: 'compat' },
]
const caches = [
  { label: 'auto: cache the prompt', value: 'auto' },
  { label: 'off', value: 'off' },
]
const policies = [
  { label: 'priority: first account first, the next on failure', value: 'priority' },
  { label: 'round robin: spread by weight', value: 'round_robin' },
]
const stickies = [
  { label: 'none', value: 'none' },
  { label: 'per API key', value: 'key' },
  { label: 'per end user', value: 'end_user' },
  { label: 'per session', value: 'session' },
]
const baseHint = computed(() => ({
  openai: 'Required, e.g. https://api.openai.com/v1',
  openrouter: 'Empty = https://openrouter.ai/api/v1',
  anthropic: 'Empty = https://api.anthropic.com/v1',
}[form.value.type]))

async function save() {
  saving.value = true
  const body = providerInput(form.value)
  const ok = props.provider
    ? await write('PUT', `/providers/${encodeURIComponent(props.provider.name)}`, body, `Saved provider ${body.name}`)
    : await write('POST', '/providers', { ...body, accounts: [accountInput(account.value)] }, `Added provider ${body.name}`)
  saving.value = false
  if (ok) open.value = false
}
</script>

<template>
  <UModal
    v-model:open="open"
    :title="provider ? `Edit provider ${provider.name}` : 'Add provider'"
    description="Saved to the catalog in the database. Every gateway node uses it within seconds, with no restart."
    :ui="{ content: 'max-w-2xl' }"
  >
    <template #body>
      <form id="provider-form" class="space-y-4" @submit.prevent="save">
        <div class="grid grid-cols-2 gap-3">
          <UFormField label="Name" required :help="provider ? 'To rename, delete and add again.' : 'Clients call <name>/<model> when passthrough is on.'">
            <UInput v-model="form.name" class="w-full" :disabled="!!provider" placeholder="openai" autofocus />
          </UFormField>
          <UFormField label="Type">
            <USelect v-model="form.type" :items="types" class="w-full" />
          </UFormField>
        </div>
        <UFormField label="Base URL" :help="baseHint">
          <UInput v-model="form.baseUrl" class="w-full" />
        </UFormField>
        <div v-if="form.type === 'anthropic'" class="grid grid-cols-2 gap-3">
          <UFormField label="OpenAI-format requests">
            <USelect v-model="form.openaiFormat" :items="formats" class="w-full" />
          </UFormField>
          <UFormField v-if="form.openaiFormat === 'native'" label="Prompt cache">
            <USelect v-model="form.promptCache" :items="caches" class="w-full" />
          </UFormField>
          <UFormField label="Workspace ID" help="Only for keys not scoped to one workspace.">
            <UInput v-model="form.workspaceId" class="w-full" />
          </UFormField>
        </div>
        <UFormField label="Extra headers" help="One name=value per line, sent with every request. Shown to every admin: do not put secrets here.">
          <UTextarea v-model="form.headers" :rows="2" class="w-full" />
        </UFormField>
        <div class="grid grid-cols-2 gap-3">
          <UFormField label="Account policy">
            <USelect v-model="form.policy" :items="policies" class="w-full" />
          </UFormField>
          <UFormField v-if="form.policy === 'round_robin'" label="Sticky">
            <USelect v-model="form.sticky" :items="stickies" class="w-full" />
          </UFormField>
          <UFormField label="Tries per request" help="Accounts tried. Empty = all.">
            <UInput v-model="form.maxAttempts" type="number" min="0" class="w-full" />
          </UFormField>
          <UFormField label="Rest after a failure" help="e.g. 30s, 5m">
            <UInput v-model="form.cooldown" class="w-full" />
          </UFormField>
        </div>

        <template v-if="!provider">
          <USeparator label="First account" />
          <AccountFields
            v-model="account"
            :encrypted-keys="!!catalog?.encrypted_keys"
            :round-robin="form.policy === 'round_robin'"
            :anthropic="form.type === 'anthropic'"
          />
        </template>
      </form>
    </template>
    <template #footer>
      <div class="flex w-full justify-end gap-2">
        <UButton label="Cancel" color="neutral" variant="outline" @click="open = false" />
        <UButton type="submit" form="provider-form" :label="provider ? 'Save' : 'Add provider'" :loading="saving" />
      </div>
    </template>
  </UModal>
</template>
