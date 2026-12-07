import test from 'node:test'
import assert from 'node:assert/strict'
import { existsSync } from 'node:fs'
import { join } from 'node:path'

const pages = [
  'index.vue', 'about.vue', 'careers.vue', 'cart.vue', 'contact.vue', 'cookies.vue',
  'custom-journey.vue', 'destinations/index.vue', 'destinations/[slug].vue', 'faqs.vue', 'guide.vue',
  'hotels/index.vue', 'hotels/[slug].vue', 'insurance.vue', 'login.vue', 'press.vue',
  'privacy.vue', 'register.vue', 'report.vue', 'safaris/index.vue', 'safaris/[slug].vue',
  'sitemap.vue', 'sustainability.vue', 'terms.vue', 'tours/index.vue', 'tours/[slug].vue',
  'travel-fund/index.vue', 'travel-fund/[fundNumber].vue', 'verify-email.vue',
  'verify-email/[token].vue', 'wishlist.vue', 'dashboard/index.vue',
  'dashboard/bookings/index.vue', 'dashboard/profile/index.vue', 'blog/index.vue',
  'blog/[slug].vue', 'offers/index.vue', 'offers/[id].vue',
]

test('Nuxt route files cover the existing public route inventory', () => {
  for (const page of pages) assert.ok(existsSync(join(import.meta.dirname, '..', 'app', 'pages', page)), `missing page ${page}`)
})
