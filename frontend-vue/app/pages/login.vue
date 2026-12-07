<script setup>
const api = useApi()
const auth = useAuth()
const route = useRoute()
const form = reactive({ email: '', password: '' })
const error = ref('')
const busy = ref(false)
async function submit() {
  busy.value = true; error.value = ''
  try {
    await auth.signIn(form.email, form.password)
    await navigateTo(typeof route.query.redirect === 'string' ? route.query.redirect : '/')
  } catch (failure) { error.value = failure?.data?.message || 'Login failed. Check your email and password.' }
  finally { busy.value = false }
}
const forgot = reactive({ email: '' })
const forgotMessage = ref('')
async function sendReset() {
  try { const result = await api('/auth/forgot-password', { method: 'POST', body: forgot }); forgotMessage.value = result.message || 'If an account exists, password reset instructions have been sent.' }
  catch (failure) { forgotMessage.value = failure?.data?.message || 'Unable to request a password reset.' }
}
</script>

<template>
  <main class="auth-page"><section class="auth-card"><NuxtLink to="/" class="auth-brand">NYLE<span>TRAVEL</span></NuxtLink><h1>Welcome back</h1><p>Enter your credentials to access your account.</p>
    <form class="contact-form" @submit.prevent="submit"><label>Email address<input v-model.trim="form.email" type="email" autocomplete="email" required></label><label>Password<input v-model="form.password" type="password" autocomplete="current-password" required></label><p v-if="error" class="error" role="alert">{{ error }}</p><button class="button button-dark full-width" :disabled="busy">{{ busy ? 'Signing in…' : 'Sign in' }}</button></form>
    <div class="auth-divider">Or continue with</div><GoogleSignIn /><p class="auth-help">New to Nyle? <NuxtLink to="/register">Create an account</NuxtLink></p>
    <details class="forgot-password"><summary>Forgot your password?</summary><form class="contact-form" @submit.prevent="sendReset"><label>Email address<input v-model.trim="forgot.email" type="email" required></label><button class="button button-outline" type="submit">Send reset link</button><p v-if="forgotMessage" role="status">{{ forgotMessage }}</p></form></details>
  </section></main>
</template>
