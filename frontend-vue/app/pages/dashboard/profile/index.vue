<script setup>
const api = useApi()
const { user, loading: authLoading, updateProfile } = useAuth()
const form = reactive({ first_name: '', last_name: '', email: '', phone: '' })
const password = reactive({ current_password: '', new_password: '', confirm_password: '' })
const message = ref('')
const error = ref(false)
const busy = ref(false)
watch(user, (value) => { if (value) Object.assign(form, { first_name: value.first_name || '', last_name: value.last_name || '', email: value.email || '', phone: value.phone || '' }) }, { immediate: true })
async function saveProfile() {
  busy.value = true; error.value = false; message.value = ''
  try { await updateProfile({ first_name: form.first_name, last_name: form.last_name, phone: form.phone }); message.value = 'Profile updated successfully.' }
  catch (failure) { error.value = true; message.value = failure?.data?.message || 'Unable to update your profile.' }
  finally { busy.value = false }
}
async function savePassword() {
  if (password.new_password !== password.confirm_password) { error.value = true; message.value = 'Passwords do not match.'; return }
  busy.value = true; error.value = false
  try { const result = await api('/auth/update-password', { method: 'PATCH', body: { currentPassword: password.current_password, newPassword: password.new_password, confirmPassword: password.confirm_password } }); message.value = result.message || 'Password updated.'; Object.assign(password, { current_password: '', new_password: '', confirm_password: '' }) }
  catch (failure) { error.value = true; message.value = failure?.data?.message || 'Unable to update password.' }
  finally { busy.value = false }
}
</script>
<template><main class="section-wrap"><div v-if="authLoading" class="loading">Loading profile…</div><section v-else-if="!user" class="empty-state"><h1>Sign in to view your profile</h1><NuxtLink to="/login?redirect=%2Fdashboard%2Fprofile" class="button button-dark">Sign in</NuxtLink></section><template v-else><div class="eyebrow">YOUR ACCOUNT</div><h1 class="page-title">Profile</h1><section class="contact-layout"><div><h2>{{ user.first_name || user.name || 'Nyle traveller' }}</h2><p>Manage your personal information and account security.</p><p v-if="message" :class="error ? 'error' : 'success'" role="status">{{ message }}</p></div><form class="contact-form profile-form" @submit.prevent="saveProfile"><label>First name<input v-model.trim="form.first_name" required autocomplete="given-name"></label><label>Last name<input v-model.trim="form.last_name" required autocomplete="family-name"></label><label>Email address<input v-model.trim="form.email" type="email" readonly autocomplete="email"></label><label>Phone<input v-model.trim="form.phone" autocomplete="tel"></label><button class="button button-dark" :disabled="busy">Save profile</button></form></section><section class="page-copy"><h2>Update password</h2><form class="contact-form profile-form" @submit.prevent="savePassword"><label>Current password<input v-model="password.current_password" type="password" required autocomplete="current-password"></label><label>New password<input v-model="password.new_password" type="password" minlength="8" required autocomplete="new-password"></label><label>Confirm new password<input v-model="password.confirm_password" type="password" minlength="8" required autocomplete="new-password"></label><button class="button button-outline" :disabled="busy">Update password</button></form></section></template></main></template>
