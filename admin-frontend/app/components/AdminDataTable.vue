<script setup>
defineProps({
  columns: { type: Array, default: () => [] },
  rows: { type: Array, default: () => [] },
  section: { type: String, default: '' },
})
const emit = defineEmits(['edit', 'remove', 'status', 'role', 'refund', 'journey'])
const formatValue = (value) => {
  if (value === null || value === undefined || value === '') return '—'
  if (typeof value === 'object') return JSON.stringify(value)
  return String(value)
}
</script>

<template>
  <div class="overflow-x-auto">
    <table v-if="rows.length && columns.length" class="min-w-full text-left text-sm">
      <thead class="bg-slate-50 text-xs uppercase tracking-wide text-slate-500">
        <tr><th v-for="column in columns" :key="column" class="px-4 py-3 font-semibold">{{ column.replaceAll('_', ' ') }}</th><th class="px-4 py-3 text-right font-semibold">Actions</th></tr>
      </thead>
      <tbody class="divide-y divide-slate-100">
        <tr v-for="row in rows" :key="row.id || JSON.stringify(row)" class="hover:bg-slate-50/70">
          <td v-for="column in columns" :key="column" class="max-w-64 truncate px-4 py-3 text-slate-700" :title="formatValue(row[column])">
            <template v-if="column === 'role' && section === 'users'">
              <select :value="row.role" class="rounded-lg border border-slate-300 bg-white px-2 py-1 text-xs" @change="emit('role', row, $event)">
                <option value="user">User</option><option value="guide">Guide</option><option value="partner">Partner</option><option value="admin">Admin</option><option value="super_admin">Super admin</option>
              </select>
            </template>
            <template v-else>{{ formatValue(row[column]) }}</template>
          </td>
          <td class="whitespace-nowrap px-4 py-3 text-right">
            <div class="flex justify-end gap-2">
              <button v-if="['users', 'bookings', 'contacts', 'inquiries', 'custom-journeys', 'reports', 'travel-funds'].includes(section)" class="rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs font-medium hover:bg-white" @click="emit('status', row, row.booking_status === 'confirmed' ? 'completed' : 'confirmed')">
                {{ section === 'users' ? (row.is_active === false ? 'Activate' : 'Suspend') : section === 'travel-funds' ? 'Reconcile' : 'Update status' }}
              </button>
              <template v-if="section === 'custom-journeys'">
                <button class="rounded-lg border border-emerald-200 px-2 py-1.5 text-xs text-emerald-800 hover:bg-emerald-50" @click="emit('journey', row, true)">Approve</button>
                <button class="rounded-lg border border-rose-200 px-2 py-1.5 text-xs text-rose-700 hover:bg-rose-50" @click="emit('journey', row, false)">Reject</button>
              </template>
              <button v-if="section === 'payments' && !['refunded', 'failed'].includes(row.status)" class="rounded-lg border border-amber-300 px-2.5 py-1.5 text-xs font-medium text-amber-800 hover:bg-amber-50" @click="emit('refund', row)">Refund</button>
              <button v-if="['tours', 'safaris', 'hotels', 'destinations'].includes(section)" class="rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs font-medium hover:bg-white" @click="emit('edit', row)">Edit</button>
              <NuxtLink v-if="['tours', 'safaris'].includes(section)" :to="`/admin/${section}/${row.id}`" class="rounded-lg border border-sky-200 px-2.5 py-1.5 text-xs font-medium text-sky-700 hover:bg-sky-50">Details</NuxtLink>
              <button v-if="['tours', 'safaris', 'hotels', 'destinations', 'subscribers'].includes(section)" class="rounded-lg border border-rose-200 px-2.5 py-1.5 text-xs font-medium text-rose-700 hover:bg-rose-50" @click="emit('remove', row)">Remove</button>
            </div>
          </td>
        </tr>
      </tbody>
    </table>
    <div v-else class="p-8 text-center text-sm text-slate-500">The API returned no records or no displayable fields.</div>
  </div>
</template>
