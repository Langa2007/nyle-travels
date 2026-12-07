<script setup>
const api = useApi()
const { user } = useAuth()
const config = useRuntimeConfig()
const { data: custody } = await useAsyncData('travel-fund-custody', () => api('/travel-funds/custody-config').then(payloadData).catch(() => null))
const { data: myFunds, refresh: refreshFunds } = await useAsyncData('my-travel-funds', async () => {
  if (!user.value) return null
  try { return payloadData(await api('/travel-funds')) } catch { return null }
})
const funds = computed(() => myFunds.value?.funds || [])
const shareUrl = computed(() => custody.value?.share_base_url || '')
const steps = [
  { title: 'Create the trip fund', text: 'Choose full payment, Lipa Pole Pole, or a group pool from the cart checkout.' },
  { title: 'Collect with M-Pesa', text: 'Guests pay through STK or shared payment links. Every contribution is tied to the fund ledger.' },
  { title: 'Hold as customer funds', text: 'Money is treated as a customer liability until the booking is confirmed with suppliers.' },
  { title: 'Release by milestone', text: 'Supplier payables and Nyle commission are released only after confirmation or fulfilment milestones.' },
]
watch(user, () => { if (user.value) void refreshFunds() })
</script>
<template>
  <main class="section-wrap"><div class="detail-content"><div><div class="eyebrow">CUSTOMER FUNDS CUSTODY</div><h1 class="page-title">Pay slowly, pay together, and keep every shilling traceable.</h1><p class="detail-description">Nyle Travel funds are designed for Kenyan trips where friends, families, and chamas contribute over time. Contributions are recorded against the traveller or group, held through a licensed provider or escrow partner, and kept separate from Nyle revenue until the trip is confirmed.</p><div class="hero-actions"><NuxtLink to="/cart" class="button button-dark">Start from cart</NuxtLink><NuxtLink to="/tours" class="button button-outline">Browse trips</NuxtLink></div></div>
    <aside class="detail-aside"><h2>Who holds the money?</h2><p>The intended holder is a licensed payment or escrow provider connected to M-Pesa. Nyle maintains the trip ledger and reconciliation trail.</p><p>Before confirmation, the balance is a customer liability. After confirmation, the ledger separates supplier payables, Nyle commission, taxes, and refundable balances.</p><div class="fund-callout">Provider: {{ custody?.provider?.custodyProvider || 'licensed payment or escrow provider' }}. Live collections require Daraja credentials, callback URLs, and escrow provider credentials in the backend environment.</div><NuxtLink v-if="!user" to="/login" class="button button-dark full-width">Sign in to view your funds</NuxtLink></aside>
  </div>
  <section class="section-wrap"><div class="section-heading"><div><div class="eyebrow">HOW IT WORKS</div><h2>Every contribution accounted for</h2></div></div><div class="editorial-grid"><article v-for="(step, index) in steps" :key="step.title" class="editorial-card"><span class="eyebrow">0{{ index + 1 }}</span><h2>{{ step.title }}</h2><p>{{ step.text }}</p></article></div></section>
  <section v-if="user" class="section-wrap"><div class="section-heading"><div><div class="eyebrow">YOUR TRAVEL FUNDS</div><h2>Created funds</h2></div></div><div v-if="funds.length" class="editorial-grid"><article v-for="fund in funds" :key="fund.id" class="editorial-card"><h2>{{ fund.title || fund.fund_number }}</h2><p>{{ fund.fund_number }} · {{ fund.status }}</p><p>{{ fund.currency || 'KES' }} {{ Number(fund.collected_amount || 0).toLocaleString() }} of {{ Number(fund.target_amount || 0).toLocaleString() }}</p><NuxtLink :to="`/travel-fund/${fund.fund_number}`" class="under-link">Open fund →</NuxtLink></article></div><p v-else class="empty-state">No travel funds yet. Add a trip to your cart to start one.</p></section>
  </main>
</template>
