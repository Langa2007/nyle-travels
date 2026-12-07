<script setup>
const api = useApi()
const form = reactive({ first_name: '', last_name: '', email: '', phone: '', password: '', confirmPassword: '' })
const message = ref('')
const failed = ref(false)
const busy = ref(false)
async function submit() {
  if (form.password !== form.confirmPassword) { failed.value = true; message.value = 'Passwords do not match.'; return }
  busy.value = true; failed.value = false
  try {
    const result = await api('/auth/register', { method: 'POST', body: form })
    message.value = result.message || 'Account created. Check your email to verify your address.'
  } catch (error) { failed.value = true; message.value = error?.data?.message || 'Registration failed.' }
  finally { busy.value = false }
}
</script>

<template><main class="auth-page"><section class="auth-card"><NuxtLink to="/" class="auth-brand">NYLE<span>TRAVEL</span></NuxtLink><h1>Create your account</h1><p>Save journeys and manage your bookings in one place.</p><form class="contact-form" @submit.prevent="submit"><div class="form-pair"><label>First name<input v-model.trim="form.first_name" required autocomplete="given-name"></label><label>Last name<input v-model.trim="form.last_name" required autocomplete="family-name"></label></div><label>Email address<input v-model.trim="form.email" type="email" required autocomplete="email"></label><label>Phone number<input v-model.trim="form.phone" autocomplete="tel"></label><label>Password<input v-model="form.password" type="password" minlength="8" required autocomplete="new-password"></label><label>Confirm password<input v-model="form.confirmPassword" type="password" minlength="8" required autocomplete="new-password"></label><p v-if="message" :class="failed ? 'error' : 'success'" role="status">{{ message }}</p><button class="button button-dark full-width" :disabled="busy">{{ busy ? 'Creating account…' : 'Create account' }}</button></form><p class="auth-help">Already a member? <NuxtLink to="/login">Sign in</NuxtLink></p></section></main></template>
