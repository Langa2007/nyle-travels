<script setup>
const config = useRuntimeConfig()
const { signInWithGoogle } = useAuth()
const initialized = ref(false)
const status = ref('')
const clientId = config.public.googleClientId

function handleCredential(event) {
  const credential = event?.credential || event?.detail?.credential
  if (!credential) return
  void signInWithGoogle(credential).then(() => navigateTo('/')).catch((error) => {
    status.value = error?.data?.message || error?.message || 'Google sign-in failed.'
  })
}

onMounted(() => {
  if (!clientId) {
    status.value = 'Google sign-in is unavailable until GOOGLE_CLIENT_ID is configured.'
    return
  }
  const install = () => {
    const identity = (window).google?.accounts?.id
    const button = document.getElementById('google-signin-button')
    if (!identity || !button || initialized.value) return
    identity.initialize({ client_id: clientId, callback: handleCredential })
    identity.renderButton(button, { theme: 'outline', size: 'large', shape: 'pill', width: 320, text: 'signin_with' })
    initialized.value = true
  }
  install()
  if (!(window).google?.accounts?.id) {
    const script = document.createElement('script')
    script.src = 'https://accounts.google.com/gsi/client'
    script.async = true
    script.onload = install
    document.head.appendChild(script)
  }
})
</script>

<template>
  <div class="google-signin"><div id="google-signin-button"></div><p v-if="status" class="notice" role="status">{{ status }}</p></div>
</template>
