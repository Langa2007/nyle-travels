<script setup>
const route = useRoute()
const api = useApi()
const message = ref('Verifying your email address…')
const failed = ref(false)
onMounted(async () => {
  const token = typeof route.query.token === 'string' ? route.query.token : typeof route.query.code === 'string' ? route.query.code : ''
  if (!token) { failed.value = true; message.value = 'A verification token was not included in this link.'; return }
  try {
    const result = await api(`/auth/verify-email/${encodeURIComponent(token)}`)
    message.value = result.message || 'Your email address has been verified.'
  } catch (error) { failed.value = true; message.value = error?.data?.message || 'This verification link is invalid or expired.' }
})
</script>
<template><main class="auth-page"><section class="auth-card"><h1>Email verification</h1><p :class="failed ? 'error' : ''" role="status">{{ message }}</p><NuxtLink to="/login" class="button button-dark">Continue to sign in</NuxtLink></section></main></template>
