<script setup lang="ts">
import type { KeyForm } from '~/types/admin'
import type { AccountForm } from '~/utils/catalogForm'

const props = defineProps<{
  /** editing an existing account: the name is fixed and the key can be kept */
  existing?: { keyForm: KeyForm, keyRef: string, keyHint?: string }
  encryptedKeys: boolean
  roundRobin: boolean
  anthropic: boolean
}>()
const form = defineModel<AccountForm>({ required: true })

const keyModes = computed(() => {
  const items: { label: string, value: AccountForm['keyMode'], disabled?: boolean }[] = []
  if (props.existing) items.push({ label: `Keep the current key (${keepText.value})`, value: 'keep' })
  items.push({ label: 'Reference: env:NAME or file:/path', value: 'reference' })
  items.push({ label: props.encryptedKeys ? 'Type the key (stored encrypted)' : 'Type the key (needs catalog.secret_keys)', value: 'typed', disabled: !props.encryptedKeys })
  items.push({ label: 'No key', value: 'none' })
  return items
})

const keepText = computed(() => {
  const e = props.existing
  if (!e) return ''
  if (e.keyForm === 'encrypted') return e.keyHint ? `encrypted, ends in ${e.keyHint}` : 'encrypted'
  if (e.keyForm === 'reference') return e.keyRef
  return 'none'
})

const creditTypes = [
  { label: 'Not tracked', value: 'none' },
  { label: 'Monthly plan credit', value: 'monthly' },
  { label: 'Prepaid balance', value: 'prepaid' },
  { label: 'Pay-as-you-go budget', value: 'payg' },
]
</script>

<template>
  <div class="space-y-4">
    <UFormField label="Account name" required :help="existing ? 'To rename, delete the account and add it again.' : 'a-z, 0-9 and -'">
      <UInput v-model="form.name" class="w-full" :disabled="!!existing" placeholder="default" />
    </UFormField>

    <UFormField label="Key">
      <USelect v-model="form.keyMode" :items="keyModes" class="w-full" />
    </UFormField>
    <UFormField v-if="form.keyMode === 'reference'" label="Key reference" help="The key stays outside the database. A file is read again on every reload.">
      <UInput v-model="form.keyRef" class="w-full" placeholder="env:OPENAI_API_KEY" />
    </UFormField>
    <UFormField v-if="form.keyMode === 'typed'" label="Key value" help="Stored encrypted. Nobody can read it back; only the last 4 characters are shown.">
      <UInput v-model="form.apiKey" type="password" autocomplete="off" class="w-full" />
    </UFormField>

    <div class="grid grid-cols-2 gap-3">
      <UFormField v-if="roundRobin" label="Weight" help="Share of round robin traffic. Empty = 1.">
        <UInput v-model="form.weight" type="number" min="1" class="w-full" />
      </UFormField>
      <UFormField v-if="anthropic" label="Workspace ID" help="Only for keys not scoped to one workspace.">
        <UInput v-model="form.workspaceId" class="w-full" />
      </UFormField>
    </div>
    <UFormField label="Base URL override" help="Empty = the provider's.">
      <UInput v-model="form.baseUrl" class="w-full" />
    </UFormField>
    <UFormField label="Extra headers" help="One name=value per line, merged over the provider's. Shown to every admin: do not put secrets here.">
      <UTextarea v-model="form.headers" :rows="2" class="w-full" />
    </UFormField>

    <UFormField label="Credit">
      <USelect v-model="form.creditType" :items="creditTypes" class="w-full" />
    </UFormField>
    <div v-if="form.creditType === 'monthly' || form.creditType === 'payg'" class="grid grid-cols-3 gap-3">
      <UFormField :label="form.creditType === 'monthly' ? 'Credit (USD)' : 'Budget (USD)'">
        <UInput v-model="form.creditUsd" type="number" step="0.01" class="w-full" />
      </UFormField>
      <UFormField label="Cycle day" help="1-31">
        <UInput v-model="form.creditCycleDay" type="number" min="1" max="31" class="w-full" placeholder="1" />
      </UFormField>
      <UFormField label="Time zone">
        <UInput v-model="form.creditTimezone" class="w-full" placeholder="UTC" />
      </UFormField>
    </div>
    <p v-if="form.creditType === 'prepaid'" class="text-sm text-muted">
      Record top-ups in the account's ledger on the Providers page.
    </p>
  </div>
</template>
