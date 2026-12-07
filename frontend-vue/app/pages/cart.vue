<script setup>
const { cart, initialize, removeFromCart, updateQuantity } = useTravelState()
const { user } = useAuth()
const api = useApi()
const form = reactive({ mode: 'full_payment', phone: '', participants: 2, deposit: 30, months: 4, due_date: '' })
const busy = ref(false)
const message = ref('')
const createdFund = ref(null)
const total = computed(() => cart.value.reduce((sum, item) => sum + Number(item.price || item.base_price || item.price_per_night || 0) * Number(item.quantity || 1), 0))
const deposit = computed(() => Math.round(total.value * form.deposit / 100))
const monthly = computed(() => Math.ceil(Math.max(total.value - deposit.value, 0) / Math.max(form.months, 1)))
function title(item) { return item.title || item.name || item.tour_name || item.hotel_name || 'Travel item' }
function image(item) { return item.image || item.featured_image || item.tour_image || item.hotel_image || '/images/hotel-placeholder.svg' }
onMounted(initialize)
function changeQuantity(item, event) { updateQuantity(item.id, item.type, Number((event.target).value)) }
function clearCart() { cart.value = []; if (import.meta.client) localStorage.setItem('cart', '[]') }
async function createFund() {
  if (!cart.value.length) return
  if (!user.value) { await navigateTo('/login?redirect=%2Fcart'); return }
  if (total.value < 100) { message.value = 'Add items worth at least KES 100 to create a travel fund.'; return }
  busy.value = true; message.value = ''; createdFund.value = null
  try {
    const response = await api('/travel-funds', {
      method: 'POST',
      body: {
        title: cart.value.length === 1 ? title(cart.value[0]) : `${cart.value.length} item Nyle trip`,
        mode: form.mode,
        total_amount: total.value,
        initial_amount: form.mode === 'full_payment' ? total.value : deposit.value,
        participants: Math.max(1, Number(form.participants) || 1),
        due_date: form.due_date || undefined,
        share_policy: form.mode === 'group_pool' ? 'equal_split_locked' : 'solo_or_installment',
        cart_items: cart.value.map(item => ({ id: item.id, type: item.type, title: title(item), quantity: item.quantity, amount: item.price || item.base_price || item.price_per_night })),
      },
    })
    createdFund.value = response.data?.fund || response.fund || response.data
    message.value = 'Travel fund created.'
  } catch (error) { message.value = error?.data?.message || 'Unable to create a travel fund. Please sign in or try again.' }
  finally { busy.value = false }
}
</script>

<template>
  <main class="section-wrap">
    <div class="section-heading"><div><h1>Cart</h1><p>Review your trip and choose how the money will be collected.</p></div><button v-if="cart.length" class="inline-button" @click="clearCart">Clear cart</button></div>
    <section v-if="!cart.length" class="empty-state"><h2>Your cart is empty</h2><p>Add tours or hotels, then come back here to continue planning.</p><NuxtLink to="/tours" class="button button-dark">Browse tours</NuxtLink></section>
    <div v-else class="cart-layout"><div><article v-for="item in cart" :key="`${item.type}-${item.id}`" class="cart-item"><img :src="image(item)" :alt="title(item)"><div><div class="eyebrow">{{ item.type || 'tour' }}</div><h2>{{ title(item) }}</h2><p>{{ item.price_currency || 'KES' }} {{ Number(item.price || item.base_price || item.price_per_night || 0).toLocaleString() }} each</p><label>Quantity <input type="number" min="1" :value="item.quantity || 1" @change="changeQuantity(item, $event)"></label><button class="inline-button" @click="removeFromCart(item.id, item.type)">Remove</button></div></article>
      <section class="fund-panel"><div class="eyebrow">CUSTOMER FUNDS CUSTODY</div><h2>Pay with M-Pesa, installments, or a group pool</h2><p class="detail-description">Contributions are tracked as customer funds held through a licensed payment or escrow provider. Nyle only recognizes commission after the trip is confirmed and supplier obligations are accepted.</p>
        <div class="fund-actions"><label class="form-field">Payment plan<select v-model="form.mode"><option value="full_payment">Pay now</option><option value="installment_plan">Lipa Pole Pole (installments)</option><option value="group_pool">Group pool</option></select></label>
          <label v-if="form.mode !== 'full_payment'" class="form-field">Opening deposit<select v-model.number="form.deposit"><option :value="20">20%</option><option :value="30">30%</option><option :value="50">50%</option></select></label>
          <label v-if="form.mode === 'group_pool'" class="form-field">People contributing<input v-model.number="form.participants" type="number" min="2" max="10000"></label>
          <label v-if="form.mode === 'installment_plan'" class="form-field">Number of months<input v-model.number="form.months" type="number" min="1" max="24"></label>
          <label class="form-field">Payment deadline<input v-model="form.due_date" type="date"></label>
        </div>
        <div class="fund-summary"><span>Estimated trip total</span><strong>KES {{ total.toLocaleString() }}</strong></div><div class="fund-summary"><span>{{ form.mode === 'full_payment' ? 'First payment' : 'Opening deposit' }}</span><strong>KES {{ (form.mode === 'full_payment' ? total : deposit).toLocaleString() }}</strong></div><div v-if="form.mode === 'installment_plan'" class="fund-summary"><span>Estimated monthly balance</span><strong>KES {{ monthly.toLocaleString() }}</strong></div>
        <p v-if="message" class="notice" role="status">{{ message }}</p>
        <section v-if="createdFund" class="success fund-callout"><strong>Travel fund created: {{ createdFund.fund_number }}</strong><p>{{ createdFund.share_url || '' }}</p><NuxtLink :to="`/travel-fund/${createdFund.fund_number}`">View contribution page</NuxtLink></section>
        <button class="button button-dark" :disabled="busy" @click="createFund">{{ busy ? 'Creating…' : form.mode === 'group_pool' ? 'Create group payment link' : 'Create travel fund' }}</button>
        <NuxtLink to="/travel-fund" class="button button-outline">Learn how funds are held</NuxtLink>
      </section>
    </div><aside class="cart-summary"><h2>Summary</h2><div class="fund-summary"><span>Items</span><strong>{{ cart.length }}</strong></div><div class="fund-summary"><span>Estimated total</span><strong>KES {{ total.toLocaleString() }}</strong></div><p class="detail-description">Funds collected before confirmation are customer liabilities. Supplier payouts and Nyle commission are released only after booking milestones are met.</p><NuxtLink to="/contact" class="button button-outline full-width">Ask a travel advisor</NuxtLink></aside></div>
  </main>
</template>
