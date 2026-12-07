<script setup>
import { getAdminEndpoint, unwrapAdminRows } from '~/utils/admin-page-data'

const route = useRoute()
const api = useAdminApi()
const config = useRuntimeConfig()
const segments = computed(() => {
  const value = route.params.segments
  return Array.isArray(value) ? value : value ? [value] : []
})
const section = computed(() => segments.value[0] || 'dashboard')
const detailId = computed(() => segments.value.length > 1 && segments.value.at(-1) !== 'new' ? segments.value.at(-1) : '')
const isNew = computed(() => segments.value.at(-1) === 'new')
const search = ref('')
const errorMessage = ref('')
const data = ref(null)
const busy = ref(false)
const editorOpen = ref(false)
const editorRow = ref(null)
const editorText = ref('{}')
const itineraryText = ref('[]')
const availabilityText = ref('[]')
const reportType = ref('revenue')
const reportFormat = ref('json')
const uploadFile = ref(null)
const uploadKind = ref('image')
const toastMessage = ref('')

const meta = computed(() => {
  const labels = {
    dashboard: ['Admin dashboard', 'A snapshot of activity across your travel business.'],
    analytics: ['Analytics', 'Review customer, booking and revenue trends.'],
    'audit-logs': ['Audit logs', 'Administrative audit history.'],
    users: ['Users', 'Manage accounts, roles and access status.'],
    bookings: ['Bookings', 'Review bookings and manage their status.'],
    subscribers: ['Newsletter subscribers', 'Manage newsletter subscriptions.'],
    'custom-journeys': ['Custom journeys', 'Review bespoke trip requests and respond to customers.'],
    tours: ['Tours', 'Create and manage tour packages.'],
    safaris: ['Safaris', 'Manage safari tour packages.'],
    hotels: ['Hotels', 'Manage hotels, room inventory and listing details.'],
    destinations: ['Destinations', 'Manage travel destinations.'],
    inquiries: ['Contact inquiries', 'Review customer inquiries and contact requests.'],
    contact: ['Contact inquiries', 'Review customer inquiries and contact requests.'],
    payments: ['Payments', 'Review payment activity and issue refunds.'],
    'travel-funds': ['Travel funds', 'Review customer travel funds and reconciliation status.'],
    reports: ['Reports', 'Generate operational exports and review submitted reports.'],
    media: ['Site content', 'Upload site images and videos and manage content settings.'],
    settings: ['Settings', 'Manage site configuration and restore defaults.'],
  }
  return labels[section.value] || ['Administration', 'Manage Nyle Travel.']
})

const isCollection = computed(() => Boolean(getAdminEndpoint(section.value)))
const rows = computed(() => unwrapAdminRows(section.value, data.value))
const filteredRows = computed(() => {
  if (!search.value) return rows.value
  const needle = search.value.toLowerCase()
  return rows.value.filter(row => JSON.stringify(row).toLowerCase().includes(needle))
})
const tableColumns = computed(() => {
  const row = rows.value[0]
  if (!row) return []
  return Object.keys(row).filter(key => !['password_hash', 'refresh_token', 'deleted_at', 'preferences', 'gallery_images', 'included_items', 'excluded_items'].includes(key) && (typeof row[key] !== 'object' || row[key] === null)).slice(0, 7)
})
const dashboard = computed(() => data.value?.data || {})

async function load() {
  errorMessage.value = ''
  if (section.value === 'audit-logs') {
    data.value = null
    return null
  }
  try {
    let result
    if (section.value === 'dashboard') result = await api.get('/admin/dashboard/stats')
    else if (['media', 'settings'].includes(section.value)) result = await api.get('/settings')
    else if (section.value === 'reports') result = await api.get('/admin/reports/user')
    else if (isCollection.value) {
      const query = { limit: 100 }
      if (section.value === 'safaris') query.type = 'safari'
      if (['users', 'bookings', 'contacts', 'inquiries', 'custom-journeys'].includes(section.value) && search.value) query.search = search.value
      result = await api.get(getAdminEndpoint(section.value), query)
    } else result = null
    if (detailId.value && ['tours', 'safaris'].includes(section.value)) {
      result = await api.get(`/tours/admin/${encodeURIComponent(detailId.value)}`)
      editorText.value = JSON.stringify(result?.data?.tour || result?.data || result, null, 2)
      itineraryText.value = JSON.stringify(result?.data?.itinerary || [], null, 2)
      availabilityText.value = JSON.stringify(result?.data?.availability || [], null, 2)
    }
    data.value = result
    return result
  } catch (error) {
    data.value = null
    errorMessage.value = error?.data?.message || error?.message || 'The Go API request failed.'
    return null
  }
}

watch(() => [route.fullPath, search.value], () => load())
await useAsyncData(`admin-page:${route.path}`, load)

function openEditor(row = null) {
  editorRow.value = row
  const value = row?.id && Object.hasOwn(row, 'value') ? row.value : row
  editorText.value = JSON.stringify(value || initialRecord(), null, 2)
  editorOpen.value = true
}

function initialRecord() {
  if (section.value === 'users') return { first_name: '', last_name: '', email: '', role: 'user' }
  if (section.value === 'destinations') return { name: '', slug: '', country: '', short_description: '', is_active: true }
  if (section.value === 'hotels') return { name: '', slug: '', hotel_type: 'hotel', star_rating: 3, is_active: true }
  if (['tours', 'safaris'].includes(section.value)) return { name: '', slug: '', type: section.value === 'safaris' ? 'safari' : 'tour', is_active: true }
  return {}
}

async function saveRecord() {
  let record
  try { record = JSON.parse(editorText.value) } catch {
    errorMessage.value = 'Enter a valid JSON object before saving.'
    return
  }
  if (!record || Array.isArray(record) || typeof record !== 'object') {
    errorMessage.value = 'The editor expects a JSON object.'
    return
  }
  const id = editorRow.value?.id || detailId.value
  let endpoint = ''
  let method = id ? 'patch' : 'post'
  if (['tours', 'safaris'].includes(section.value)) { endpoint = `/tours${id ? `/${encodeURIComponent(id)}` : ''}`; method = id ? 'put' : 'post' }
  else if (section.value === 'destinations') endpoint = `/destinations${id ? `/${encodeURIComponent(id)}` : ''}`
  else if (section.value === 'hotels') endpoint = `/hotels${id ? `/${encodeURIComponent(id)}` : ''}`
  else if (['settings', 'media'].includes(section.value)) {
    endpoint = '/admin/settings'
    if (!id) {
      errorMessage.value = 'To add a setting, include its key as a property in the JSON object.'
      return
    }
    record = { [id]: record }
  } else {
    errorMessage.value = `The Go API does not expose a create/update operation for ${section.value}.`
    return
  }
  busy.value = true
  try {
    await api[method](endpoint, record)
    editorOpen.value = false
    toastMessage.value = 'Changes saved.'
    await load()
  } catch (error) {
    errorMessage.value = error?.data?.message || error?.message || 'Could not save changes.'
  } finally { busy.value = false }
}

async function removeRecord(row) {
  if (!row?.id || !window.confirm(`Delete or deactivate ${row.name || row.email || 'this record'}?`)) return
  const endpoint = section.value === 'hotels' ? `/hotels/${row.id}` : section.value === 'destinations' ? `/destinations/${row.id}` : ['tours', 'safaris'].includes(section.value) ? `/tours/${row.id}` : section.value === 'subscribers' ? `/newsletter/admin/subscribers/${row.id}` : ''
  if (!endpoint) {
    errorMessage.value = `The Go API does not expose a delete operation for ${section.value}.`
    return
  }
  try { await api.delete(endpoint); toastMessage.value = 'Record removed.'; await load() }
  catch (error) { errorMessage.value = error?.data?.message || error?.message || 'Could not remove record.' }
}

async function updateStatus(row, desiredStatus) {
  try {
    if (section.value === 'users') await api.patch(`/admin/users/${row.id}/status`, { action: row.status === 'suspended' ? 'activate' : 'suspend' })
    else if (section.value === 'bookings') {
      const status = window.prompt('New status: pending, confirmed, in_progress, completed, cancelled, no_show', desiredStatus)
      if (!status) return
      await api.patch(`/admin/bookings/${row.id}/status`, { status, sendNotification: false })
    } else if (['contacts', 'inquiries', 'custom-journeys', 'contact'].includes(section.value)) {
      const status = window.prompt('New inquiry status (for example: new, reviewed, resolved)', row.status || 'reviewed')
      if (!status) return
      await api.patch(`/admin/contacts/${row.id}/status`, { status })
    } else if (section.value === 'reports') {
      const status = window.prompt('New report status', row.status || 'reviewed')
      if (!status) return
      await api.patch(`/admin/reports/user/${row.id}/status`, { status })
    }     else if (section.value === 'travel-funds') {
      const provider_reference = window.prompt('Provider reconciliation reference (optional):', '')
      if (provider_reference === null) return
      await api.patch(`/admin/travel-funds/${row.id}/reconcile`, { action: 'mark_reviewed', provider_reference })
    } else throw new Error(`The Go API does not expose status changes for ${section.value}.`)
    toastMessage.value = 'Status updated.'
    await load()
  } catch (error) { errorMessage.value = error?.data?.message || error?.message || 'Could not update status.' }
}

async function updateRole(row, event) {
  try {
    await api.patch(`/admin/users/${row.id}/role`, { role: event.target.value })
    toastMessage.value = 'Role updated.'
    await load()
  } catch (error) { errorMessage.value = error?.data?.message || error?.message || 'Could not update role.' }
}

async function journeyResponse(row, approved) {
  const message = window.prompt(approved ? 'Approval message to send:' : 'Rejection message to send:', '')
  if (message === null) return
  const action = approved ? 'journey-approval' : 'journey-rejection'
  try {
    await api.post(`/admin/contacts/${row.id}/${action}`, { adminNote: message, reason: message })
    toastMessage.value = `Journey ${approved ? 'approval' : 'rejection'} sent.`
    await load()
  } catch (error) { errorMessage.value = error?.data?.message || error?.message || 'Could not send journey response.' }
}

async function issueRefund(row) {
  const amount = window.prompt('Refund amount (leave blank for the full payment amount):')
  if (amount === null) return
  try {
    await api.post(`/admin/payments/${row.id}/refund`, amount ? { amount: Number(amount), reason: 'Admin dashboard refund' } : { reason: 'Admin dashboard refund' })
    toastMessage.value = 'Refund request submitted.'
    await load()
  } catch (error) { errorMessage.value = error?.data?.message || error?.message || 'Could not issue refund.' }
}

async function saveTourRelated() {
  let itineraries
  let availability
  try {
    itineraries = JSON.parse(itineraryText.value)
    availability = JSON.parse(availabilityText.value)
  } catch {
    errorMessage.value = 'Itinerary and availability must both be valid JSON.'
    return
  }
  if (!Array.isArray(itineraries) || !Array.isArray(availability)) {
    errorMessage.value = 'Itinerary and availability values must be JSON arrays.'
    return
  }
  busy.value = true
  try {
    await api.put(`/tours/${encodeURIComponent(detailId.value)}/itinerary/bulk`, { itineraries })
    await api.put(`/tours/${encodeURIComponent(detailId.value)}/availability`, { availability })
    toastMessage.value = 'Itinerary and availability saved.'
    await load()
  } catch (error) { errorMessage.value = error?.data?.message || error?.message || 'Could not save itinerary and availability.' }
  finally { busy.value = false }
}

async function generateReport() {
  busy.value = true
  errorMessage.value = ''
  try {
    const query = new URLSearchParams({ type: reportType.value, format: reportFormat.value })
    const response = await fetch(`${config.public.apiBase}/admin/reports/generate?${query}`, { credentials: 'same-origin' })
    if (!response.ok) {
      let message = `Report request failed (${response.status}).`
      try { message = (await response.json()).message || message } catch {}
      throw new Error(message)
    }
    if (reportFormat.value === 'json') data.value = await response.json()
    else {
      const blob = await response.blob()
      const url = URL.createObjectURL(blob)
      const anchor = document.createElement('a')
      anchor.href = url
      anchor.download = `${reportType.value}-report.${reportFormat.value === 'excel' ? 'xlsx' : 'pdf'}`
      anchor.click()
      URL.revokeObjectURL(url)
      toastMessage.value = 'Report downloaded.'
    }
  } catch (error) { errorMessage.value = error?.data?.message || error?.message || 'Could not generate report.' }
  finally { busy.value = false }
}

function setUpload(event) { uploadFile.value = event.target.files?.[0] || null }

async function uploadMedia() {
  if (!uploadFile.value) {
    errorMessage.value = 'Choose a file to upload.'
    return
  }
  const form = new FormData()
  form.append('media', uploadFile.value)
  busy.value = true
  try {
    const result = await api.post(`/admin/settings/${uploadKind.value === 'video' ? 'video' : 'media'}`, form)
    data.value = result
    toastMessage.value = 'Media uploaded.'
  } catch (error) { errorMessage.value = error?.data?.message || error?.message || 'Upload failed.' }
  finally { busy.value = false }
}

async function restoreDefaults() {
  if (!window.confirm('Restore all default site settings?')) return
  try { await api.post('/admin/settings/seed-defaults', {}); toastMessage.value = 'Default settings restored.'; await load() }
  catch (error) { errorMessage.value = error?.data?.message || error?.message || 'Could not restore settings.' }
}

const formatValue = (value) => {
  if (value === null || value === undefined || value === '') return '—'
  if (typeof value === 'object') return JSON.stringify(value)
  return String(value)
}
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
      <div>
        <p class="text-xs font-semibold uppercase tracking-[0.2em] text-sky-700">Nyle Travel · Administration</p>
        <h1 class="mt-2 text-3xl font-bold tracking-tight text-slate-950">{{ meta[0] }}</h1>
        <p class="mt-2 max-w-2xl text-sm text-slate-500">{{ meta[1] }}</p>
      </div>
      <div class="flex flex-wrap gap-2">
        <button v-if="['tours', 'safaris', 'hotels', 'destinations'].includes(section) && !detailId" class="rounded-xl bg-sky-600 px-4 py-2.5 text-sm font-semibold text-white hover:bg-sky-700" @click="openEditor()">+ Add {{ section === 'safaris' ? 'safari' : section.slice(0, -1) }}</button>
        <button v-if="section === 'settings'" class="rounded-xl border border-slate-300 px-4 py-2.5 text-sm font-semibold hover:bg-white" @click="restoreDefaults">Restore defaults</button>
      </div>
    </div>

    <div v-if="toastMessage" class="flex justify-between rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-800">
      {{ toastMessage }} <button aria-label="Dismiss" @click="toastMessage = ''">×</button>
    </div>
    <div v-if="errorMessage" role="alert" class="flex justify-between rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-800">
      <span>{{ errorMessage }}</span><button aria-label="Dismiss" @click="errorMessage = ''">×</button>
    </div>

    <template v-if="section === 'dashboard'">
      <div class="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <div v-for="card in [['Total users', dashboard.overview?.totalUsers], ['Total bookings', dashboard.overview?.totalBookings], ['Total revenue', dashboard.overview?.totalRevenue], ['Recent activity', dashboard.recentActivity?.length]]" :key="card[0]" class="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm">
          <p class="text-sm text-slate-500">{{ card[0] }}</p><p class="mt-3 text-3xl font-bold text-slate-950">{{ card[1] ?? '—' }}</p>
        </div>
      </div>
      <div class="grid gap-5 xl:grid-cols-2">
        <section class="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm">
          <h2 class="font-semibold">Recent activity</h2>
          <div v-if="dashboard.recentActivity?.length" class="mt-4 divide-y divide-slate-100">
            <div v-for="(item, index) in dashboard.recentActivity" :key="item.id || index" class="flex justify-between gap-3 py-3 text-sm">
              <span class="capitalize">{{ item.type }} · {{ item.reference }}</span><time class="text-slate-500">{{ formatValue(item.created_at) }}</time>
            </div>
          </div>
          <p v-else class="mt-4 text-sm text-slate-500">No recent activity to display.</p>
        </section>
        <section class="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm">
          <h2 class="font-semibold">Quick actions</h2>
          <div class="mt-4 grid grid-cols-2 gap-3">
            <NuxtLink v-for="[path, label] in [['/admin/bookings', 'Review bookings'], ['/admin/tours', 'Manage tours'], ['/admin/users', 'Manage users'], ['/admin/reports', 'Generate reports']]" :key="path" :to="path" class="rounded-xl border border-slate-200 p-4 text-sm font-medium hover:border-sky-300 hover:bg-sky-50">{{ label }} <span class="float-right text-sky-700">→</span></NuxtLink>
          </div>
        </section>
      </div>
    </template>

    <section v-else-if="section === 'audit-logs'" class="rounded-2xl border border-amber-200 bg-amber-50 p-5 text-sm text-amber-900">
      The Go API currently has no audit-log endpoint. This page remains available, but its previous audit history workflow cannot be connected until the backend exposes it.
    </section>

    <section v-else-if="['settings', 'media'].includes(section)" class="grid gap-5 xl:grid-cols-2">
      <div class="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm">
        <h2 class="font-semibold">Site settings</h2>
        <p class="mt-1 text-sm text-slate-500">Edit a setting as JSON. Updates are saved through the Go admin settings API.</p>
        <div v-if="data?.data && Object.keys(data.data).length" class="mt-4 divide-y divide-slate-100">
          <div v-for="(value, key) in data.data" :key="key" class="flex items-center justify-between gap-3 py-3">
            <span class="min-w-0 truncate text-sm font-medium">{{ key }}</span>
            <button class="shrink-0 rounded-lg border border-slate-300 px-3 py-1.5 text-xs font-medium hover:bg-slate-50" @click="openEditor({ id: key, value })">Edit JSON</button>
          </div>
        </div>
        <p v-else class="mt-4 text-sm text-slate-500">No settings were returned by the Go API.</p>
      </div>
      <div class="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm">
        <h2 class="font-semibold">Media library upload</h2>
        <p class="mt-1 text-sm text-slate-500">Uploads use the Go API, Cloudinary configuration and a same-origin streaming proxy.</p>
        <div class="mt-4 flex flex-wrap gap-3">
          <select v-model="uploadKind" class="rounded-xl border border-slate-300 bg-white px-3 py-2 text-sm"><option value="image">Image</option><option value="video">Showcase video</option></select>
          <input type="file" :accept="uploadKind === 'video' ? 'video/mp4,video/webm,video/quicktime' : 'image/*'" class="min-w-0 flex-1 text-sm" @change="setUpload">
          <button :disabled="busy" class="rounded-xl bg-slate-900 px-4 py-2 text-sm font-semibold text-white disabled:opacity-50" @click="uploadMedia">{{ busy ? 'Uploading…' : 'Upload file' }}</button>
        </div>
        <pre v-if="data?.data?.url" class="mt-4 overflow-auto rounded-xl bg-slate-50 p-3 text-xs">{{ JSON.stringify(data.data, null, 2) }}</pre>
      </div>
    </section>

    <section v-else-if="section === 'reports'" class="space-y-5">
      <div class="flex flex-wrap items-end gap-3 rounded-2xl border border-slate-200 bg-white p-5 shadow-sm">
        <label class="text-sm font-medium">Report type
          <select v-model="reportType" class="mt-1 block rounded-xl border border-slate-300 px-3 py-2"><option value="revenue">Revenue</option><option value="bookings">Bookings</option><option value="users">Users</option></select>
        </label>
        <label class="text-sm font-medium">Format
          <select v-model="reportFormat" class="mt-1 block rounded-xl border border-slate-300 px-3 py-2"><option value="json">JSON</option><option value="excel">Excel</option><option value="pdf">PDF</option></select>
        </label>
        <button :disabled="busy" class="rounded-xl bg-sky-600 px-4 py-2.5 text-sm font-semibold text-white disabled:opacity-50" @click="generateReport">{{ busy ? 'Generating…' : 'Generate report' }}</button>
      </div>
      <pre v-if="data" class="max-h-[36rem] overflow-auto rounded-2xl border border-slate-200 bg-white p-5 text-xs shadow-sm">{{ JSON.stringify(data.data || data, null, 2) }}</pre>
      <AdminDataTable v-if="rows.length" :columns="tableColumns" :rows="filteredRows" :section="section" @status="updateStatus" />
    </section>

    <section v-else-if="section === 'analytics'" class="grid gap-5 xl:grid-cols-2">
      <div v-for="(items, key) in (data?.data || {})" :key="key" class="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm">
        <h2 class="mb-3 font-semibold capitalize">{{ key.replace(/([A-Z])/g, ' $1') }}</h2>
        <div v-if="Array.isArray(items)" class="max-h-96 overflow-auto">
          <table class="w-full text-left text-xs"><tbody><tr v-for="(item, index) in items" :key="index" class="border-t border-slate-100"><td v-for="(value, column) in item" :key="column" class="px-2 py-2"><span class="font-semibold">{{ column }}:</span> {{ formatValue(value) }}</td></tr></tbody></table>
          <p v-if="items.length === 0" class="text-sm text-slate-500">No data for this period.</p>
        </div>
      </div>
    </section>

    <section v-else-if="isCollection && !detailId" class="rounded-2xl border border-slate-200 bg-white shadow-sm">
      <div class="flex flex-col justify-between gap-3 border-b border-slate-100 p-4 sm:flex-row sm:items-center">
        <div><h2 class="font-semibold">{{ meta[0] }}</h2><p class="mt-1 text-xs text-slate-500">{{ rows.length }} records returned</p></div>
        <input v-model="search" type="search" placeholder="Search records…" class="w-full rounded-xl border border-slate-300 px-3 py-2 text-sm sm:max-w-xs">
      </div>
      <AdminDataTable :columns="tableColumns" :rows="filteredRows" :section="section" @edit="openEditor" @remove="removeRecord" @status="updateStatus" @role="updateRole" @refund="issueRefund" @journey="journeyResponse" />
      <p v-if="!rows.length" class="p-8 text-center text-sm text-slate-500">No records were returned.</p>
    </section>

    <section v-else-if="detailId || isNew" class="space-y-5">
      <div class="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm">
      <div class="mb-4 flex items-center justify-between">
        <div><h2 class="font-semibold">{{ isNew ? 'Create record' : 'Record details' }}</h2><p class="mt-1 text-sm text-slate-500">Edit the record fields as JSON, including nested itinerary and availability data.</p></div>
        <NuxtLink :to="`/admin/${section}`" class="text-sm font-medium text-sky-700 hover:underline">← Back to list</NuxtLink>
      </div>
      <textarea v-model="editorText" rows="20" class="w-full rounded-xl border border-slate-300 p-4 font-mono text-xs focus:border-sky-500 focus:outline-none"></textarea>
      <div class="mt-4 flex justify-end"><button :disabled="busy" class="rounded-xl bg-sky-600 px-4 py-2.5 text-sm font-semibold text-white disabled:opacity-50" @click="saveRecord">{{ busy ? 'Saving…' : 'Save changes' }}</button></div>
      </div>
      <div v-if="detailId && ['tours', 'safaris'].includes(section)" class="grid gap-5 xl:grid-cols-2">
        <div class="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm">
          <h2 class="font-semibold">Tour itinerary</h2>
          <p class="mt-1 text-sm text-slate-500">Bulk-edit daily itinerary entries using the Go API field names.</p>
          <textarea v-model="itineraryText" rows="14" class="mt-4 w-full rounded-xl border border-slate-300 p-4 font-mono text-xs focus:border-sky-500 focus:outline-none"></textarea>
        </div>
        <div class="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm">
          <h2 class="font-semibold">Availability calendar</h2>
          <p class="mt-1 text-sm text-slate-500">Bulk-edit upcoming availability dates and slot counts.</p>
          <textarea v-model="availabilityText" rows="14" class="mt-4 w-full rounded-xl border border-slate-300 p-4 font-mono text-xs focus:border-sky-500 focus:outline-none"></textarea>
        </div>
        <div class="flex justify-end xl:col-span-2"><button :disabled="busy" class="rounded-xl bg-sky-600 px-4 py-2.5 text-sm font-semibold text-white disabled:opacity-50" @click="saveTourRelated">{{ busy ? 'Saving…' : 'Save itinerary and availability' }}</button></div>
      </div>
    </section>

    <section v-else-if="data" class="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm">
      <h2 class="font-semibold">API response</h2><pre class="mt-3 overflow-auto text-xs">{{ JSON.stringify(data, null, 2) }}</pre>
    </section>

    <div v-if="editorOpen" class="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/60 p-4" @click.self="editorOpen = false">
      <div class="max-h-[90vh] w-full max-w-3xl overflow-auto rounded-2xl bg-white p-5 shadow-2xl">
        <div class="mb-4 flex items-center justify-between"><h2 class="font-semibold">{{ editorRow?.id ? 'Edit record' : 'Create record' }}</h2><button class="rounded-lg p-2 hover:bg-slate-100" aria-label="Close editor" @click="editorOpen = false">×</button></div>
        <textarea v-model="editorText" rows="18" class="w-full rounded-xl border border-slate-300 p-4 font-mono text-xs focus:border-sky-500 focus:outline-none"></textarea>
        <div class="mt-4 flex justify-end gap-2"><button class="rounded-xl border border-slate-300 px-4 py-2 text-sm" @click="editorOpen = false">Cancel</button><button :disabled="busy" class="rounded-xl bg-sky-600 px-4 py-2 text-sm font-semibold text-white disabled:opacity-50" @click="saveRecord">{{ busy ? 'Saving…' : 'Save' }}</button></div>
      </div>
    </div>
  </div>
</template>
