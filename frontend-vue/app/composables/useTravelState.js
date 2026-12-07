export function useTravelState() {
  const cart = useState('travel-cart', () => [])
  const wishlist = useState('travel-wishlist', () => [])
  const initialized = useState('travel-local-state-loaded', () => false)

  function persist(key, items) {
    if (import.meta.client) localStorage.setItem(key, JSON.stringify(items))
  }

  function initialize() {
    if (!import.meta.client || initialized.value) return
    try {
      cart.value = JSON.parse(localStorage.getItem('cart') || '[]')
      wishlist.value = JSON.parse(localStorage.getItem('wishlist') || '[]')
    } catch {
      cart.value = []
      wishlist.value = []
    }
    initialized.value = true
  }

  onMounted(initialize)

  function addToCart(item, type = 'tour', quantity = 1) {
    initialize()
    const index = cart.value.findIndex(entry => entry.id === item.id && entry.type === type)
    const next = [...cart.value]
    if (index >= 0) next[index] = { ...next[index], ...item, type, quantity: Math.max(1, Number(quantity) || 1) }
    else next.push({ ...item, type, quantity: Math.max(1, Number(quantity) || 1), addedAt: new Date().toISOString() })
    cart.value = next
    persist('cart', next)
  }

  function removeFromCart(id, type) {
    cart.value = cart.value.filter(item => !(item.id === id && item.type === type))
    persist('cart', cart.value)
  }

  function updateQuantity(id, type, quantity) {
    if (quantity < 1) return removeFromCart(id, type)
    cart.value = cart.value.map(item => item.id === id && item.type === type ? { ...item, quantity } : item)
    persist('cart', cart.value)
  }

  function addToWishlist(item, type = 'tour') {
    initialize()
    if (wishlist.value.some(entry => entry.id === item.id && entry.type === type)) return
    wishlist.value = [...wishlist.value, { ...item, type, addedAt: new Date().toISOString() }]
    persist('wishlist', wishlist.value)
  }

  function removeFromWishlist(id, type) {
    wishlist.value = wishlist.value.filter(item => !(item.id === id && item.type === type))
    persist('wishlist', wishlist.value)
  }

  return { cart, wishlist, initialized, initialize, addToCart, removeFromCart, updateQuantity, addToWishlist, removeFromWishlist }
}
