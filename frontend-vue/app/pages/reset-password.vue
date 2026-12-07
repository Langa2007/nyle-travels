<script setup>
const route = useRoute()
const api = useApi()
const form = reactive({ password: '', confirm_password: '' })
const message = ref('')
const error = ref(false)
const busy = ref(false)
async function submit() {
  if (form.password !== form.confirm_password) { error.value = true; message.value = 'Passwords do not match.'; return }
  const token = typeof route.query.token === 'string' ? route.query.token : ''
  if (!token) { error.value = true; message.value = 'A password reset token was not included in this link.'; return }
  busy.value = true; error.value = false; message.value = ''
  try {
    const result = await api(`/auth/reset-password/${encodeURIComponent(token)}`, { method: 'POST', body: { password: form.password } })
    message.value = result.message || 'Password reset. You can now sign in.'
  } catch (failure) { error.value = true; message.value = failure?.data?.message || 'This password reset link is invalid or expired.' }
  finally { busy.value = false }
}
</script>
<template><main class="auth-page"><section class="auth-card"><h1>Choose a new password</h1><form class="contact-form" @submit.prevent="submit"><label>New password<input v-model="form.password" type="password" minlength="8" required autocomplete="new-password"></label><label>Confirm password<input v-model="form.confirm_password" type="password" minlength="8" required autocomplete="new-password"></label><p v-if="message" :class="error ? 'error' : 'success'" role="status">{{ message }}</p><button class="button button-dark" :disabled="busy">{{ busy ? 'Saving…' : 'Reset password' }}</button></form><NuxtLink to="/login" class="under-link">Return to sign in</NuxtLink></section></main></template>
