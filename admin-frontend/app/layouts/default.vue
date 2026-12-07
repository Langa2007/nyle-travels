<script setup>
const route = useRoute()
const api = useAdminApi()
const user = useState('admin-user', () => null)

const { data: session } = await useAsyncData('admin-session', async () => {
  try {
    return await api.get('/auth/me')
  } catch {
    return null
  }
})

user.value = session.value?.data?.user || null
if (!user.value || !['admin', 'super_admin'].includes(user.value.role)) {
  await navigateTo('/login')
}

const sidebarOpen = ref(true)
const navSections = [
  { title: 'Overview', links: [['/admin', 'Dashboard'], ['/admin/analytics', 'Analytics']] },
  { title: 'Management', links: [['/admin/users', 'Users'], ['/admin/bookings', 'Bookings'], ['/admin/subscribers', 'Subscribers'], ['/admin/custom-journeys', 'Custom journeys'], ['/admin/tours', 'Tours'], ['/admin/safaris', 'Safaris'], ['/admin/hotels', 'Hotels'], ['/admin/destinations', 'Destinations'], ['/admin/inquiries', 'Contact inquiries']] },
  { title: 'Financial', links: [['/admin/payments', 'Payments'], ['/admin/travel-funds', 'Travel funds'], ['/admin/reports', 'Reports']] },
  { title: 'System', links: [['/admin/media', 'Site content'], ['/admin/settings', 'Settings'], ['/admin/audit-logs', 'Audit logs']] },
]

const activeTitle = computed(() => {
  for (const section of navSections) {
    const link = section.links.find(([href]) => href === route.path || (href !== '/admin' && route.path.startsWith(`${href}/`)))
    if (link) return link[1]
  }
  return 'Dashboard'
})

async function logout() {
  try { await api.post('/auth/logout', {}) } catch {}
  user.value = null
  await navigateTo('/login')
}
</script>

<template>
  <div class="min-h-screen bg-slate-50 text-slate-900">
    <aside :class="['fixed inset-y-0 left-0 z-30 flex flex-col bg-slate-950 text-white transition-all', sidebarOpen ? 'w-64' : 'w-20']">
      <NuxtLink to="/admin" class="flex h-20 items-center gap-3 border-b border-white/10 px-5">
        <span class="grid h-10 w-10 shrink-0 place-items-center rounded-xl bg-sky-500 font-bold">N</span>
        <span v-if="sidebarOpen" class="text-lg font-bold">Nyle <span class="text-sky-400">Admin</span></span>
      </NuxtLink>
      <nav class="flex-1 space-y-7 overflow-y-auto p-4">
        <section v-for="section in navSections" :key="section.title">
          <h2 v-if="sidebarOpen" class="mb-2 px-3 text-xs font-semibold uppercase tracking-widest text-slate-400">{{ section.title }}</h2>
          <NuxtLink
            v-for="[href, label] in section.links"
            :key="href"
            :to="href"
            :title="sidebarOpen ? undefined : label"
            :class="['mb-1 flex items-center rounded-xl px-3 py-2.5 text-sm transition', route.path === href || (href !== '/admin' && route.path.startsWith(`${href}/`)) ? 'bg-sky-600 text-white' : 'text-slate-300 hover:bg-white/10 hover:text-white']"
          >
            <span class="w-7 text-center">{{ label.slice(0, 1) }}</span>
            <span v-if="sidebarOpen">{{ label }}</span>
          </NuxtLink>
        </section>
      </nav>
      <div class="border-t border-white/10 p-4">
        <div v-if="sidebarOpen" class="truncate px-3 pb-3 text-xs text-slate-400">{{ user?.email }} · {{ user?.role }}</div>
        <button class="w-full rounded-xl px-3 py-2 text-left text-sm text-slate-300 hover:bg-white/10" @click="logout">
          <span class="mr-3">↪</span><span v-if="sidebarOpen">Sign out</span>
        </button>
      </div>
    </aside>
    <div :class="['min-h-screen transition-[margin] duration-200', sidebarOpen ? 'ml-64' : 'ml-20']">
      <header class="sticky top-0 z-20 flex h-16 items-center justify-between border-b border-slate-200 bg-white/95 px-6 backdrop-blur">
        <div class="flex items-center gap-4">
          <button class="rounded-lg p-2 hover:bg-slate-100" aria-label="Toggle navigation" @click="sidebarOpen = !sidebarOpen">☰</button>
          <div>
            <div class="text-sm font-semibold">{{ activeTitle }}</div>
            <div class="text-xs text-slate-500">Nyle Travel administration</div>
          </div>
        </div>
        <div class="text-right">
          <div class="text-sm font-medium">{{ user?.first_name || user?.email }}</div>
          <div class="text-xs capitalize text-slate-500">{{ user?.role?.replace('_', ' ') }}</div>
        </div>
      </header>
      <main class="mx-auto max-w-[1600px] p-5 md:p-8">
        <slot />
      </main>
    </div>
  </div>
</template>
