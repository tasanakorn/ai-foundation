<script setup lang="ts">
import type { CatalogAccount, CatalogProvider } from '~/types/admin'
import type { AccountForm } from '~/utils/catalogForm'

/** Add an account to a provider, or change one. */
const props = defineProps<{ provider: CatalogProvider | null, account: CatalogAccount | null }>()
const open = defineModel<boolean>('open', { required: true })
const { catalog, write } = useCatalog()

const form = ref<AccountForm>(emptyAccountForm())
const saving = ref(false)

watch(open, (v) => {
  if (v) form.value = props.account ? accountFormFrom(props.account) : emptyAccountForm()
})

async function save() {
  if (!props.provider) return
  saving.value = true
  const p = encodeURIComponent(props.provider.name)
  const body = accountInput(form.value)
  const ok = props.account
    ? await write('PUT', `/providers/${p}/accounts/${encodeURIComponent(props.account.name)}`, body, `Saved account ${props.provider.name}/${body.name}`)
    : await write('POST', `/providers/${p}/accounts`, body, `Added account ${props.provider.name}/${body.name}`)
  saving.value = false
  if (ok) open.value = false
}
</script>

<template>
  <UModal
    v-model:open="open"
    :title="account ? `Edit account ${provider?.name}/${account.name}` : `Add an account to ${provider?.name}`"
    :description="account ? undefined : 'New accounts go last. Change the order from the account menu.'"
    :ui="{ content: 'max-w-xl' }"
  >
    <template #body>
      <form id="account-form" @submit.prevent="save">
        <AccountFields
          v-model="form"
          :existing="account ? { keyForm: account.key_form, keyRef: account.key_ref, keyHint: account.key_hint } : undefined"
          :encrypted-keys="!!catalog?.encrypted_keys"
          :round-robin="provider?.policy === 'round_robin'"
          :anthropic="provider?.type === 'anthropic'"
        />
      </form>
    </template>
    <template #footer>
      <div class="flex w-full justify-end gap-2">
        <UButton label="Cancel" color="neutral" variant="outline" @click="open = false" />
        <UButton type="submit" form="account-form" :label="account ? 'Save' : 'Add account'" :loading="saving" />
      </div>
    </template>
  </UModal>
</template>
