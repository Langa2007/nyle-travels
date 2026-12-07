<script setup>
const api = useApi()
const form = reactive({ name: '', email: '', type: 'website', subject: '', description: '', page_url: '' })
const busy = ref(false)
const message = ref('')
const failed = ref(false)
async function submit() {
  busy.value = true; failed.value = false; message.value = ''
  try {
    const result = await api('/reports', { method: 'POST', body: { ...form, description: `${form.subject}${form.page_url ? `\nPage: ${form.page_url}` : ''}\n\n${form.description}` } })
    message.value = result.message || 'Thank you. Your report has been received.'
    Object.assign(form, { name: '', email: '', subject: '', description: '', page_url: '' })
  } catch (error) { failed.value = true; message.value = error?.data?.message || 'We could not submit your report.' }
  finally { busy.value = false }
}
</script>
<template><main><section class="page-hero"><div class="eyebrow light">HELP US IMPROVE</div><h1>Report an Issue</h1><p>Tell us what happened and our team will investigate.</p></section><section class="section-wrap contact-layout"><div><h2>We appreciate<br><em>your feedback.</em></h2><p>Include the page and a brief description so our team can follow up.</p></div><form class="contact-form" @submit.prevent="submit"><label>Your name<input v-model.trim="form.name" required></label><label>Email address<input v-model.trim="form.email" type="email" required></label><label>Issue type<select v-model="form.type"><option value="website">Website issue</option><option value="booking">Booking issue</option><option value="payment">Payment issue</option><option value="other">Other</option></select></label><label>Subject<input v-model.trim="form.subject" required></label><label>Page URL<input v-model.trim="form.page_url" type="url" :placeholder="useRequestURL().origin"></label><label>Description<textarea v-model.trim="form.description" required minlength="10" rows="5"></textarea></label><p v-if="message" :class="failed ? 'error' : 'success'" role="status">{{ message }}</p><button class="button button-dark" :disabled="busy">{{ busy ? 'Submitting…' : 'Submit report' }}</button></form></section></main></template>
