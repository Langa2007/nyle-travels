<script setup>
definePageMeta({ layout: 'blank' })

const api = useAdminApi()
const route = useRoute()
const credentials = reactive({ email: '', password: '' })
const busy = ref(false)
const errorMessage = ref('')

async function submit() {
  busy.value = true
  errorMessage.value = ''
  try {
    const result = await api.post('/auth/login', credentials)
    const signedInUser = result?.data?.user
    if (!signedInUser || !['admin', 'super_admin'].includes(signedInUser.role)) {
      throw new Error('Access denied. Admin privileges required.')
    }
    useState('admin-user').value = signedInUser
    await navigateTo(typeof route.query.next === 'string' && route.query.next.startsWith('/admin') ? route.query.next : '/admin')
  } catch (error) {
    errorMessage.value = error?.data?.message || error?.message || 'Unable to sign in.'
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div class="flex min-h-screen items-center justify-center bg-gradient-to-br from-slate-950 via-slate-900 to-sky-950 px-4 py-12">
    <div class="w-full max-w-md">
      <div class="mb-7 text-center">
        <div class="mx-auto mb-4 grid h-14 w-14 place-items-center rounded-2xl bg-sky-500 text-xl font-bold text-white">N</div>
        <h1 class="text-3xl font-bold text-white">Nyle Admin</h1>
        <p class="mt-2 text-sm text-slate-300">Sign in with your administrator account</p>
      </div>
      <form class="space-y-5 rounded-2xl border border-white/10 bg-white p-7 shadow-2xl" @submit.prevent="submit">
        <label class="block text-sm font-medium text-slate-700">
          Email address
          <input v-model.trim="credentials.email" type="email" autocomplete="username" required class="mt-2 w-full rounded-xl border border-slate-300 px-4 py-3 outline-none focus:border-sky-500 focus:ring-4 focus:ring-sky-100">
        </label>
        <label class="block text-sm font-medium text-slate-700">
          Password
          <input v-model="credentials.password" type="password" autocomplete="current-password" required class="mt-2 w-full rounded-xl border border-slate-300 px-4 py-3 outline-none focus:border-sky-500 focus:ring-4 focus:ring-sky-100">
        </label>
        <p v-if="errorMessage" role="alert" class="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">{{ errorMessage }}</p>
        <button :disabled="busy" class="w-full rounded-xl bg-sky-600 px-4 py-3 font-semibold text-white transition hover:bg-sky-700 disabled:cursor-wait disabled:opacity-60">
          {{ busy ? 'Signing in…' : 'Sign in' }}
        </button>
      </form>
    </div>
  </div>
</template>
